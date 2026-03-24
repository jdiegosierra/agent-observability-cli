# Agent Guide

`obs` is designed so an agent can discover infrastructure context with small, structured payloads.

## Core Rules

- Start with `obs doctor` when credentials, profiles, or connectivity are uncertain.
- Use `obs schema` before guessing flags or command ids.
- Prefer `--output json` for bounded queries and `--output ndjson` for incremental updates.
- Use `--dry-run` when the agent needs to inspect the exact provider request without spending network budget.
- Use `--max-polls` with `obs tail logs` to keep follow mode bounded.
- Keep stderr out of the agent context unless the hint is directly actionable.

## Recommended Flows

### Quick triage

```bash
obs doctor
obs loki +recent-errors --selector '{namespace="prod"}' --since 15m --output json
```

### Narrow a failure around a timestamp

```bash
obs loki +incident-window \
  --selector '{app="api"}' \
  --at 2026-03-24T10:15:00Z \
  --before 10m \
  --after 15m \
  --output json
```

### Follow safely during an active incident

```bash
obs tail logs \
  --selector '{namespace="prod"} |= "panic"' \
  --since 5m \
  --max-polls 5 \
  --output ndjson
```

### Inspect the request before execution

```bash
obs query logs \
  --selector '{service="payments"} |= "timeout"' \
  --since 30m \
  --dry-run
```

## Stable Expectations

- Success payloads are emitted to stdout.
- Errors are structured and emitted to stdout.
- Hints and runtime diagnostics go to stderr.
- Exit codes are stable and reflect failure class.

## Current Boundaries

- Logs only for now.
- Loki is the only provider in the MVP.
- Helpers are intentionally small and composable; they do not replace primitive commands.
