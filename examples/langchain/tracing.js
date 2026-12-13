export function configureTracing(enabled, project, env = process.env) {
  if (enabled && !env.LANGSMITH_API_KEY) {
    throw new Error("Set LANGSMITH_API_KEY before enabling tracing.");
  }
  // LangChain accepts several tracing flags; override inherited settings so
  // only this example's --trace option can enable uploads.
  env.LANGSMITH_TRACING = String(enabled);
  env.LANGSMITH_TRACING_V2 = "false";
  env.LANGCHAIN_TRACING_V2 = "false";
  env.LANGCHAIN_TRACING = "false";
  if (enabled) {
    env.LANGSMITH_PROJECT ||= project;
    // Wait for tracing callbacks before this short-lived CLI exits.
    env.LANGCHAIN_CALLBACKS_BACKGROUND = "false";
  }
}
