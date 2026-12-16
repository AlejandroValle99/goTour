# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

A learning project: a simple CRUD REST API in Go (module `goTour`, Go 1.26), using only the standard library `net/http` for HTTP and Redis (`github.com/redis/go-redis/v9`) for storage. Only Create and Read exist so far; Update and Delete are not implemented.

The user makes code changes themselves, to learn. When you find a bug or a better approach, explain it and suggest the change; don't edit Go code unless asked to.

## Commands

Redis must be running on `localhost:6379` before the server starts; `run()` in `main.go` pings it and exits on failure. Running `redis-server` from the repo root is what produces the `dump.rdb` snapshot there.

```sh
redis-server                 # start Redis (separate terminal)
go run .                     # serve on :8000
go build                     # builds the ./goTour binary in the repo root
go vet ./...
gofmt -l .                   # list unformatted files
go test ./...                # no tests exist yet
go test ./api/service -run TestName -v   # run a single test
```

Manual requests:

```sh
curl localhost:8000/api/health
curl -X POST localhost:8000/api/createUser -d '{"Name":"Ana","Email":"ana@example.com","Age":30}'
curl 'localhost:8000/api/getUser?email=ana@example.com'   # currently 404 for users created above (see Known gaps)
redis-cli keys '*'           # inspect what was stored
```

`types.User` has no JSON tags, so JSON keys are the Go field names (`Name`, `Email`, `Age`, `UserId`). `UserId` is always generated server-side in `CreateUser`; any client value is overwritten.

## Architecture

Three layers, wired together in `main.run`: `service.NewRedisClient` → `service.NewUserService(rdb)` → `api.New(userService)`, which registers the routes and blocks in `http.ListenAndServe(":8000", nil)`.

- **`api/`**: the HTTP layer. `Handlers` is an interface with one method per endpoint, implemented by `apiHandler`, which holds the services it calls. A compile-time assertion (`var _ Handlers = (*apiHandler)(nil)`) keeps them in sync. Routes are registered in `api.New` on `http.DefaultServeMux` using Go 1.22+ method patterns (`"GET /api/getUser"`).
- **`api/service/`**: the business-logic layer. `UserService` interface plus a Redis-backed `userService`, which stores users as JSON strings. It knows nothing about HTTP.
- **`api/types/`**: shared data types (`User`).

Error convention: the service returns sentinel errors defined in `api/service/errs.go`. Handlers map them to status codes with `errors.Is`, and any other error is logged and returned as a generic 500.

Adding an endpoint touches five places: a method on the `Handlers` interface, its implementation on `apiHandler`, a method on the `UserService` interface, its implementation on `userService`, and the route in `api.New`.

For tests, build handlers with `NewHandlers(fakeUserService)` and drive them with `net/http/httptest`. Don't call `api.New` in tests: it blocks, and it registers on the global `DefaultServeMux`, so a second call panics on duplicate patterns.

## Known gaps in the current code

- `CreateUser` stores the user under the key `<uuid>`, but `GetUser` looks the user up by the key `<email>`. As a result, a user created through `POST /api/createUser` cannot be fetched through `getUser` and returns 404.
- `NewRedisClient` ignores its `addr` parameter; the address is hardcoded to `localhost:6379`, and `addr` is used only in the error message.
- The comment on `userService` calls it "in-memory"; that is stale, since it is backed by Redis.
- `CreateUser` does no validation (for example, it doesn't require an email) and returns 201 with an empty body.
- A wrong method on a real route (e.g. `POST /api/getUser`) returns 503 "not allowed", not 405: it falls through to the `/` catch-all handler, which answers every non-GET with 503.
- `go.mod` marks direct dependencies (`uuid`, `go-redis`) as `// indirect`; `go mod tidy` fixes this.
