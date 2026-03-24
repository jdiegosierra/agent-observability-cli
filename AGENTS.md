# AGENTS.md

This file is for humans and coding agents making changes to this repository.

`obs` is not trying to prove that existing tools like `kubectl`, `logcli`, `aws-cli`, `mimirtool`, or LogQL are bad. They are strong primitives. The point of this project is to productize the agent layer that teams otherwise build around those tools: safer defaults, normalized contracts, query guardrails, schema introspection, and higher-level observability workflows.

The design benchmark is the agent-native pattern used by `googleworkspace/cli`, adapted to observability.

## What To Preserve

When in doubt, preserve these product qualities over adding more raw provider flags.

1. Stable machine contracts beat human-friendly ad hoc output.
2. Safe defaults beat maximum backend surface area.
3. Discoverability beats tribal knowledge.
4. Bounded context beats giant payloads.
5. Cross-signal workflows beat isolated low-level primitives.
6. Agent ergonomics beat "just shell out to another CLI".

## Competitive Baseline

Do not overclaim against existing tools. Be precise.

- `kubectl` already does runtime discovery and schema introspection well for Kubernetes resources through commands like `api-resources` and `explain`.
- `logcli` already supports bounded log queries and structured output with `-o jsonl`, but that output is opt-in rather than the default contract.
- Elastic is highly machine-friendly through its JSON APIs even though its first-party CLI story for log querying is weaker.
- Existing tools are agent-usable. The opportunity for `obs` is to be agent-native.

Use that framing in docs, code comments, issues, and future product decisions.

## Product Requirements For An Agent-Native Observability CLI

### 1. Structured output is the default contract

Requirement:

- JSON is the default for bounded responses.
- NDJSON is the default for streaming or incremental responses.
- Errors are structured payloads, not free-form prose.
- Stderr is reserved for hints, warnings, and runtime diagnostics.

Why it matters:

- Agents should not need to remember extra flags just to get parseable output.
- Humans can always opt into table or YAML output later, but agents need a stable machine-first baseline.

Implementation guidance:

- Never make table output the default for a new command.
- Keep field names stable once released.
- Make sure dry-run previews are also structured.
- If a command cannot return compact JSON, it should stream NDJSON or write large artifacts to a file.

### 2. Exit codes must be semantic and documented

Requirement:

- Exit codes must represent failure classes, not just generic success vs failure.
- Error payloads must also include a machine-readable kind.

Why it matters:

- Agents should be able to branch on `auth_error`, `validation_error`, `query_too_broad`, `timeout`, or `provider_error` without scraping stderr text.

Implementation guidance:

- Keep the exit code table stable in `README.md` and in tests.
- Add new error kinds only when they materially change recovery behavior.
- Prefer a stable `kind` field plus optional details over provider-specific raw text.

### 3. Schema and capability introspection must be first-class

Requirement:

- Agents must be able to inspect command contracts before guessing flags.
- Introspection should expose required flags, defaults, supported outputs, and provider capabilities.

Why it matters:

- `kubectl` is strong here for Kubernetes resources.
- `logcli` mainly offers help text plus backend label discovery.
- `obs` should bring schema-first discovery to observability workflows, not just resource definitions.

Implementation guidance:

- Keep `obs schema` useful as a machine-readable contract, not just a help mirror.
- Expose differences between provider capabilities instead of hiding them.
- Prefer explicit contract fields like `supports_tail`, `supports_labels`, `default_since`, `max_limit`, and supported output modes.

### 4. Runtime discovery should exist where it improves adaptability

Requirement:

- The CLI should keep a stable core command surface while still being able to discover provider and environment capabilities at runtime.

Why it matters:

- `kubectl` already proves that runtime discovery is powerful.
- Observability backends differ widely in supported labels, signals, query features, and helper opportunities.

Implementation guidance:

- Keep core primitives stable.
- Let schema output and provider metadata expose runtime-specific capabilities.
- If a provider cannot support a feature, fail with a typed unsupported-capability response rather than silently degrading.

### 5. Syntax should stay uniform across signals and providers

Requirement:

- A user or agent should learn one mental model and reuse it across logs, metrics, traces, and future providers.

Why it matters:

- `kubectl` is consistent inside Kubernetes.
- `logcli` is excellent inside Loki.
- `obs` should apply that consistency across the observability stack.

Implementation guidance:

- Prefer patterns like `obs query <domain>`, `obs tail <domain>`, `obs schema`, `obs doctor`, `obs profile`.
- Reuse flag names like `--since`, `--until`, `--limit`, `--output`, `--profile`, and `--dry-run` everywhere possible.
- Keep provider-specific helpers namespaced under the provider or workflow area.

### 6. Skills, recipes, and reusable workflows belong in the repo

Requirement:

- The repo should include agent-facing usage guidance, recipes, and skills for common workflows.

Why it matters:

- Existing tools usually give you primitives and docs.
- Agent-native tooling should also ship reusable patterns so teams need less prompt engineering.

Implementation guidance:

- Keep `skills/` aligned with real commands.
- Add or update recipes when a new helper materially changes an investigation flow.
- Prefer short, composable workflows over giant one-shot prompts.

### 7. Agent integration must be explicit, not accidental

Requirement:

- The project should contain first-party instructions that tell agents how to use the CLI safely and efficiently.

Why it matters:

- Many tools are scriptable.
- Far fewer are packaged with agent-specific context, rules, and examples.

Implementation guidance:

- Keep `docs/agent-guide.md` and this file current.
- Document which commands are best for triage, bounded fetching, previews, and streaming.
- Prefer machine-readable schema output over long natural-language instructions when both are possible.

### 8. Guardrails for LLM failure modes are a core feature

Requirement:

