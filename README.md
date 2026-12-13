# IT Support Workflow

A portfolio demo of a human-in-the-loop IT support assistant. The application will classify incoming requests, inspect simulated account and device state, propose permitted actions, require approval for sensitive changes, and record a complete audit trail.

This project uses simulated systems and synthetic scenarios. It is a demonstration of workflow design, permissions, failure handling, and operational transparency—not a claim of enterprise production deployment.

## Current vertical slice

The first working slice uses Go, templ, and HTMX to demonstrate progressive enhancement:

- select a ticket with `hx-get`;
- replace the application shell with `hx-target` and `hx-swap`;
- approve or reset a scenario with `hx-post`;
- submit a temporary requester intake backed by SQLite;
- derive ticket type, priority, Tier 1/2 support level, queue, and response target from impact and urgency;
- ask a browser-only AI assistant to retrieve approved support guidance and inspect mock ticket state;
- see that intake appear only in the same browser session's agent queue;
- retain ordinary links and forms when HTMX is unavailable;
- keep workflow state, permission decisions, and audit events on the Go server.

Three seed tickets cover an MFA reset, an approved software installation, and a restricted payroll-access request. Requester submissions expire after 24 hours, are capped globally, and disappear whenever Render's ephemeral free service restarts.

## Intake routing

Requesters choose a service area, the kind of help they need, who is affected, and whether work can continue. They do not assign their own priority. A deterministic policy routes the submission as an incident, service request, access request, or security event; assigns Tier 1 or Tier 2; selects a specialist queue; and calculates the initial response target. The rules live in `internal/intake/routing.go` and are covered by table-driven tests.

## AI support assistant

The optional chat drawer runs the model conversation in the browser. It supports Ollama on the visitor's computer or a visitor-supplied Anthropic, OpenAI, or OpenRouter key. Credentials remain in page memory, are sent directly to the selected provider, and clear on refresh; the Go application never receives them.

The model has three bounded, read-only tools:

- `search_knowledge` retrieves up to three cited passages from the approved Markdown support corpus;
- `lookup_account` reads synthetic account state for a ticket visible to the current demo session;
- `lookup_device` reads synthetic device state under the same boundary.

The assistant cannot execute changes. Go validates tool names and arguments, scopes mutable tickets by the opaque session cookie, and returns structured JSON. Deterministic routing, permissions, approval, and audit history remain application responsibilities. Open **How it works** for the AI workflow and **Technology** for the implementation stack; the agent dashboard remains an operational product surface.

The compiled article corpus is also human-browsable at `/knowledge`. Each approved article has a stable `/knowledge/{article-id}` route, visible source metadata, and server-side search using the same retrieval index available to the assistant.

The landing-page capability illustrations and architecture-stage icons are AI-generated project assets. They depict the actual workflow concepts—intake routing, cited retrieval, read-only inspection, recommendations, and approval-gated action—and contain no real people, systems, or interface data.

### Experimental integrations

