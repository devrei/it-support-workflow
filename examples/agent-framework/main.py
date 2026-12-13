import argparse
import asyncio
import os
import sys

import httpx
from agent_framework.exceptions import AgentFrameworkException
from agent_framework.observability import disable_instrumentation
from agent_framework.ollama import OllamaChatClient
from ollama import AsyncClient

from support import support_agent

DEFAULT_QUESTION = "For ticket IT-1042, what should the agent check before an MFA reset?"


def create_client(ollama: AsyncClient, model: str) -> OllamaChatClient:
    return OllamaChatClient(
        client=ollama,
        model=model,
        function_invocation_configuration={"max_iterations": 5},
    )


async def run(question: str, model: str, port: int) -> None:
    disable_instrumentation()
    os.environ.pop("OLLAMA_API_KEY", None)
    ollama = AsyncClient(
        host="http://127.0.0.1:11434",
        timeout=300,
        follow_redirects=False,
        trust_env=False,
    )
    client = create_client(ollama, model)
    try:
        async with httpx.AsyncClient(timeout=10, follow_redirects=False, trust_env=False) as http:
            result = await support_agent(client, http, port).run(question)
            if not result.text:
                raise RuntimeError("The model returned no recommendation.")
            print(f"\nAssistant: {result.text}")
            print("\nRecommendation only. Required human approval must occur before any sensitive change; "
                  "approval, actions, and audit remain in Northstar.")
    finally:
        await ollama.close()


def main() -> None:
    parser = argparse.ArgumentParser(description="Run a local, read-only Northstar agent.")
    parser.add_argument("question", nargs="?", default=DEFAULT_QUESTION, help="Fictional support question")
    parser.add_argument("--model", default=os.environ.get("OLLAMA_MODEL", "gpt-oss:20b"))
    parser.add_argument("--port", type=int, default=os.environ.get("NORTHSTAR_PORT", "8080"))
    args = parser.parse_args()
    try:
        asyncio.run(run(args.question, args.model, args.port))
    except (AgentFrameworkException, httpx.HTTPError, RuntimeError, ValueError) as exc:
        print(f"Agent failed: {exc}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
