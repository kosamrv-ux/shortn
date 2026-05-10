# shortn

A small, dependency-light URL-shortening microservice written in Go. It exposes
a JSON API to create and manage short links and serves the redirects themselves.

```
POST /api/links            →  create a short link
GET  /api/links            →  list recent links
GET  /api/links/{code}     →  link stats (visit count, target, created_at)
DELETE /api/links/{code}   →  delete a link
GET  /{code}               →  302 redirect to the target URL (records a visit)
GET  /health               →  liveness probe
```

## Design

The code follows a small **layered architecture**, each layer depending only on
the one beneath it through interfaces:

```
cmd/server         entrypoint: config → storage → service → router
internal/httpapi   HTTP handlers + chi router (transport)
internal/shorten   domain: Link, Service, Store interface, code generation
internal/storage   GORM implementation of shorten.Store
internal/config    environment configuration
```

`shorten.Service` depends on the `Store` interface and a pluggable code
generator, so the business rules are tested against a fast in-memory store
([`memory.go`](internal/shorten/memory.go)) while production uses GORM. Tests are
table-driven throughout.

Short codes are random 7-character base62 strings. On the rare event of a
collision the service retries with a fresh code, bounded by a maximum number of
attempts.

## Running

### Locally (SQLite, zero setup)

```bash
go run ./cmd/server          # listens on :8080, creates shortn.db
```

```bash
# create a link
curl -s -XPOST localhost:8080/api/links -d '{"url":"https://go.dev/doc/effective_go"}'
# {"code":"Xa1b2C3","url":"https://go.dev/...","short_url":"http://localhost:8080/Xa1b2C3",...}

# follow it
curl -i localhost:8080/Xa1b2C3      # 302 Location: https://go.dev/...
```

### With Docker / Postgres

```bash
docker compose up --build           # app on :8080, Postgres on :5432
```

The storage backend is chosen by `DATABASE_URL`: a value starting with
`postgres` uses Postgres (via pgx), anything else is a SQLite file path. Both
drivers are pure Go, so the Docker image is a static `distroless` binary.

## Configuration

| Variable       | Default                  | Description                          |
| -------------- | ------------------------ | ------------------------------------ |
| `ADDR`         | `:8080`                  | host:port to bind                    |
| `BASE_URL`     | `http://localhost:8080`  | used to render absolute short links  |
| `DATABASE_URL` | `shortn.db`              | SQLite path or `postgres://…` DSN    |

## Development

```bash
make test      # go test ./...
make lint      # go vet + gofmt check
make build     # binary into bin/shortn
make cover     # coverage.html
```

CI (GitHub Actions) checks formatting, runs `go vet`, builds, and runs the test
suite with the race detector on every push and pull request.

## License

MIT — see [LICENSE](LICENSE).
