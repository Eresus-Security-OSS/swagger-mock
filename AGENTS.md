# Project guidance

## What this project is

`swagger-mock` is a Go CLI and HTTP server for serving deterministic, useful mock APIs from Swagger/OpenAPI documents. Its runtime behavior is configured through a user-authored `swagger-mock.json` file. That file is intended to be an extensible API for describing in-memory key/value data, relationships between records, expiry, and response behavior.

The `swagger-mock skill` CLI command has a separate, narrow responsibility: print a reusable skill/instruction document for an AI agent. The agent reads the user's Swagger/OpenAPI file and authors `swagger-mock.json`. The CLI command itself does not inspect the spec, generate the config, or invoke an AI model.

## Design principles

- Keep the config understandable, explicit, and extensible. Prefer versioned structured data over ad hoc magic fields.
- Make mock behavior deterministic by default. Any randomization should be explicit and seedable.
- Treat relationships and shared in-memory state as first-class concepts so different endpoints can return coherent records.
- Define cache semantics precisely: key identity, missing values, writes, expiry, and concurrency must be predictable.
- Keep parsing/validation, runtime execution, HTTP serving, and CLI concerns in separate packages with clear boundaries.
- Return actionable errors that identify the config path or operation that failed.
- Preserve compatibility as the config evolves. Add a config version and plan migrations before changing established semantics.
- Avoid implementing speculative features before the core config-to-response path is clear and usable.
- Keep the generated skill concise, portable, and honest about ambiguity. It should guide the agent to inspect the supplied API description, author config, validate references, and document assumptions.

## Intended architecture

The repository is expected to grow around these responsibilities (adapt names to the code as it appears):

- `cmd/swagger-mock`: process entry point and command wiring only.
- `internal/config`: load, decode, validate, and version `swagger-mock.json`.
- `internal/spec`: parse supported Swagger/OpenAPI versions and expose a normalized API model.
- `internal/runtime` (or equivalent): in-memory store, relationship resolution, expiry, and request execution.
- `internal/server`: HTTP routing and request/response integration with the runtime.
- `internal/skill`: embedded or otherwise maintained skill text printed by the `skill` command.

Keep implementation internal until a stable public Go API is intentionally designed.

## Roadmap

This is a planning guide, not a demand to implement every item. Revisit priorities as the initial code and user needs take shape.

### Phase 1: Define the contract

- Settle the `swagger-mock.json` top-level shape and a required config version.
- Define the data model for named records/collections and key/value entries.
- Specify relationship forms (for example, foreign-key lookup, one-to-many, and embedded/reference behavior), including missing-target behavior.
- Specify expiry (duration/clock semantics, refresh behavior, and expired-entry behavior) and whether config entries can be overridden at startup.
- Define how operations map to HTTP method/path/status and how request parameters select or mutate data.
- Write small illustrative configs before locking implementation details.

### Phase 2: Build the vertical slice

- Add the CLI skeleton and `swagger-mock skill` command that prints the maintained skill text to stdout.
- Load and validate a minimal `swagger-mock.json` with clear errors.
- Implement a deterministic in-memory store and one relationship resolution path.
- Serve at least one configured endpoint from the store through the HTTP server.
- Keep an example Swagger document and matching config as the end-to-end usage reference.

### Phase 3: Make state useful

- Add request-driven selection, filtering, pagination, and safe CRUD-like mutations where defined by config.
- Support expiry with an injectable clock for predictable behavior and clear boundary semantics.
- Ensure concurrent requests cannot corrupt shared state; define atomicity for each mutation.
- Add reset/seed behavior for repeatable local development sessions.

### Phase 4: Improve authoring and compatibility

- Expand the printed skill with a reliable workflow: inspect spec, infer schemas and likely relationships, create config, check references and route coverage, then summarize assumptions.
- Support the Swagger/OpenAPI versions the project chooses, with explicit diagnostics for unsupported constructs.
- Add config versioning and migration or compatibility rules as the format evolves.
- Consider validation/inspection CLI commands only when they solve a demonstrated workflow need.

### Phase 5: Operational polish (optional)

- Consider hot reload, structured request logs, configurable bind address, graceful shutdown, and health endpoints.
- Consider pluggable persistence or external data sources only if in-memory behavior proves insufficient; keep the core lightweight.
- Consider scenario switching, deterministic fixture generation, and reusable presets as optional layers over the base config.

## Working agreements

- Before adding behavior, identify which layer owns it and keep the change focused on that layer.
- Update examples and user-facing help when the config or CLI contract changes.
- Do not claim the skill generates a “perfect” mock: it should produce a coherent config and call out inferred or underspecified behavior.
- Do not add dependencies or broad abstractions without a concrete need.
- When the user asks for implementation, inspect the current code and repository state first, then implement the smallest complete slice that satisfies the request.
