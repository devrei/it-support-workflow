(() => {
  "use strict";

  const dialog = document.querySelector("#support-chat");
  const launcher = document.querySelector("#support-chat-open");
  const form = document.querySelector("#chat-form");
  if (!(dialog instanceof HTMLDialogElement) || !launcher || !form) return;

  const providerInput = document.querySelector("#chat-provider");
  const modelInput = document.querySelector("#chat-model");
  const keyInput = document.querySelector("#chat-key");
  const keyField = document.querySelector("#chat-key-field");
  const questionInput = document.querySelector("#chat-question");
  const messages = document.querySelector("#chat-messages");
  const status = document.querySelector("#chat-status");
  const submit = form.querySelector("button[type='submit']");
  const history = [];
  const MAX_QUESTION_LENGTH = 600;
  const MAX_MODEL_LENGTH = 128;
  const MAX_KEY_LENGTH = 256;

  // Provider credentials never enter a request to this application. They are
  // read only when the browser calls the selected model endpoint directly.
  const providers = {
    ollama: { url: "http://localhost:11434/v1/chat/completions", model: "gpt-oss:20b", key: false },
    anthropic: { url: "https://api.anthropic.com/v1/messages", model: "claude-haiku-5-5", key: true },
    openai: { url: "https://api.openai.com/v1/chat/completions", model: "", key: true },
    openrouter: { url: "https://openrouter.ai/api/v1/chat/completions", model: "", key: true },
  };

  const toolDefinitions = [
    {
      name: "search_knowledge",
      description: "Search approved synthetic IT support articles. Use before giving procedural guidance and cite returned article IDs.",
      parameters: {
        type: "object",
        properties: { query: { type: "string", description: "A concise support issue or procedure to retrieve." } },
        required: ["query"],
        additionalProperties: false,
      },
    },
    {
      name: "lookup_account",
      description: "Read simulated account state for a ticket visible in this browser session.",
      parameters: {
        type: "object",
        properties: { ticket_id: { type: "string", description: "The current ticket ID." } },
        required: ["ticket_id"],
        additionalProperties: false,
      },
    },
    {
      name: "lookup_device",
      description: "Read simulated device state for a ticket visible in this browser session.",
      parameters: {
        type: "object",
        properties: { ticket_id: { type: "string", description: "The current ticket ID." } },
        required: ["ticket_id"],
        additionalProperties: false,
      },
    },
  ];

  launcher.addEventListener("click", () => {
    dialog.showModal();
    questionInput.focus();
  });
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
  dialog.addEventListener("close", () => launcher.focus());

  document.querySelectorAll("[data-chat-prompt]").forEach((example) => {
    example.addEventListener("click", () => {
      questionInput.value = example.dataset.chatPrompt || "";
      questionInput.focus();
      questionInput.setSelectionRange(questionInput.value.length, questionInput.value.length);
    });
  });

  providerInput.addEventListener("change", () => {
    const selected = providers[providerInput.value];
    modelInput.value = selected.model;
    keyField.hidden = !selected.key;
    keyInput.value = "";
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const question = questionInput.value.trim();
    const provider = providerInput.value;
    const model = modelInput.value.trim();
    const key = keyInput.value.trim();
    if (!question || !model) {
      setStatus("Enter both a message and a model name.", true);
      return;
    }
    if (question.length > MAX_QUESTION_LENGTH) {
      setStatus(`Messages can be at most ${MAX_QUESTION_LENGTH} characters.`, true);
      return;
    }
    if (model.length > MAX_MODEL_LENGTH) {
      setStatus(`Model names can be at most ${MAX_MODEL_LENGTH} characters.`, true);
      return;
    }
    if (key.length > MAX_KEY_LENGTH) {
      setStatus(`API keys can be at most ${MAX_KEY_LENGTH} characters.`, true);
      return;
    }
    if (providers[provider].key && !key) {
      setStatus("This provider requires an API key.", true);
      return;
    }

    appendMessage("You", question, "user");
    questionInput.value = "";
    setBusy(true);
    setStatus("The assistant is deciding which tools to use…", false);
    try {
      const answer = provider === "anthropic"
        ? await runAnthropic(question, model, key)
        : await runOpenAIStyle(provider, question, model, key);
      appendMessage("Assistant", answer, "assistant");
      history.push({ question, answer });
      setStatus("", false);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      appendMessage("Assistant", `I could not complete that request: ${message}`, "error");
      setStatus("The provider or a tool returned an error.", true);
    } finally {
      setBusy(false);
      questionInput.focus();
    }
  });

  function systemPrompt() {
    const workspace = document.querySelector(".workspace[data-ticket-id]");
    const ticketID = workspace?.dataset.ticketId || "none selected";
    return [
      "You are an IT support decision-support assistant in a fully synthetic portfolio demo.",
      `The ticket currently visible to the agent is ${ticketID}.`,
      "Use search_knowledge before giving procedural guidance and cite supporting article IDs in brackets.",
      "Use account and device tools for ticket-specific facts. Never invent lookup results.",
      "All tools are read-only. Never claim that you changed an account, device, permission, or ticket.",
      "If evidence is missing, ask one focused clarifying question or recommend human escalation.",
      "Keep answers concise and distinguish retrieved guidance from simulated system state.",
    ].join("\n");
  }

  function priorMessages() {
    return history.flatMap((turn) => [
      { role: "user", content: turn.question },
      { role: "assistant", content: turn.answer },
    ]);
  }

  // Both provider loops enforce the same six-round ceiling so a malformed or
  // indecisive model cannot call tools indefinitely.
  async function runOpenAIStyle(provider, question, model, key) {
    const conversation = [
      { role: "system", content: systemPrompt() },
      ...priorMessages(),
      { role: "user", content: question },
    ];
    const tools = toolDefinitions.map((tool) => ({ type: "function", function: tool }));

    for (let round = 0; round < 6; round++) {
      const headers = { "Content-Type": "application/json" };
      if (key) headers.Authorization = `Bearer ${key}`;
      const data = await postJSON(providers[provider].url, headers, { model, messages: conversation, tools });
      const response = data?.choices?.[0]?.message;
      if (!response) throw new Error("The provider returned no assistant message.");
      conversation.push(response);
      const calls = response.tool_calls || [];
      if (calls.length === 0) return String(response.content || "I do not have enough evidence to answer.").trim();

      for (const call of calls) {
        const name = call.function?.name || "unknown";
        const args = parseArguments(call.function?.arguments);
        const result = await runTool(name, args);
        conversation.push({ role: "tool", tool_call_id: call.id, content: JSON.stringify(result) });
      }
    }
    throw new Error("The assistant exceeded the six-step tool limit.");
  }

  async function runAnthropic(question, model, key) {
    const conversation = priorMessages();
    conversation.push({ role: "user", content: question });
    const tools = toolDefinitions.map((tool) => ({ name: tool.name, description: tool.description, input_schema: tool.parameters }));

    for (let round = 0; round < 6; round++) {
      const data = await postJSON(providers.anthropic.url, {
        "Content-Type": "application/json",
        "x-api-key": key,
        "anthropic-version": "2023-06-01",
        "anthropic-dangerous-direct-browser-access": "true",
      }, { model, system: systemPrompt(), messages: conversation, tools, max_tokens: 700 });
      const blocks = Array.isArray(data?.content) ? data.content : [];
      conversation.push({ role: "assistant", content: blocks });
      const calls = blocks.filter((block) => block.type === "tool_use");
      if (calls.length === 0) {
        const answer = blocks.filter((block) => block.type === "text").map((block) => block.text).join("\n").trim();
        return answer || "I do not have enough evidence to answer.";
      }

      const results = [];
      for (const call of calls) {
        const result = await runTool(call.name, call.input || {});
        results.push({ type: "tool_result", tool_use_id: call.id, content: JSON.stringify(result) });
      }
      conversation.push({ role: "user", content: results });
    }
    throw new Error("The assistant exceeded the six-step tool limit.");
  }

  // The browser allowlist improves feedback, while the Go endpoint repeats the
  // authorization and argument checks at the actual trust boundary.
  async function runTool(name, args) {
    const known = toolDefinitions.some((tool) => tool.name === name);
    if (!known) {
      appendTool(name, false, "Tool is not available.");
      return { ok: false, error: "Tool is not available." };
    }
    try {
      const response = await fetch(`/api/tools/${encodeURIComponent(name)}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(args),
      });
      const result = await response.json();
      appendTool(name, response.ok && result.ok, response.ok ? summariseTool(result.result) : result.error);
      return result;
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      appendTool(name, false, message);
      return { ok: false, error: message };
    }
  }

  async function postJSON(url, headers, body) {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 60000);
    try {
      const response = await fetch(url, { method: "POST", headers, body: JSON.stringify(body), signal: controller.signal });
      const text = await response.text();
      let data;
      try { data = JSON.parse(text); } catch { throw new Error(`Provider returned ${response.status} with invalid JSON.`); }
      if (!response.ok) {
        const reason = data?.error?.message || data?.error || response.statusText;
        throw new Error(`${response.status}: ${reason}`);
      }
      return data;
    } catch (error) {
      if (error?.name === "AbortError") throw new Error("The provider took longer than 60 seconds.");
      throw error;
    } finally {
      clearTimeout(timeout);
    }
  }

  function parseArguments(value) {
    if (typeof value !== "string") return {};
    try { return JSON.parse(value); } catch { return {}; }
  }

  function summariseTool(result) {
    if (Array.isArray(result?.passages)) return `${result.passages.length} cited passage(s) retrieved`;
    if (result?.account_state) return result.account_state;
    if (result?.device_state) return result.device_state;
    return "Tool completed";
  }

  function appendMessage(label, text, kind) {
    const wrapper = document.createElement("div");
    wrapper.className = `chat-message ${kind}`;
    const name = document.createElement("span");
    name.textContent = label;
    const body = document.createElement("p");
    body.textContent = text;
    wrapper.append(name, body);
    messages.append(wrapper);
    messages.scrollTop = messages.scrollHeight;
  }

  function appendTool(name, ok, detail) {
    const wrapper = document.createElement("div");
    wrapper.className = `chat-tool ${ok ? "ok" : "failed"}`;
    const code = document.createElement("code");
    code.textContent = name;
    const result = document.createElement("span");
    result.textContent = `${ok ? "✓" : "!"} ${detail}`;
    wrapper.append(code, result);
    messages.append(wrapper);
    messages.scrollTop = messages.scrollHeight;
  }

  function setStatus(text, error) {
    status.textContent = text;
    status.classList.toggle("is-error", error);
  }

  function setBusy(busy) {
    submit.disabled = busy;
    questionInput.disabled = busy;
    providerInput.disabled = busy;
    modelInput.disabled = busy;
    keyInput.disabled = busy;
    submit.textContent = busy ? "Thinking…" : "Send";
  }
})();
