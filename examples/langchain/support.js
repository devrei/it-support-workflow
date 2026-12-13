import { createAgent, modelCallLimitMiddleware, tool } from "langchain";
import { z } from "zod";

// Only seeded fictional tickets are available; session-specific intakes stay out.
const ticket = z.enum(["IT-1042", "IT-1047", "IT-1051"]);

export function supportTools(port = 8080) {
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    throw new Error("NORTHSTAR_PORT must be a port number from 1 to 65535.");
  }
  // Keep requests on the local server; it still validates every tool call.
  async function call(name, input) {
    const response = await fetch(`http://127.0.0.1:${port}/api/tools/${name}`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify(input),
      redirect: "error",
      signal: AbortSignal.timeout(10000),
    });
    const body = await response.json();
    if (!response.ok || !body.ok) {
      throw new Error(`${name} failed: ${body.error || `HTTP ${response.status}`}`);
    }
    return JSON.stringify(body.result);
  }

  return [
    tool(({ query }) => call("search_knowledge", { query }), {
      name: "search_knowledge",
      description: "Search approved synthetic support articles. Cite article IDs.",
      schema: z.object({ query: z.string().min(3).max(300) }),
    }),
    ...["account", "device"].map((kind) =>
      tool(({ ticket_id }) => call(`lookup_${kind}`, { ticket_id }), {
        name: `lookup_${kind}`,
        description: `Look up simulated ${kind} state for a seed ticket.`,
        schema: z.object({ ticket_id: ticket }),
      }),
    ),
  ];
}

export function supportAgent(model, port) {
  return createAgent({
    model,
    tools: supportTools(port),
    systemPrompt: [
      "You are an IT support assistant in a synthetic demo.",
      "Search the approved knowledge base before giving procedural guidance and cite article IDs.",
      "Use lookup tools for ticket-specific facts; never invent their results.",
      "All tools are read-only. Never claim to change an account, device, permission, or ticket.",
      "If evidence is missing, explain that or recommend escalation.",
    ].join(" "),
    middleware: [modelCallLimitMiddleware({ runLimit: 6, exitBehavior: "error" })],
  });
}
