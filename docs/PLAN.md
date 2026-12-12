# Project plan

## Goal

Demonstrate a trustworthy support workflow rather than a generic chatbot. A reviewer should be able to see what the assistant read, what it was allowed to do, why approval was required, what failed, and what changed.

## Core workflow

```text
requester intake form
  → impact and urgency assessment
  → ticket type, priority, support tier, queue, and SLA routing
  → persisted ticket
  → account and device lookup
  → policy and permission check
  → proposed action
  → human approval when required
  → simulated system change
  → immutable audit event
```

## Requester and agent views

The public landing page introduces the project and routes reviewers into separate product screens. The demo then has two operational perspectives:

- **Requester:** submits a synthetic support request through an intake form and receives a ticket reference.
- **Agent:** sees that ticket enter the dashboard queue, reviews its classification and mock lookups, and approves, rejects, or escalates the proposed action.

Public submissions must be isolated by an opaque demo-session cookie. A visitor sees the shared read-only seed tickets plus tickets created in their own session, never arbitrary submissions from other visitors. Intake copy must ask visitors not to enter real personal, account, company, or device information.

Requesters describe the service, request kind, impact, and urgency; they do not set operational priority directly. Deterministic rules classify incidents, service requests, access requests, and security events, then assign Tier 1 or Tier 2, a specialist queue, and an initial response target. Problem records remain an agent-owned concept for grouping recurring incidents rather than an intake choice.

Persist mutable demo tickets and their audit events in temporary SQLite storage. Apply strict field-length validation, escape all rendered content, bound the total stored submissions, and expire demo sessions and their tickets automatically. Seeded Kaggle-derived tickets remain read-only fixtures.

## Data layers

### Operational history

The Kaggle dataset supplies ticket lifecycle and support-operation fields such as topic, priority, source, product group, support tier, status, SLA timestamps, interactions, and survey results.

### Simulated enterprise state

The demo will add fictional users, accounts, devices, licenses, policies, permissions, and mock service responses.

### Curated scenarios

Synthetic request text and ground-truth workflow expectations will cover 12 issue families. Evaluation splits should be separated by scenario family or template so near-duplicate generated text does not leak into both development and evaluation sets.

## Safety boundary

No action touches a real account, device, identity provider, payment system, or corporate service. All mutations occur in a local simulated environment. Sensitive actions require an explicit approval record before execution.

## AI assistant boundary

The optional chat uses a local Ollama model or a visitor-supplied provider key directly from the browser. The application server never receives AI credentials. The model may search an embedded corpus of approved fictional support articles and call read-only account and device tools for tickets visible to that browser session.

Retrieval results include article identifiers, source paths, and the exact passages supplied to the model. Tool names and arguments are validated by Go, tool loops stop after six rounds, and the assistant cannot mutate workflow state. Model interpretation remains separate from deterministic routing, permission checks, human approval, and audit history. A later MCP adapter may expose these same domain services without moving policy into the protocol layer.

## Demo hosting

The Go application may initially run as a free Render web service, which can take about a minute to wake after an idle period. The always-available portfolio page must set that expectation before linking to the live demo.

Suggested notice:

> Live demo on Render's free tier. It may take up to a minute to wake after being idle.

Place the notice beside the launch link, not only inside the Go application. The application should also explain that its simulated state resets when the service restarts.

Use SQLite on Render's ephemeral filesystem. Intake records are intentionally disposable: they expire after 24 hours and disappear whenever the free service sleeps, restarts, or redeploys. This prevents abandoned or abusive public submissions from becoming stored data that requires maintenance.

## Initial milestones

1. Add the unchanged Kaggle artifact locally.
2. Write and test a deterministic source-to-derived transformation.
3. Add SQLite migrations, session-scoped intake, and requester/agent views.
4. Define the mock account, device, policy, action, approval, and audit schemas.
5. Author the first 12 representative scenarios, one per issue family.
6. Implement the workflow engine and failure states.
7. Expand the reviewer-facing interface to the full scenario set.

