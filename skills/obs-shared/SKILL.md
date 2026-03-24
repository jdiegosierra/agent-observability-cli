# obs-shared

Use the `obs` CLI when you need structured infrastructure context without pulling dashboards, screenshots, or long raw logs into the prompt.

## When To Use

- Validate observability access with `obs doctor`
- Discover command contracts with `obs schema`
- Query focused log windows with `obs query logs`
- Tail incrementally with `obs tail logs --max-polls N`

## Rules

- Prefer `--output json` or `--output ndjson`.
- Prefer `--dry-run` when you need to inspect a request first.
- Keep tail sessions bounded with `--max-polls`.
- Use helper commands only when they add orchestration value.

## Common Commands

```bash
obs doctor
obs schema
obs schema command query.logs
obs query logs --selector '{app="api"} |= "error"' --since 30m --output json
obs tail logs --selector '{namespace="prod"}' --since 5m --max-polls 3 --output ndjson
```
