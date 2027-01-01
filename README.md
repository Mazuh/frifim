# Frifim

**Home life, sorted.**

A shared space to plan, manage, and coordinate life at home. Source code is freely available.

## Public landing page

The static landing page in `docs/landing/` can be viewed without running the Go app or PostgreSQL. From the repository root, run:

```sh
make docs
```

Open [http://localhost:8766](http://localhost:8766), or use the computer's LAN IP and port 8766 from another device on the same Wi-Fi network. This command serves only `docs/landing/` and can run alongside the application and the mockups. Override the port with `make docs DOCS_PORT=9000`, and stop the server with Ctrl+C.

To publish it on GitHub Pages, open the repository's **Settings → Pages** and choose **GitHub Actions** as the source. From the **Actions** tab, run **Publish landing page** on `main`. The manual workflow publishes only `docs/landing/`. The site uses static HTML and CSS with relative asset paths and requires no build step. See [GitHub's publishing source documentation](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site). The expected project URL is `https://mazuh.github.io/frifim/`.

## Stack and architecture

Go 1.27.5, standard `net/http` and `log/slog`, templ 0.3.1118, HTMX 4.0.2, Tailwind CSS 4.3.5, PostgreSQL 19.0, pgx 5.14.1, sqlc 1.32.0, Goose 3.30.2 and Air 1.68.0. Versions are pinned in `.tool-versions`, `go.mod`, `Makefile`, frontend installation script and container definitions. Go serves locally embedded HTML resources, CSS and JavaScript. PostgreSQL runs independently and startup validates connectivity using a generated `SELECT 1` query. Migrations are embedded and run explicitly before deploying a new executable. The HTTP server handles SIGINT/SIGTERM and bounded shutdown. Future SSE handlers can manage their own write deadlines using `http.ResponseController`; background workers can use the process cancellation context.

```
cmd/server/          application wiring and executable commands
internal/config/     environment configuration
internal/database/   pooling, database checks, migration runner
internal/database/queries/  generated sqlc code
internal/http/       HTTP routing and handlers
internal/i18n/       locale selection and UI translations
internal/views/      templ components
internal/assets/     CSS input and embedded frontend files
db/migrations/       Goose SQL migrations
db/queries/          sqlc SQL inputs
deployments/         Compose and systemd configuration
scripts/             development tool and watcher scripts
```

