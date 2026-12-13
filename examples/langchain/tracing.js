export function configureTracing(enabled, project, env = process.env) {
  if (enabled && !env.LANGSMITH_API_KEY) {
    throw new Error("Set LANGSMITH_API_KEY before enabling tracing.");
  }
  env.LANGSMITH_TRACING = String(enabled);
  env.LANGSMITH_TRACING_V2 = "false";
  env.LANGCHAIN_TRACING_V2 = "false";
  env.LANGCHAIN_TRACING = "false";
  if (enabled) {
    env.LANGSMITH_PROJECT ||= project;
    env.LANGCHAIN_CALLBACKS_BACKGROUND = "false";
  }
}
