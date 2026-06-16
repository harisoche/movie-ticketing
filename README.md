# Educational Ticketing API

A small but realistic ticketing backend built in Go for mobile-app students to
consume from Flutter / React Native / Kotlin / Swift. It exposes JWT-authenticated
REST endpoints for browsing events, ordering tickets, simulating payment and
viewing generated tickets with QR-code values.

The codebase follows clean architecture: handlers depend on use cases, use cases
depend on domain interfaces, infrastructure (GORM, JWT, bcrypt) lives at the
edges.

---

## 1. Stack

| Area              | Choice                           |
|-------------------|----------------------------------|
| Language          | Go 1.24+                         |
| HTTP framework    | Echo v4                          |
| ORM               | GORM                             |
| Database          | PostgreSQL 17 (Docker)           |
| Migrations        | Custom Go runner (`cmd/migrate`) |
| Auth              | JWT bearer (HS256)               |
| Password hashing  | bcrypt                           |
| Validation        | go-playground/validator          |
| Docs              | OpenAPI 3.0 (`docs/openapi.yaml`)|

The migration runner reads plain `*.up.sql` / `*.down.sql` files in
`database/migrations/` and tracks state in a `schema_migrations` table. No goose
binary required.

---

## 2. Quick start

Prerequisites: Go 1.24+, Docker, `make` (optional).

```bash
# 1. Clone and enter the project
cd ticket-movie

# 2. Copy env
cp .env.example .env

# 3. Start PostgreSQL on host port 5433 (Docker)
docker compose up -d postgres

# 4. Install Go dependencies
go mod tidy

# 5. Apply migrations + seed master data
go run ./cmd/migrate up

# 6. Run the API
go run ./cmd/api
```

Health check:

```bash
curl http://localhost:8080/health
# {"data":{"status":"ok"},"message":"success"}
```

> Port 5433 is used because most macs already have a local Postgres on 5432.
> Change `DB_PORT` and the `docker-compose.yml` mapping if you want 5432.

---

## 3. Environment variables

Copy `.env.example` to `.env` and adjust as needed.

| Variable                       | Default                                                                          | Purpose                       |
|--------------------------------|----------------------------------------------------------------------------------|-------------------------------|
| `APP_NAME`                     | `ticketing-api`                                                                  | Logged at startup             |
| `APP_ENV`                      | `local`                                                                          | `production` reduces logging  |
| `APP_PORT`                     | `8080`                                                                           | HTTP listen port              |
| `DB_HOST/PORT/USER/PASSWORD/NAME/SSL_MODE` | docker defaults                                                      | Used to compose `DATABASE_URL` if not set |
| `DATABASE_URL`                 | `postgres://ticketing_user:ticketing_password@localhost:5433/ticketing_db?...`   | Direct DSN                    |
| `JWT_SECRET`                   | dev placeholder                                                                  | **Must be replaced in prod**  |
| `JWT_ISSUER`                   | `ticketing-api`                                                                  | JWT `iss` claim               |
| `JWT_ACCESS_TOKEN_TTL_MINUTES` | `1440`                                                                           | Token lifetime (24h default)  |
| `ORDER_EXPIRATION_MINUTES`     | `30`                                                                             | Pending order TTL             |

---

## 4. Migration runner

```bash
go run ./cmd/migrate status            # show applied vs pending
go run ./cmd/migrate up                # apply all pending
go run ./cmd/migrate down              # rollback last migration
go run ./cmd/migrate down 2            # rollback last 2 migrations
```

Migrations live in `database/migrations/`:

```
000001_create_auth_tables.{up,down}.sql
000002_create_event_catalog_tables.{up,down}.sql
000003_create_order_payment_ticket_tables.{up,down}.sql
000004_seed_master_data.{up,down}.sql
```

---

## 5. API surface

Base path: `/api/v1`. Bearer auth required where marked.

| Method | Path                              | Auth | Purpose                              |
|-------:|-----------------------------------|:----:|--------------------------------------|
| GET    | `/health`                         |      | Liveness                             |
| POST   | `/api/v1/auth/register`           |      | Register user                        |
| POST   | `/api/v1/auth/login`              |      | Login                                |
| POST   | `/api/v1/auth/logout`             |  ✓   | Revoke current session               |
| GET    | `/api/v1/me`                      |  ✓   | Current profile                      |
| PATCH  | `/api/v1/me`                      |  ✓   | Update profile (name)                |
| GET    | `/api/v1/categories`              |      | List categories                      |
| GET    | `/api/v1/events`                  |      | List events (search/filter/sort/pg)  |
| GET    | `/api/v1/events/:id`              |      | Event detail with ticket types       |
| POST   | `/api/v1/orders`                  |  ✓   | Create pending order                 |
| GET    | `/api/v1/orders`                  |  ✓   | List user's orders                   |
| GET    | `/api/v1/orders/:id`              |  ✓   | Order detail                         |
| POST   | `/api/v1/orders/:id/cancel`       |  ✓   | Cancel pending order (restores stock)|
| POST   | `/api/v1/orders/:id/pay`          |  ✓   | Simulate payment + generate tickets  |
| GET    | `/api/v1/tickets`                 |  ✓   | List user's tickets                  |
| GET    | `/api/v1/tickets/:id`             |  ✓   | Ticket detail (with QR value)        |