Official references: [Go](https://go.dev/doc/), [templ](https://templ.guide/), [HTMX](https://htmx.org/docs/), [Tailwind](https://tailwindcss.com/docs/installation/tailwind-cli), [pgx](https://github.com/jackc/pgx), [sqlc](https://docs.sqlc.dev/), [Goose](https://github.com/pressly/goose), [PostgreSQL](https://www.postgresql.org/docs/), [Docker Compose](https://docs.docker.com/compose/).

## Prerequisites and first-time setup

Install Go, Git, Make, curl, Docker Engine/Desktop and Docker Compose v2. The optional asdf setup pins Go:

```sh
asdf plugin add golang https://github.com/asdf-community/asdf-golang.git
asdf install
make setup
```

`make setup` installs the pinned Go tools and standalone Tailwind into `.tools/`, downloads HTMX, generates source and CSS, downloads Go dependencies and creates `.env` if missing. The first run requires Internet access. macOS and Linux AMD64/ARM64 are supported for development.

## Running locally and development workflow

```sh
make dev
```

Visit [http://localhost:8080](http://localhost:8080). `make dev` starts PostgreSQL and a local Mailpit inbox, applies database migrations, generates code, runs Air and watches Tailwind CSS. Save Go, templ, SQL or frontend asset files to rebuild/restart automatically. Stop the watchers with Ctrl+C. `make db-down` stops the development database and preserves its data. Run `make fmt` before committing.

The server binds to all interfaces by default. On another device on the same trusted Wi-Fi network, use the computer's LAN IP and port 8080. On macOS find the address with `ipconfig getifaddr en0`, or on Linux use `hostname -I`. Allow the port through your local firewall if necessary.

To compare the application with the static interface prototype, run the following in a separate terminal (requires Python 3):

```sh
make mockups
```

Visit [http://localhost:8765](http://localhost:8765) or use the computer's LAN IP and port 8765. The prototype can run alongside `make dev` and does not require the database or generated assets. Use `make mockups MOCKUP_PORT=8767` to choose another port, and Ctrl+C to stop the mockup server. See the [prototype README](mockups/README.md) for available screens.

### Authentication

Development registration is enabled through `REGISTRATION_ENABLED`. If you already have a `.env` from an earlier version, copy the new authentication settings from `.env.example` into it, keeping your existing database credentials. The application emails a 24-hour signup link, which lets the verified recipient choose a display name and password. Open the local test inbox at [http://localhost:8025](http://localhost:8025). Mailpit captures mail locally. Use fictional addresses and passwords for HTTP development testing. If connecting from another device, set `APP_BASE_URL` to the development machine's LAN origin so links point to that address. The inbox and SMTP ports bind to loopback.

The account screen supports language, appearance, display name, changing the password, signing out of the current session, and signing out of all sessions. Passwords are hashed with Argon2id. Sessions have a 30-day absolute expiry, and email links use separately generated random tokens with stored SHA-256 digests.

For administrator-assisted password recovery, run the following from the server with its usual deployment environment loaded. The command sends a single-use link valid for one hour to the registered address.

```sh
bin/frifim user reset-password user@example.com
```

Configure `SMTP_ADDR`, `SMTP_FROM`, `SMTP_USERNAME` and `SMTP_PASSWORD` for a STARTTLS SMTP service, and `APP_BASE_URL` for the public HTTPS origin. Registration defaults to disabled. Closing registration prevents new signup-link requests, and links already issued can be used until their 24-hour expiry. The development options `AUTH_ALLOW_INSECURE_HTTP=true` and `SMTP_STARTTLS=false` are intended for local testing. Rate limits use the directly connected peer address and a bounded in-process store; configure any future reverse proxy and public registration policy deliberately.

## Configuration

Copy `.env.example` to `.env` and set values using shell-compatible syntax, quoting values that contain shell metacharacters. The Makefile sources this file for local commands. For direct executable use, export the variables or use your process manager. Production uses an independent environment file.

| Variable | Default / usage |
| --- | --- |
| `HTTP_ADDR` | `:8080` (all interfaces) |
| `HTTP_READ_TIMEOUT` | `10s` |
| `HTTP_READ_HEADER_TIMEOUT` | `5s` |
| `HTTP_WRITE_TIMEOUT` | `30s` |
| `HTTP_IDLE_TIMEOUT` | `60s` |
| `SHUTDOWN_TIMEOUT` | `10s` |
| `DATABASE_URL` | Required PostgreSQL DSN; development example uses localhost |
| `DB_MAX_CONNS` | `4` |
| `DB_STARTUP_TIMEOUT` | `15s` |
| `APP_BASE_URL` | Origin used in account email links |
| `REGISTRATION_ENABLED` | `false` (enabled in the development example) |
| `AUTH_ALLOW_INSECURE_HTTP` | `false` (development opt-in) |
| `SMTP_ADDR` | SMTP host and port |
| `SMTP_FROM` | Email sender address |
| `SMTP_USERNAME`, `SMTP_PASSWORD` | Optional SMTP credentials |
| `SMTP_STARTTLS` | `true` |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Compose initialization values |
| `APP_BIND_ADDR`, `APP_PORT`, `APP_VERSION` | Production Compose listener address (loopback by default), host port and image tag |

Use a URL-encoded password in a DSN when it contains special characters. PostgreSQL credentials are initialized on first volume creation; changing the environment alone does not rotate existing credentials.

## Internationalization

Frifim supports English (United States, `en-US`), Portuguese (Brazil, `pt-BR`), and Spanish (Spain, `es-ES`). Select a language explicitly or follow the browser. The server uses the saved account preference for signed-in account pages and the browser preference cookie for public pages. Automatic language selection follows `Accept-Language`, including regional variants of supported languages, and defaults to English.

Signup and password recovery links can carry the email language as a hint for guests without an explicit browser preference. Account preferences are stored independently of the browser cookie. An operator-issued password reset email uses the recipient's saved language or English when the account follows the browser.

The server sets the HTML and HTTP content language. UI and email translations are typed `Locale` fields, with a separate Go file for each language in `internal/i18n`. When adding a field, update all three files. The catalog completeness test checks that each message has a nonempty translation. Source code and technical documentation use English.

## Database management

```sh
make db-up
make migrate-create name=example
make migrate-up
make migrate-status
make migrate-down
make db-down
```

Create migrations only when schema changes are needed. Edit the new SQL file with Goose Up and Down statements. The baseline uses only `SELECT 1`. Migrations are versioned, transactional by default and explicitly applied using the executable. Apply one deployment's migrations at a time. Review rollback SQL and back up data before destructive migrations. `migrate-down` reverses the most recent migration.

## Code generation and checks

```sh
make generate
make fmt
make lint
make test
make test-integration
make test-coverage
```

Edit `.templ` files, SQL migrations and queries, and `internal/assets/input.css`. Commit generated `*_templ.go`, `internal/database/queries/*.go`, compiled `internal/assets/static/app.css`, vendored `htmx.min.js` and frontend license files, `go.mod` and `go.sum`. Keep `.tools/`, `bin/`, `tmp/` and local environment files out of Git. Unit tests require no database; integration tests have an `integration` build tag and use the development DSN. `make lint` uses Go vet and formatting checks. `make clean` removes build outputs.

### Code coverage

`make test-coverage` starts the development database, applies migrations and runs the unit and integration tests with cross-package statement coverage. The combined report excludes generated templ and sqlc Go code and enforces a minimum of 80% coverage for handwritten Go code.

The function report and locally viewable HTML report are written to `tmp/coverage/functions.txt` and `tmp/coverage/coverage.html`. The Make variable `COVERAGE_MIN` configures the threshold.

## Continuous integration

GitHub Actions runs on every pull request, push to `main`, and manual invocation from the Actions tab. It checks generated files and formatting, runs linting and unit tests, applies migrations and runs integration tests against temporary PostgreSQL, enforces the combined coverage threshold and reports it in the job summary, and builds Linux AMD64/ARM64 executables and production container images. Deployments remain manual.

## Production builds

```sh
make setup
make build
make build-linux
file bin/frifim-linux-*
```

The Linux executables support AMD64 and ARM64, with CGO disabled. They contain compiled HTML components, static CSS, HTMX and SQL migrations. Production requires an executable, a reachable PostgreSQL service and an HTTPS frontend. Configure SMTP for signup and administrator-assisted recovery. The executable exposes `migrate up`, `migrate status`, `migrate down`, `healthcheck [URL]` and `user reset-password EMAIL` commands.

## Docker Compose deployment (recommended)

Install Docker and Compose on your Linux server. From the repository root:

```sh
cp deployments/production.env.example .env.production
chmod 600 .env.production
openssl rand -hex 32
```

Replace both password placeholders with the generated value. Keep `DATABASE_URL` pointed at the Compose service `db`. Set `APP_VERSION` to a release identifier for updates and set `APP_BASE_URL` to the actual HTTPS origin. Configure a TLS-terminating reverse proxy on the same host to forward requests to the loopback app port while preserving the original Host. Exclude query strings on `/signup/verify` and `/reset` from access logs because they carry one-time credentials. Configure SMTP before enabling registration. Then:

```sh
docker compose --env-file .env.production -f deployments/compose.prod.yml up -d --build
docker compose --env-file .env.production -f deployments/compose.prod.yml ps -a
docker compose --env-file .env.production -f deployments/compose.prod.yml logs app migrate
```

Compose waits for PostgreSQL, runs the one-shot embedded Goose migration command, and then starts the non-root application container. PostgreSQL is stored in a named volume and has no published host port. `/healthz` checks SQL connectivity. Visit the HTTPS origin configured in `APP_BASE_URL`. The Compose application port binds to loopback by default for the reverse proxy. The scratch runtime contains only the executable and CA certificates. To explicitly build another architecture, use `docker build --platform linux/amd64 -t frifim:amd64 .` or `docker build --platform linux/arm64 -t frifim:arm64 .`.

## Native Linux deployment

Provision PostgreSQL on the host or a reachable server. For example, with PostgreSQL administrative access on the database host:

```sh
sudo -u postgres createuser --pwprompt frifim
sudo -u postgres createdb -O frifim frifim
```

On the application host choose the executable matching `uname -m` (`aarch64` for ARM64 and `x86_64` for AMD64). Copy it and the checked-in service definition to the host, then install:

```sh
sudo useradd --system --no-create-home --shell /usr/sbin/nologin frifim
sudo install -d /opt/frifim /etc/frifim
sudo install -m 755 bin/frifim-linux-arm64 /opt/frifim/frifim
sudo install -m 600 deployments/production.env.example /etc/frifim/frifim.env
sudoedit /etc/frifim/frifim.env
sudo install -m 644 deployments/frifim.service /etc/systemd/system/frifim.service
```

Set `DATABASE_URL` for the actual host, database and credentials, `HTTP_ADDR` to the loopback listener, and `APP_BASE_URL` to the actual HTTPS origin. Use certificate-verified TLS for remote database connections where supported. Configure the HTTPS reverse proxy as in the Compose instructions. The root-owned environment file is read by systemd. To apply migrations, export it in a privileged shell and run the executable as the service user:

```sh
sudo sh -c 'set -a; . /etc/frifim/frifim.env; set +a; exec runuser -u frifim -- /opt/frifim/frifim migrate up'
sudo systemctl daemon-reload
sudo systemctl enable --now frifim
sudo systemctl status frifim
sudo journalctl -u frifim -f
```

Use `sudo systemctl restart frifim` after changing configuration. Access the configured HTTPS origin through the reverse proxy. For fictional-account LAN testing use the explicit HTTP development settings described in the authentication section.

## Raspberry Pi

Use Raspberry Pi OS 64-bit and check `uname -m` returns `aarch64`. For Compose, install Docker with the ARM64 Compose plugin and follow the Compose instructions. The same Dockerfile builds on AMD64 and ARM64. For native deployment, run `make build-linux` on your workstation and copy `bin/frifim-linux-arm64` and deployment files to the Pi using `scp`. Use the native installation steps. The default pool size fits a small server; adjust according to actual load. Store PostgreSQL data on persistent reliable storage.

## Backup and restore

For Compose, define this helper in your shell in the repository root:

```sh
prod() { docker compose --env-file .env.production -f deployments/compose.prod.yml "$@"; }
prod exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > frifim.dump
```

Copy backups off the server. To restore into an empty recovery database inside the running database container, then verify before switching the application DSN:

```sh
prod exec -T db sh -c 'createdb -U "$POSTGRES_USER" frifim_recovery'
prod exec -T db sh -c 'pg_restore --exit-on-error -U "$POSTGRES_USER" -d frifim_recovery' < frifim.dump
```

On native deployments use `pg_dump -Fc -d "$DATABASE_URL" > frifim.dump` and `pg_restore --exit-on-error -d "$RECOVERY_DATABASE_URL" frifim.dump` with a newly provisioned empty database. Use client tools matching the server major version.

## Updates and rollback

Take a backup, inspect the new migrations and choose a unique `APP_VERSION`. With the `prod` helper above:

```sh
prod build
prod stop app
prod rm -f migrate
prod up -d
prod ps -a
```

For rollback, stop the application and determine schema compatibility. If a rollback migration is required, run `prod run --rm migrate migrate down` while the newer image is still selected. Set `APP_VERSION` to the previous locally retained image tag and run `prod up -d --no-build` after removing the old migration container. Do not remove the database volume. Restore from backup when migrations cannot safely reverse the change.

For native updates, stop the service, retain the previous executable, install the new one and run `migrate up` using the environment and service user as documented above. Start the service and verify `/healthz`. For rollback, stop the service, reverse compatible migrations using the newer binary or restore a backup, replace it with the retained binary and start the service.

## Troubleshooting

- Startup errors: check the DSN, Compose database health, port availability and credentials. Use `make db-up` and `make migrate-status`.
- Missing assets or generated files: run `make setup` and `make generate`. Verify `/assets/app.css` and `/assets/htmx.min.js` in the browser network panel.
- Watcher problems: restart `make dev` and inspect Air's build output. Ensure the tools are installed and Go is on PATH.
- LAN connection failures: verify the address, port and firewall, and ensure the devices share a network that permits peer connections. Open the LAN URL from the server first.
- Production problems: inspect service logs and the migration container status. `curl -i http://localhost:8080/healthz` should return HTTP 204.

## License

© [Mazuh](https://github.com/Mazuh),
released under the [MIT License](LICENSE).
