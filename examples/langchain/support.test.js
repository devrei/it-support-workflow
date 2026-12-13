import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";
import { test } from "node:test";
import { configureTracing } from "./tracing.js";

for (const name of ["LANGSMITH_TRACING", "LANGSMITH_TRACING_V2", "LANGCHAIN_TRACING", "LANGCHAIN_TRACING_V2"]) {
  process.env[name] = "false";
}
const { FakeToolCallingModel } = await import("langchain");
const { supportAgent, supportTools } = await import("./support.js");

test("tracing requires opt-in and a key, even when inherited flags are set", () => {
  const env = {
    LANGSMITH_TRACING: "true",
    LANGSMITH_TRACING_V2: "true",
    LANGCHAIN_TRACING: "true",
    LANGCHAIN_TRACING_V2: "true",
  };
  configureTracing(false, "northstar-langchain", env);
  assert.ok(Object.values(env).every((value) => value === "false"));
  assert.throws(() => configureTracing(true, "northstar-langchain", env), /LANGSMITH_API_KEY/);
  env.LANGSMITH_API_KEY = "test-key";
  configureTracing(true, "northstar-langchain", env);
  assert.equal(env.LANGSMITH_TRACING, "true");
  assert.equal(env.LANGSMITH_PROJECT, "northstar-langchain");
});

test("agent uses the read-only knowledge tool and receives its result", async (t) => {
  const server = createServer((request, response) => {
    assert.equal(request.url, "/api/tools/search_knowledge");
    response.setHeader("content-type", "application/json");
    response.end(JSON.stringify({ ok: true, result: { passages: [{ id: "kb-vpn" }] } }));
  }).listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => server.close());
  const model = new FakeToolCallingModel({
    toolCalls: [[{ name: "search_knowledge", args: { query: "VPN issue" }, id: "1" }], []],
  });
  const result = await supportAgent(model, server.address().port).invoke({
    messages: [{ role: "user", content: "How do I troubleshoot VPN?" }],
  });
  assert.match(result.messages.find((message) => message._getType() === "tool").text, /kb-vpn/);
});

test("seed-only lookup rejects other tickets and tool errors are surfaced", async (t) => {
  const server = createServer((_request, response) => {
    response.writeHead(404, { "content-type": "application/json" });
    response.end(JSON.stringify({ ok: false, error: "not found" }));
  }).listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => server.close());
  const account = supportTools(server.address().port).find((item) => item.name === "lookup_account");
  await assert.rejects(account.invoke({ ticket_id: "DEMO-123" }));
  await assert.rejects(account.invoke({ ticket_id: "IT-1042" }), /not found/);
});
