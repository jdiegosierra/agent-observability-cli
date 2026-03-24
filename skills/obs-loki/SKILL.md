# obs-loki

Loki-focused incident triage skill for `obs`.

## Typical Flow

1. Validate config with `obs doctor`
2. Pull recent failures with `obs loki +recent-errors`
3. Zoom around a timestamp with `obs loki +incident-window`
4. Follow updates with `obs tail logs --max-polls N`

## Recipes

```bash
obs loki +recent-errors --selector '{namespace="prod"}' --since 15m --limit 50

obs loki +incident-window \
  --selector '{app="api"}' \
  --at 2026-03-24T10:15:00Z \
  --before 10m \
  --after 20m

obs labels values --label pod --since 1h
obs series list --match '{app="payments"}' --since 30m
```
