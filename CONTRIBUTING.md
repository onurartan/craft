# Contributing to Craft

Thanks for your interest in contributing to Craft.

## Prerequisites

- Go 1.25+ (see `go.mod`)

## Development Workflow

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build .
```

## Pull Requests

- Keep changes focused, minimal, and consistent with existing Go style.
- Add or update unit tests for any behavior change, bug fix, or new flag.
- Update `README.md` and `.docs/` if CLI commands, flags, or `.craft.yaml` options change.
- Ensure `go vet ./...` and `go test -race ./...` pass before opening a pull request.
