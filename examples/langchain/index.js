import { configureTracing } from "./tracing.js";

const args = process.argv.slice(2);
const trace = args[0] === "--trace";
if (trace) args.shift();
if (args.length > 1 || args.some((arg) => arg.startsWith("--"))) {
  throw new Error('Usage: npm start -- [--trace] ["synthetic question"]');
}
configureTracing(trace, "northstar-langchain");

// Configure tracing before loading LangChain so inherited flags cannot opt in.
const { ChatOllama } = await import("@langchain/ollama");
const { supportAgent } = await import("./support.js");
const model = new ChatOllama({ model: process.env.OLLAMA_MODEL || "gpt-oss:20b", temperature: 0 });
const question = args[0] || "For ticket IT-1042, what should the agent check before an MFA reset?";
const agent = supportAgent(model, Number(process.env.NORTHSTAR_PORT || 8080));
const result = await agent.invoke({ messages: [{ role: "user", content: question }] });
for (const message of result.messages) {
  if (message._getType() === "tool") console.log(`\n${message.name}: ${message.text}`);
}
console.log(`\nAssistant: ${result.messages.at(-1).text}`);