- The CLI must actively reduce common agent mistakes: unbounded queries, malformed requests, giant outputs, unsafe follow mode, and accidental leakage of sensitive data.

Why it matters:

- `kubectl` and `logcli` have useful safeguards, but they are not primarily designed around LLM failure modes.
- An agent-native observability CLI should be.

Implementation guidance:

- Require or default a time window on queries.
- Apply conservative limits by default.
- Cap follow mode with explicit poll or line limits.
- Validate flags before network calls.
- Use dry-run previews to show the exact backend request.
- Reject obviously dangerous or nonsensical combinations early with typed validation errors.

### 9. Context-window control must be deliberate

Requirement:

- Commands should help agents request only the amount of data they can actually use.

Why it matters:

- Observability systems can return huge payloads.
- The problem is not just query cost. It is context cost.

Implementation guidance:

- Prefer summary-friendly outputs and compact default fields.
- Support explicit field selection, summaries, and pagination or cursor-style access.
- Keep default limits small and documented.
- Stream large result sets as NDJSON instead of returning a single giant blob.
- Make stderr concise and non-duplicative.

### 10. High-level helpers should solve real workflows

Requirement:

- The CLI should include helper commands that package common multi-step investigations.

Why it matters:

- `kubectl` and `logcli` give excellent primitives.
- Agents still need higher-level workflows like incident summaries, deployment regressions, or trace-to-logs correlation.

Implementation guidance:

- Keep helpers prefixed with `+`.
- Helpers should compose primitives rather than bypassing core contracts.
- Do not add a helper for a single backend call that the primitive command already handles well.
- Add helpers only when they reduce repeated agent orchestration.

Examples worth pursuing later:

- `obs loki +recent-errors`
- `obs loki +incident-window`
- `obs workflow +deployment-regression`
- `obs workflow +pod-root-cause`
- `obs workflow +trace-to-logs`

### 11. Sanitization and redaction should happen before model consumption

Requirement:

- The CLI should be able to redact or block sensitive content before it reaches the agent context.

Why it matters:

- Logs often contain tokens, emails, user payloads, stack traces, and prompt-injection-like strings.
- Raw observability data is exactly where agents are most likely to ingest sensitive or adversarial text.

Implementation guidance:

- Redact secrets and auth material by default in previews, diagnostics, and config output.
- Add typed warnings when content has been sanitized.
- Consider future sanitization modes like `warn`, `redact`, and `block`.
- Never print bearer tokens, API keys, or auth headers in full.

### 12. Minimize the need for custom wrapper scripts

Requirement:

- If teams would otherwise build a wrapper around `kubectl`, `logcli`, or provider APIs to make them safe and predictable for agents, that wrapper behavior probably belongs in `obs`.

Why it matters:

- Existing tools work, but teams often rebuild the same layer around them: output normalization, safety limits, error taxonomy, and workflow composition.

Implementation guidance:

- Every new command should answer: "What wrapper logic does this eliminate for users?"
- If a feature only exposes a raw provider flag and does not improve the agent contract, it is lower priority.
- Prefer productized defaults over requiring every team to reinvent them.

## Query Breadth And Database Safety

This project should never execute the observability equivalent of `kubectl get -A` or an unbounded database query by accident.

### Safe defaults

- Default a short time window such as `15m` or `1h`.
- Default a conservative result limit.
- Default to compact fields, never `select all fields` behavior.
- Default to a current profile or current scope, not every tenant, namespace, service, or cluster.

### Broad queries must be explicit

- Global scope flags like `--all-namespaces`, `--all-services`, `--all-tenants`, or long windows like `--since 30d` should require explicit user intent.
- If the estimated result size is too large, fail with a structured error rather than trying to be helpful by returning a giant payload.

### Prefer estimate-before-execute

When practical, do one of these before a potentially large query:

- ask the provider for cardinality or volume information
- run a lightweight stats or metadata call
- estimate the request size from label selectors, time window, and limit

### Typed broad-query failure

Prefer errors shaped like this:

```json
{
  "kind": "query_too_broad",
  "message": "query would exceed the safe default context budget",
  "estimated_rows": 8200000,
  "suggestions": [
    "reduce --since to 1h",
    "add --selector '{service=\"payments\"}'",
    "use --limit 200",
    "use a summary helper instead of raw query"
  ]
}
```

This is much more useful to an agent than a generic timeout or provider error.

## How To Evaluate New Features

Before adding a new command, helper, provider, or flag, answer these questions:

1. Does this improve the machine contract, or does it only expose more backend surface area?
2. Does this reduce prompt engineering or wrapper code for agents?
3. Does this keep output bounded by default?
4. Does this need schema exposure?
5. Does this introduce a new failure class that deserves a typed error kind or exit code?
6. Does this belong in a helper instead of a primitive, or vice versa?
7. If this feature returns sensitive content, where will redaction happen?

If the answer to most of these is "no", the feature probably does not belong in the MVP.

## Implementation Checklist For Agents Working In This Repo

When you add or change behavior:

- update the command implementation
- update `internal/schema/` if the contract changes
- update `README.md` when user-visible behavior changes
- update `docs/agent-guide.md` if agent guidance changes
- update or add tests for validation, output contract, and error typing
- update `skills/` if a workflow or helper changed

When you add a helper:

- make sure a primitive equivalent already exists or is added alongside it
- keep the helper composable and bounded
- document why it is a workflow, not just a thin alias

When you add provider support:

- keep provider-specific details behind stable domain contracts
- expose capability differences in schema output
- do not let one provider's raw API shape leak into the entire CLI UX

## Development Commands

Use these commands before finishing work:

```bash
make fmt
make test
make build
```

## Final Principle

If a change makes `obs` feel more like a thin wrapper around provider CLIs and less like a reliable agent operating surface, rethink it.
