# Task Manager — Postgres Edition

Phase 2 project: a rebuild of the earlier MongoDB-based Task Manager, this
time on PostgreSQL, with a real test suite and hand-rolled migrations.
Same Clean Architecture shape as before — the point of this rebuild is to
prove the architecture holds up when you swap the persistence layer.

## Stack

- Go 1.22, standard library `net/http` (no router dependency — Go 1.22's
  mux supports method + wildcard patterns natively)
- PostgreSQL via `database/sql` + `lib/pq`
- JWT auth (`golang-jwt/jwt/v5`) + bcrypt password hashing
- Hand-rolled embedded migration runner (see `pkg/database/postgres.go`)
- Table-driven unit tests with a hand-written fake repository (no mocking
  framework — see `internal/repository/mocks`)

## Project layout

```
cmd/api/               entry point — wires everything together
internal/domain/       entities + repository interfaces (no framework imports)
internal/usecase/      business logic, depends only on domain interfaces
internal/repository/
  postgres/             real Postgres implementation of the interfaces
  mocks/                hand-written fake for tests
internal/delivery/http/ HTTP handlers, router, JWT middleware
internal/infrastructure/
  auth/                 JWT + bcrypt helpers
  config/                env var loading
pkg/database/           connection + migration runner
migrations/             .sql files, embedded into the binary at build time
```

## Running locally

1. Have Postgres running locally and create a database:
   ```
   createdb taskmanager
   ```
2. Copy `.env.example` to `.env` and adjust if needed:
   ```
   cp .env.example .env
   ```
3. Run it:
   ```
   make run
   ```
   Migrations run automatically on startup.

## Testing

```
make test
```

All usecase logic is tested against the in-memory fake repository — no
database needed to run the test suite. This is the point of depending on
an interface (`domain.TaskRepository`) instead of a concrete `*sql.DB`
type in the usecase layer.

## API

| Method | Path         | Auth | Description         |
|--------|--------------|------|----------------------|
| POST   | /register    | no   | create a user        |
| POST   | /login       | no   | returns a JWT        |
| POST   | /tasks       | yes  | create a task         |
| GET    | /tasks       | yes  | list your tasks       |
| GET    | /tasks/{id}  | yes  | get one task (owner only) |
| PUT    | /tasks/{id}  | yes  | update a task (owner only) |
| DELETE | /tasks/{id}  | yes  | delete a task (owner only) |
| GET    | /health      | no   | liveness check         |

Authenticated requests need `Authorization: Bearer <token>`.

## What's new vs. the MongoDB version

- Relational schema with a foreign key (`tasks.user_id → users.id`,
  `ON DELETE CASCADE`) instead of a document store
- Explicit migrations tracked in a `schema_migrations` table
- A real test suite exercising the usecase layer against a fake repo,
  including forced-error scenarios you can't easily trigger against a
  real database
- Ownership enforcement (`ErrForbidden`) lives in the usecase layer, not
  the handler, so it's covered by the same tests as everything else

## Next steps (Phase 2 continued)

- Add Redis caching for task reads
- Swap `println` logging in the router for structured logging (`slog`)
- Add a `Dockerfile` + `docker-compose.yml` (app + Postgres)
- Add a GitHub Actions workflow running `make test` and `make vet` on push
