# Engineering guidelines

- Frifim is a Go modular monolith using net/http, templ, HTMX and Tailwind CSS. PostgreSQL uses pgx pooling, sqlc and Goose.
- Wire dependencies explicitly in `cmd/server`. Keep configuration, HTTP handlers, views and database access in their respective packages. Pass contexts down, wrap errors and log through slog. Avoid global mutable state and speculative layers.
- Use standard Go conventions and tests. Run `make fmt`, `make generate`, `make lint` and `make test` before completing changes. Run `make test-integration` for database changes when PostgreSQL is available.
- Use `make setup` for pinned tools and `make dev` for local development. Update `.tool-versions`, Makefile and Dockerfile together when upgrading Go. Pin all dependencies and maintain go.sum.
- Edit `.templ`, SQL and CSS input files; regenerate and commit generated Go and compiled CSS. Commit the pinned HTMX distribution. Never edit generated Go manually.
- Create migrations with `make migrate-create name=example`. Include Goose Up and Down sections; never edit a migration already deployed. Keep schema changes compatible with any required rollback.
- Preserve embedded assets and migrations, independent unit tests, graceful shutdown, and ARM64 support. Future SSE handlers should explicitly manage write deadlines and job workers should respect cancellation.
- When applicable, leave a running local development server and provide a LAN URL (for example `http://192.168.1.10:8080`) so the user can test on their iPhone, iPad, MacBook and other devices on the network. Bind on all interfaces for LAN testing and verify the link where feasible.
- GitHub Actions CI verifies formatting, generated files, tests, PostgreSQL migrations, and Linux AMD64/ARM64 builds. Deployment is manual.

## Product and interface design

- Read [`docs/product-design.md`](docs/product-design.md) before planning or implementing product features or interface changes. It records the agreed scope, finance and shopping workflows, household behavior, palette, and remaining design questions.
- Use [`mockups/README.md`](mockups/README.md) to review the standalone interactive prototype. The mockups demonstrate the design direction and are separate from the Go application. The Home and shopping layouts, as well as detailed financial business rules, are still open to discussion.
- For authentication or signup planning, also read [`mockups/signup-notes.md`](mockups/signup-notes.md).

## AI and external assistants

- Keep core household functionality independent of AI providers. Use shared Go application operations from the web UI and future AI adapters, with the same validation, authorization, and transaction rules.
- When an AI feature is requested, use a hosted model API through a narrow adapter. Prefer structured responses, explicit tool schemas, and verifiable sources for external facts such as prices. Validate suggestions and preview consequential changes before applying them.
- Future assistant integrations should expose focused MCP tools through the official Go MCP SDK over Streamable HTTP. Prioritize direct local-network connections from Codex Desktop or compatible MCP clients. Begin with read-only operations and add write operations as needed. Use individual, revocable, scoped credentials tied to the same user identity and household permissions as the web UI. Add OAuth when required by the client or deployment, and keep PostgreSQL private.
- Keep the Raspberry Pi deployment viable. Choose a secure connection method for remote assistants when needed, checking current client eligibility and network requirements. Test tool contracts and authorization with deterministic fixtures; keep real model calls optional and outside routine CI.
- Introduce model and MCP dependencies only when a concrete feature needs them. Defer plugin packaging, OAuth infrastructure, and remote network exposure until there is an integration to deliver.

## Internationalization

- Support English (United States, `en-US`), Portuguese (Brazil, `pt-BR`), and Spanish (Spain, `es-ES`). Default to `en-US` when no supported language is requested.
- Write code, identifiers, comments, technical documentation, logs, database schemas, and commits in English. Keep user-facing translated strings centralized in `internal/i18n` and render them through templ.
- Resolve the locale per request. Use `Accept-Language` until explicit per-user language preferences exist. Future explicit preferences should take precedence. Translate visible messages in all supported locales, and use locale-aware dates, numbers, currencies, and pluralization when those features are introduced. Keep persisted data locale-independent.
