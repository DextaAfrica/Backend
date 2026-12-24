# Dexta Africa — Backend

A production-grade Go API serving the Dexta Africa Next.js frontend: a lightweight CMS for editorial content, a portfolio/journal/careers catalog, and the enquiry/newsletter integration boundary — with typed errors, env-driven configuration, and no hardcoded values anywhere in the request path.

## Stack

- Go 1.23, [chi](https://github.com/go-chi/chi) router on the standard `net/http`
- PostgreSQL via [pgx](https://github.com/jackc/pgx), schema migrations via [golang-migrate](https://github.com/golang-migrate/migrate)
- JWT admin auth ([golang-jwt](https://github.com/golang-jwt/jwt)) + bcrypt
- Struct validation via [go-playground/validator](https://github.com/go-playground/validator)
- Structured logging via the standard library's `log/slog`

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the layering, error boundary, and content model in depth.

## Start developing

Requires Docker.

```bash
cp .env.example .env   # fill in JWT_SECRET, ADMIN_BOOTSTRAP_*, etc.
make dev                # hot-reloading API (air) + Postgres, source bind-mounted
```

The API listens on `http://localhost:8080`. Configure `PORTAL_MODE=ops` or `PORTAL_MODE=admin`; deploy each with a different Compose project name, database, JWT secret, bootstrap account, CORS origin, and `BACKEND_SERVICE_MODULES`. The Backend stack now runs only the API and its private infrastructure; the frontends are deployed from Admin-portal. See [docs/PORTAL_ISOLATION.md](docs/PORTAL_ISOLATION.md). Log in as the bootstrap admin:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@dexta.africa","password":"<ADMIN_BOOTSTRAP_PASSWORD>"}'
```

### Two Docker setups: development vs. production

| | Dockerfile | Compose file | Behavior |
|---|---|---|---|
| **Development** | `Dockerfile.dev` | `docker-compose.dev.yml` | Full Go toolchain, [air](https://github.com/air-verse/air) hot reload, source bind-mounted, Postgres & Redis exposed on host ports |
| **Production**  | `Dockerfile`     | `docker-compose.yml`     | Multi-stage build → hardened, non-root Alpine runtime (`read_only`, `cap_drop: ALL`, healthchecks), no source mount, Postgres & Redis on internal network |

```bash
make help       # list all available Make targets
make dev        # docker compose -f docker-compose.dev.yml up --build
make prod       # docker compose up --build (supports ENV_FILE & PROJECT)
```

## Commands

Run `make help` to see all targets grouped by category (General, Local Development, Database & Migrations, Docker Development, Docker Production). Common commands:

```bash
make env              # create .env from .env.example if missing
make run              # go run ./cmd/api
make build            # compile to bin/api
make test-race        # go test -race ./... (matches CI)
make lint             # golangci-lint (falls back to go vet)
make dev / make dev-down     # hot-reloading local stack (Postgres + Redis + air)
make prod / make prod-down   # production-shaped stack (supports ENV_FILE & PROJECT)
make docker-build-dev        # build Dockerfile.dev standalone
make docker-build-prod       # build Dockerfile standalone with version metadata
```

## Configuration

Every tunable — database DSN, JWT secret, CORS origins, rate limits, the frontend revalidation webhook, the newsletter forwarding webhook — is read from the environment by `internal/config`, validated at startup, and never defaulted for anything sensitive. See [.env.example](.env.example) for the full, documented list.

## Project layout

```text
cmd/api/                     entrypoint: wires config → db → repos → services → handlers → server
internal/
├── config/                  env-driven configuration, validated at boot
├── apperror/                 the single error vocabulary (Code, HTTP status mapping)
├── domain/                  models + repository interfaces (no framework imports)
├── repository/postgres/     pgx implementations of the domain repository interfaces
├── service/                 business logic: validation rules, publish transitions,
│                             revalidation triggers, webhook forwarding
├── authtoken/                admin session JWT issue/verify
├── validator/                struct-tag validation → apperror.Error
├── db/                       connection pool + migrations runner
│   └── migrations/           000001_schema.up.sql / .down.sql — the whole schema, one file each way
├── logging/                  slog setup (JSON in prod, text in dev)
└── transport/http/
    ├── router.go              the full route table — public, rate-limited, admin
    ├── handlers/               one file per resource; request → service → response
    ├── request/                inbound DTOs + validation tags
    ├── response/               success/error envelope, the only place that writes JSON errors
    └── middleware/             request ID, logging, panic recovery, CORS, rate limiting, JWT auth
```

## API surface

All responses are JSON, wrapped as `{"data": ...}` on success or `{"error": {"code", "message", "fields"}, "request_id"}` on failure.

### Public

| Method | Path                          | Purpose                              |
|--------|-------------------------------|---------------------------------------|
| GET    | `/healthz` / `/readyz`        | Liveness / readiness probes           |
| POST   | `/auth/login`                 | Admin login → JWT                     |
| GET    | `/content/{key}`               | Published page content (`home`, `about`, `lifestyle`, `contact`, `careers`, `privacy`, `terms`, `cookies`, `accessibility`) |
| GET    | `/portfolio`, `/portfolio/{slug}` | Published developments (list/detail) |
| GET    | `/journal`, `/journal/{slug}`  | Published articles (list/detail)      |
| GET    | `/careers/listings`, `/careers/listings/{slug}` | Published job listings |
| POST   | `/enquiries`                   | Submit the contact form (rate-limited)|
| POST   | `/newsletter/subscribe`        | Subscribe (rate-limited)              |
| POST   | `/newsletter/unsubscribe`      | Unsubscribe (rate-limited)            |

### Admin (`Authorization: Bearer <token>` from `/auth/login`)

| Method | Path                                    | Purpose                        |
|--------|------------------------------------------|---------------------------------|
| GET/PUT| `/admin/content/{key}`                   | Read/write a page's content     |
| GET    | `/admin/content`                         | List every page                 |
| CRUD   | `/admin/portfolio[/{id}]`                | Manage developments             |
| CRUD   | `/admin/journal[/{id}]`                  | Manage articles                 |
| CRUD   | `/admin/careers/listings[/{id}]`         | Manage job listings             |
| GET    | `/admin/enquiries[/{id}]`                | Review submissions              |
| PATCH  | `/admin/enquiries/{id}/status`           | Mark new/read/archived          |
| GET    | `/admin/newsletter/subscribers`          | List subscribers                |

Saving content, portfolio, journal, or career entries fires a best-effort `POST` to `FRONTEND_REVALIDATE_URL` so the Next.js frontend's cache updates immediately.
