# Architecture

## Goals

- Keep the CLI easy to extend as observability domains and providers grow.
- Protect the output contract so agents can rely on it.
- Separate command UX, config resolution, provider logic, and rendering.

## Package Boundaries

- `cmd/obs/`: process entrypoint and exit handling.
- `internal/cli/`: Cobra command tree, global flags, runtime wiring.
- `internal/config/`: config discovery, precedence rules, profile management, secret redaction.
- `internal/provider/`: stable domain interfaces and request/response contracts.
- `internal/provider/loki/`: Loki implementation and request previews.
- `internal/providers/`: provider factory and registry boundary.
- `internal/output/`: JSON, NDJSON, YAML, CSV, and table renderers.
- `internal/schema/`: provider and command contracts exposed to humans and agents.
- `internal/validate/`: reusable input validation and time range parsing.
- `internal/version/`: build metadata injected at release time.

## Key Design Decisions

### Stable primitives first

The MVP exposes a static top-level command surface:

- `query logs`
- `tail logs`
- `labels list`
- `labels values`
- `series list`
- `schema`
- `doctor`
- `profile`

This keeps the API stable while still leaving room for provider-specific capability growth.

### Machine-first output

- Default output is JSON.
- Tail mode defaults to NDJSON unless the user explicitly selects another format.
- Errors are structured and typed.

### Dry-run previews

Each primitive command can emit a normalized request preview. That gives agents visibility into what will be sent to the backend without burning network or tokens.

### Helpers complement primitives

Helpers are prefixed with `+` and live under provider namespaces. They compose primitive behavior but do not create a second CLI surface that bypasses the core contracts.

### Config precedence

Flags override env vars, env vars override profile config, and profiles override defaults. Secrets can come from direct env vars or indirection fields such as `token_env`.

## Extending the Project

To add a new provider later:

1. Implement the `internal/provider.Provider` interface.
2. Register the provider in `internal/providers/registry.go`.
3. Add schema metadata in `internal/schema/`.
4. Add docs, examples, and smoke tests.

To add a new observability domain later:

1. Add new domain request and response contracts in `internal/provider/`.
2. Add primitive commands in `internal/cli/`.
3. Update the schema catalog and output renderers.
4. Add provider support incrementally.
