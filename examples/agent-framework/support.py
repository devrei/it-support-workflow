import json
import sys
from typing import Literal

import httpx
from agent_framework import Agent, tool
from agent_framework.ollama import OllamaChatClient

SeedTicket = Literal["IT-1042", "IT-1047", "IT-1051"]
SEED_TICKETS = {"IT-1042", "IT-1047", "IT-1051"}

INSTRUCTIONS = (
    "You are an IT support assistant in a synthetic demo. "
    "Search the approved knowledge base before giving procedural guidance and cite article IDs. "
    "Do not add verification methods or procedures that are not in the tool results. "
    "Use lookup tools for ticket-specific facts; never invent their results. "
    "All tools are read-only. Never claim to change an account, device, permission, or ticket. "
    "If evidence is missing or a tool fails, say so or recommend escalation. "
    "Your answer is only a recommendation; human approval and actions belong to the application. "
    "When recommending an MFA reset, state that human approval is required before any change."
)


def support_tools(http: httpx.AsyncClient, port: int):
    if not 1 <= port <= 65535:
        raise ValueError("NORTHSTAR_PORT must be a port number from 1 to 65535.")

    async def call(name: str, data: dict[str, str]) -> str:
        try:
            response = await http.post(
                f"http://127.0.0.1:{port}/api/tools/{name}", json=data
            )
            response.raise_for_status()
            body = response.json()
            if not isinstance(body, dict) or body.get("ok") is not True or "result" not in body:
                raise ValueError(f"{name} returned an invalid or unsuccessful response: {body}")
        except (httpx.HTTPError, ValueError) as exc:
            print(f"{name} failed: {exc}", file=sys.stderr, flush=True)
            raise RuntimeError(f"{name} failed: {exc}") from exc
        result = json.dumps(body["result"], ensure_ascii=False)
        print(f"\n{name}: {result}", flush=True)
        return result

    @tool
    async def search_knowledge(query: str) -> str:
        """Search approved synthetic support articles. Cite article IDs."""
        query = query.strip()
        if not 3 <= len(query.encode("utf-8")) <= 300:
            raise ValueError("query must contain 3 to 300 UTF-8 bytes")
        return await call("search_knowledge", {"query": query})

    @tool
    async def lookup_account(ticket_id: SeedTicket) -> str:
        """Look up simulated account state for a seed ticket."""
        if ticket_id not in SEED_TICKETS:
            raise ValueError("Only seed tickets can be looked up.")
        return await call("lookup_account", {"ticket_id": ticket_id})

    @tool
    async def lookup_device(ticket_id: SeedTicket) -> str:
        """Look up simulated device state for a seed ticket."""
        if ticket_id not in SEED_TICKETS:
            raise ValueError("Only seed tickets can be looked up.")
        return await call("lookup_device", {"ticket_id": ticket_id})

    return [search_knowledge, lookup_account, lookup_device]


def support_agent(client: OllamaChatClient, http: httpx.AsyncClient, port: int) -> Agent:
    return Agent(client=client, instructions=INSTRUCTIONS, tools=support_tools(http, port))
