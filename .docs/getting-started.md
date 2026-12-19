# Getting Started

Craft is a declarative build tool and task runner for Go projects. It wraps the standard Go toolchain around a single `.craft.yaml` file so your team can pin Go versions, cross-compile, hot-reload, and run project tasks consistently across Linux, macOS, and Windows.

---

## Prerequisites

- Go installed locally (to install Craft itself)
- `GOBIN` on your `PATH` (default: `~/go/bin` on Linux/macOS or `%USERPROFILE%\go\bin` on Windows)

---

## Installation

Install the latest release with `go install`:

```bash
go install github.com/onurartan/craft@latest
```

Verify the installation and inspect your environment:

```bash
craft --version
craft doctor
```

---

## Option 1: Start a New Project

Use the interactive scaffolding command to create a new Go repository:

```bash
craft create
```

Craft prompts for a template (Fiber REST API, Gin REST API, or Cobra CLI), module name, and output directory, then initializes `go.mod`, fetches dependencies, and writes a starter `.craft.yaml`.

---

## Option 2: Adopt Craft in an Existing Project

From the root of an existing Go project, run:

```bash
craft init
```

Craft reads `go.mod`, detects the `main` package entry point (`.` or `./cmd/<name>`), detects your local Go version, and generates `.craft.yaml` and `.version`.

---

## Core Daily Workflow

### 1. Build and Run

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run` writes its concise status lines (`Building`, `Finished`, `Running`) to `stderr`, keeping your application's `stdout` clean for pipes and redirection.

### 2. Hot-Reload Development

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev` watches configured file extensions (including newly created subdirectories), runs `pre_build` / `post_build` hooks, compiles to a temporary binary, and restarts your process on file changes.

### 3. Run Custom Tasks (Local and Global)

Define reusable commands under `commands:` in `.craft.yaml` and execute them with `craft task` (or its alias `craft t`):

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. Validate, Sync, and Clean

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## Next Steps

- [Configuration Guide](#configuration) — Full `.craft.yaml` schema, build profiles, and version injection.
- [CLI Reference](#cli-reference) — Every command, flag, and exit behavior.
- [Toolchain Isolation](#core-features/toolchain) — Per-project Go version pinning, SHA-256 verification, and `go.mod`/`go.work` checks.
- [Task Runner](#core-features/task-runner) — Macros, `$` composition, lifecycle hooks, and global tasks.
- [Changelog](#changelog) — What changed in `v1.0.0`.