Full request/response schemas live in `docs/openapi.yaml`. The running API also
serves a built-in Swagger UI:

- Swagger UI:  http://localhost:8080/docs
- Raw spec:    http://localhost:8080/docs/openapi.yaml

You can also load the YAML into Swagger Editor, Stoplight, or Redoc if you
prefer an offline tool.

---

## 6. Response envelope

Success:

```json
{ "data": { ... }, "message": "success" }
```

List with pagination:

```json
{
  "data": [ ... ],
  "meta": { "page": 1, "per_page": 10, "total": 25, "total_pages": 3 },
  "message": "success"
}
```

Validation error (422):

```json
{
  "message": "validation failed",
  "errors": { "email": ["email must be a valid email"] }
}
```

Generic error:

```json
{ "message": "resource not found" }
```

| Status | Used for                                         |
|-------:|--------------------------------------------------|
| `200`  | Success on read/update/action                    |
| `201`  | Resource created                                 |
| `400`  | Bad request / invalid state transition           |
| `401`  | Missing or invalid bearer token                  |
| `403`  | Authenticated but not allowed                    |
| `404`  | Resource not found / not visible to caller       |
| `409`  | Conflict, duplicate, stock race                  |
| `422`  | Validation failure                               |
| `500`  | Unexpected server error                          |

---

## 7. Sample flow (curl)

```bash
# Register + capture token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Haris Oche","email":"haris@example.com","password":"password123"}' \
  | python3 -c "import json,sys; print(json.load(sys.stdin)['data']['access_token'])")

# Browse events
curl http://localhost:8080/api/v1/events

# Create order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"ticket_type_id":1,"quantity":2}'

# Pay
curl -X POST http://localhost:8080/api/v1/orders/1/pay \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"payment_method":"bank_transfer"}'

# View tickets (each with a QR value the mobile app renders)
curl http://localhost:8080/api/v1/tickets \
  -H "Authorization: Bearer $TOKEN"
```

End-to-end smoke script (covers all phases):

```bash
./scripts/smoke_e2e.sh
```

---

## 8. Project layout

```
.
├── cmd/
│   ├── api/          # HTTP entrypoint
│   └── migrate/      # SQL migration runner
├── config/           # env loader
├── database/
│   ├── migrations/   # *.up.sql / *.down.sql pairs
│   └── postgres.go   # GORM connection
├── docs/openapi.yaml # API reference
├── internal/
│   ├── delivery/http/        # Echo handlers, request/response, middleware, router
│   ├── domain/               # entities, repository interfaces, errors
│   ├── infrastructure/       # codegen, jwt, password, migrator
│   ├── repository/postgres/  # GORM-backed repositories
│   └── usecase/              # business logic
├── scripts/                  # smoke scripts and migrate helpers
└── docker-compose.yml
```

The dependency rule:

```
delivery / repository / infrastructure
                ↓
             usecase
                ↓
       domain (entity + interface)
```

`internal/domain/*` never imports Echo, GORM, JWT, bcrypt or pgx.

---

## 9. Tests

Run all unit tests:

```bash
go test ./...
```

Run the end-to-end smoke (requires API running + DB migrated):

```bash
./scripts/smoke_e2e.sh
```

The Phase 04 specific script is also kept for focused runs:

```bash
./scripts/smoke_phase04.sh
```

---

## 10. Codes & QR

| Resource | Format                                          |
|----------|-------------------------------------------------|
| Order    | `ORD-YYYYMMDD-000123`                           |
| Payment  | `PAY-YYYYMMDD-000123`                           |
| Ticket   | `TIX-YYYYMMDD-000123`                           |
| QR value | `<TICKET_CODE>-<8 random hex chars>`            |

The backend only stores and returns the QR string. The mobile app is
expected to render it as a QR image (e.g. via `qr_flutter`, `react-native-qrcode-svg`).

---

## 11. Notes for instructors

- Phase 1 covers register/login/logout/me.
- Phase 2 covers public catalogue (categories + events with search/filter/sort).
- Phase 3 covers order create/list/detail/cancel with row-level locking.
- Phase 4 covers simulated payment + ticket generation.
- Phase 5 covers documentation and verification.

Students should be able to consume the API from the mobile side without touching
the Go code. Keep the response envelope stable.
