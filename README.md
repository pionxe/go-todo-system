# go-todo-system

A RESTful todo backend service written in Go. Supports user authentication, todo CRUD, and MySQL persistence — built incrementally from a minimal skeleton to a production-style service.

## Status

**Phase 0 — Project Skeleton**

- Go module initialized
- Minimal HTTP server with `/healthz` endpoint
- Directory layout in place (`cmd/`, `internal/`, `pkg/`, `configs/`)
- No external dependencies (stdlib only)
- Coming next: Gin router, structured config loading, user module

## Project Layout

```
.
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── doc.go
├── pkg/
│   └── doc.go
├── configs/
│   ├── config.example.yaml
│   └── config.yaml              (git-ignored)
├── go.mod
└── .gitignore
```

### Key conventions

| Directory   | Purpose                                | Visibility                            |
| ----------- | -------------------------------------- | ------------------------------------- |
| `cmd/`      | One subdirectory per executable binary | N/A                                   |
| `internal/` | Business logic, data access            | Project-private (compiler-enforced)   |
| `pkg/`      | Shared libraries, helpers, middleware  | Public (importable by other projects) |
| `configs/`  | YAML configuration files               | `config.yaml` is git-ignored          |

- `cmd/server/main.go` — HTTP server entry point and `/healthz` handler.
- `internal/` — will hold domain logic (`user`, `todo`), database adapters, and service layer code.
- `pkg/` — will hold reusable utilities like response formatters and custom middleware.
- `configs/config.example.yaml` — safe to commit; copy to `config.yaml` for local development.
- `go.mod` — defines the Go module path and language version.
- `go.sum` is not present yet because the project currently has no external dependencies.

## Getting Started

### Prerequisites

- Go 1.21 or later (`go version` to verify)

### Run the server

```sh
go run ./cmd/server
```

### Verify it is alive

```sh
curl http://localhost:8080/healthz
# Expected output: OK
```

## Testing

```sh
go test ./...
```

Currently no test files — test coverage will be added alongside business logic in later phases.
