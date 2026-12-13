import json
import unittest

import httpx
from ollama import AsyncClient

from main import create_client
from support import support_agent, support_tools


class SupportTests(unittest.IsolatedAsyncioTestCase):
    async def test_invalid_inputs_never_reach_server(self):
        requests = []

        def handler(request):
            requests.append(request)
            return httpx.Response(200, json={"ok": True, "result": {}})

        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as http:
            search, account, device = support_tools(http, 8080)
            for selected, args in [
                (search, {"query": "  x  "}),
                (search, {"query": "x" * 301}),
                (account, {"ticket_id": "IT-9999"}),
                (device, {"ticket_id": "IT-9999"}),
            ]:
                with self.subTest(args=args), self.assertRaises((ValueError, TypeError)):
                    await selected.invoke(arguments=args)
            self.assertEqual(requests, [])

    async def test_http_failure_is_reported(self):
        def handler(request):
            return httpx.Response(503, json={"ok": False, "error": "unavailable"})

        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as http:
            search = support_tools(http, 8080)[0]
            with self.assertRaisesRegex(RuntimeError, "503"):
                await search.invoke(arguments={"query": "MFA"})

    async def test_framework_calls_tool_and_returns_recommendation(self):
        requests = []

        def northstar(request):
            requests.append((request.url.path, json.loads(request.content)))
            return httpx.Response(200, json={"ok": True, "result": {"count": 1}})

        def model(request):
            payload = json.loads(request.content)
            if not any(message["role"] == "tool" for message in payload["messages"]):
                message = {
                    "role": "assistant",
                    "content": "",
                    "tool_calls": [{"function": {"name": "search_knowledge", "arguments": {"query": "MFA"}}}],
                }
            else:
                message = {"role": "assistant", "content": "Check the approved guidance."}
            return httpx.Response(200, json={"model": "fake", "message": message, "done": True})

        ollama = AsyncClient(host="http://127.0.0.1:11434", transport=httpx.MockTransport(model))
        client = create_client(ollama, "fake")
        try:
            async with httpx.AsyncClient(transport=httpx.MockTransport(northstar)) as http:
                result = await support_agent(client, http, 8080).run("Help with MFA")
            self.assertEqual(requests, [("/api/tools/search_knowledge", {"query": "MFA"})])
            self.assertEqual(result.text, "Check the approved guidance.")
        finally:
            await ollama.close()

    async def test_tool_loop_is_bounded(self):
        calls = []

        def model(request):
            payload = json.loads(request.content)
            calls.append(payload)
            message = {
                "role": "assistant",
                "content": "",
                "tool_calls": [{"function": {"name": "search_knowledge", "arguments": {"query": "MFA"}}}],
            }
            if len(calls) == 6:
                message = {"role": "assistant", "content": "Please review the guidance."}
            return httpx.Response(200, json={"model": "fake", "message": message, "done": True})

        def northstar(request):
            return httpx.Response(200, json={"ok": True, "result": {}})

        ollama = AsyncClient(host="http://127.0.0.1:11434", transport=httpx.MockTransport(model))
        client = create_client(ollama, "fake")
        try:
            async with httpx.AsyncClient(transport=httpx.MockTransport(northstar)) as http:
                result = await support_agent(client, http, 8080).run("Help with MFA")
            self.assertEqual(len(calls), 6)
            self.assertFalse(calls[-1].get("tools"))
            self.assertEqual(result.text, "Please review the guidance.")
        finally:
            await ollama.close()


if __name__ == "__main__":
    unittest.main()
