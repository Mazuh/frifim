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