The repository includes separate local experiments with
[LangChain and LangSmith](#optional-langchain-and-langsmith-example) and
[Microsoft Agent Framework](#experimental-microsoft-agent-framework-example).
These examples explore agent orchestration using Northstar's read-only tools;
they do not power the website's assistant.

### Optional LangChain and LangSmith example

[`examples/langchain/`](examples/langchain/) is a separate local experiment,
not the website's assistant. It uses LangChain and Ollama with the existing
read-only support tools. Lookups are restricted to the three seed tickets; it
does not access browser-session intake tickets or execute changes.

With the Go server running locally, Node.js 20.10 or later, and Ollama running
with a tool-capable model installed:

```sh
cd examples/langchain
npm ci
OLLAMA_MODEL=gpt-oss:20b npm start
npm test
```

Set `NORTHSTAR_PORT` if the server uses a port other than 8080. The optional
question argument must describe a fictional scenario, for example
`npm start -- "What should I check for IT-1042?"`. Model responses can be
incorrect; compare tool results and citations before relying on them.

LangSmith tracing is **off by default**, even if tracing is enabled in the
shell. To opt in for a run, set `LANGSMITH_API_KEY` securely in your
environment, then run `npm start -- --trace`. Never commit the key. Traces can
contain your question, model responses, and tool inputs and outputs, which are
sent to LangSmith; use synthetic data only. The default LangSmith project is
`northstar-langchain` and can be changed with `LANGSMITH_PROJECT`. LangSmith
usage limits and any model-provider charges are separate. The example uses
local Ollama, not a hosted model, and does not change the browser assistant.

For the code, start with [`index.js`](examples/langchain/index.js) for the CLI,
[`support.js`](examples/langchain/support.js) for the tools and agent, and
[`tracing.js`](examples/langchain/tracing.js) for the opt-in tracing boundary.
[`support.test.js`](examples/langchain/support.test.js) covers those boundaries.

### Experimental Microsoft Agent Framework example

[`examples/agent-framework/`](examples/agent-framework/) is a separate Python
example using Microsoft Agent Framework and local Ollama. It does not replace
the website assistant or the LangChain example. The framework orchestrates
model and tool calls; Northstar still validates the read-only requests and
owns permissions, approval, and audit history. This CLI only recommends; it
does not record approvals or perform changes. Lookups are limited to the three
synthetic seed tickets, not browser-session intake tickets.

With the Go server and Ollama running locally, Python 3.11 or newer,
[`uv`](https://docs.astral.sh/uv/), and a tool-capable Ollama model installed:

```sh
cd examples/agent-framework
uv sync --locked
uv run --locked python main.py
uv run --locked python -m unittest -v
```

The default model is `gpt-oss:20b`; choose another installed model with
`--model` or `OLLAMA_MODEL`. Use `--port` or `NORTHSTAR_PORT` for a different
local Northstar port, and optionally pass a fictional question, for example
`uv run --locked python main.py "What should I check for IT-1042?"`.
The CLI connects to Ollama at `127.0.0.1:11434`, displays successful tool
results, and limits the framework to five tool-loop iterations followed by a
final model response without tools. Agent Framework instrumentation is disabled
for this example. Use synthetic data only and verify the recommendation and
citations; model answers can be incorrect.

Read [`main.py`](examples/agent-framework/main.py) for the local CLI and
[`support.py`](examples/agent-framework/support.py) for the agent and tools.
The framework's Ollama integration is currently a prerelease; the lockfile
pins its dependencies.

## Run locally

Requirements: Go 1.26 or newer. The project pins templ as a Go tool and vendors HTMX 2.0.11, so Node and a JavaScript package manager are not required.

```sh
go generate ./...
go test ./...
go run ./cmd/server
```

Open the landing page at [http://localhost:8080](http://localhost:8080), then enter the agent workspace at [http://localhost:8080/dashboard](http://localhost:8080/dashboard).

Use **Requester intake** in the header to submit fictional data, then open the resulting ticket in **Agent dashboard**. Local SQLite state is written to `data/demo.db` and is ignored by Git.

## Sharing metadata

Every full page has a specific title, description, canonical URL, Open Graph metadata, large-image Twitter card metadata, theme color, and SVG favicon. The shared 1200×630 preview uses the real synthetic agent workspace rather than a generic marketing image.

Set `PUBLIC_BASE_URL` to the deployed HTTP(S) origin so canonical and social-image URLs are absolute:

```sh
PUBLIC_BASE_URL=https://your-service.example go run ./cmd/server
```

The server rejects origins with unsupported schemes or paths. Local development defaults to `http://localhost:$PORT`. This project intentionally does not publish a sitemap or add analytics.

## Learn the HTMX flow

Start in `internal/ui/pages.templ`:

1. A ticket link uses `hx-get="/dashboard/tickets/…"`.
2. `hx-target="#app-shell"` chooses the element to update.
3. `hx-swap="outerHTML"` replaces that complete element with the server response.
4. `hx-push-url="true"` keeps browser history and refreshes useful.
5. Approval and reset forms use `hx-post` with the same target and swap.

Then read `internal/httpapp/server.go`. It checks the `HX-Request` header and returns an HTML fragment for HTMX or a full document/redirect for an ordinary browser request.

## Code boundaries

The repository keeps framework wiring separate from domain decisions:

- `internal/httpapp/server.go` composes routes and dependencies; focused handler, session, validation, and tool files own their respective HTTP concerns.
- `internal/intake/routing.go` contains policy rules, while `store.go` owns persistence and `migration.go` owns schema evolution.
- `internal/knowledge` is independent of HTTP and is shared by the browser-facing knowledge base and AI retrieval tool.
- `internal/ui` separates dashboard, requester intake, knowledge, shared layout, and chat templ components. Generated `*_templ.go` files are never edited by hand.
- `internal/support` owns ticket behavior and audit events without importing HTTP, SQLite, templ, or model-provider code.

Comments document trust boundaries, migration compatibility, routing ownership, and non-obvious workflow intent. Straightforward rendering and data plumbing are left self-explanatory.

## License

This project is available under the [MIT License](LICENSE).

## Project layout

```text
artifact/
  kaggle/          Original Kaggle download; local and ignored by Git
data/
  derived/         Reproducible transformations of the source dataset
  synthetic/       Curated request and workflow scenarios
docs/
  PLAN.md          Scope and proposed architecture
cmd/server/        Executable entry point
internal/support/  Typed workflow state and domain behavior
internal/intake/   Temporary SQLite intake repository and migration
internal/knowledge/ Embedded Markdown articles and deterministic retrieval
internal/httpapp/  HTTP routes and embedded browser assets
internal/ui/       templ components and generated Go render code
```

Start by placing the Kaggle ZIP or CSV in `artifact/kaggle/`. Keep the original file unchanged. Transformation code will later produce sanitized, reproducible fixtures under `data/derived/`.

Dataset source: [Technical Support Dataset by Suvradeep](https://www.kaggle.com/datasets/suvroo/technical-support-dataset), version 2, labeled MIT on Kaggle.

