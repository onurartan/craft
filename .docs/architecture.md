# Architecture Overview

Craft is a single-binary Go CLI that wraps the native `go` toolchain rather than replacing it. All project behavior flows from `.craft.yaml`, merged with optional profiles and CLI flags, into isolated Go subprocesses.

---

## High-Level Execution Flow

```mermaid
graph TD
    A[CLI Invocation] --> B[Cobra Router & Native Go Flag Extractor]
    B --> C[Load .craft.yaml + Profile + CLI Overrides]
    C --> D[Toolchain Resolver]
    D --> D1["Validate go.work / go.mod"]
    D --> D2["Build Isolated Env (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{Command Engine}

    E -->|craft build| F[Concurrent Multi-Target Builder]
    E -->|craft run| G[Run Engine + Artifact Isolation]
    E -->|craft dev| H[fsnotify Watcher + Debouncer]
    E -->|craft task / global| I[Task Runner + Global Registry]
    E -->|craft go / test / install| J[Go Toolchain Wrappers]
```

---

## Configuration Precedence

When a build command runs, settings are merged in a strict order so CI pipelines can override local defaults without modifying `.craft.yaml`:

1. **CLI flags** (highest priority, e.g. `--out dist`, `-buildvcs=false`, `-- -v`)
2. **Build profile** (`craft build -P release`)
3. **Project `.craft.yaml`**
4. **Built-in defaults** (lowest priority)

---

## Core Subsystems

### 1. Toolchain Resolver & Isolation (`toolchain.go`)
Every `go` subprocess spawned by Craft goes through a single resolver (`ResolveToolchain`):
- Normalizes pinned versions (requiring explicit patch versions like `go1.25.0`).
- Checks `go.work` (unless `GOWORK=off`) and the nearest `go.mod` starting from `entry_point`; fails fast if either requires a newer Go version than `.craft.yaml` pins.
- Downloads missing toolchains under per-version cross-platform file locks (`flock` on Unix, `LockFileEx` on Windows), verifies official `go.dev` SHA-256 checksums, extracts safely on the same filesystem, verifies `go version` in an empty temporary directory with `GOTOOLCHAIN=local`, writes a completion marker, and moves into `~/.craft/toolchains/<version>` atomically.
- Invokes `<toolchainDir>/bin/go` directly with `GOTOOLCHAIN=local`, `GOROOT`, and `<toolchainDir>/bin` prepended to `PATH`.

### 2. Builder Engine (`builder.go`)
- Resolves `platforms` or `build_all` targets and compiles them concurrently in deterministic order.
- Merges Craft defaults (`-trimpath`, `-s -w`, `-X` version injection, `tags`) with `build_flags` and CLI native `go build` flags (preserving pattern-scoped `-ldflags` like `all=-N`, placing `-C` first, and enabling `CGO_ENABLED=1` for `-race`/`-msan`/`-asan`).
- For `craft run`, compares the effective Go build flags against `craft build`: identical flags reuse `./bin/<app>`, while differing flags (such as `-race`) isolate the binary under `./.craft/bin/<app>` so production binaries are never overwritten.
- When `auto_install: true` and compilation fails due to missing modules or `go.sum` entries, runs `go mod tidy` once and retries.

### 3. Task Runner & Global Registry (`task_runner.go`, `global.go`)
- Executes tasks declared under `commands:` via `craft task` (alias `craft t`), supporting strings, sequential arrays, nested task groups, OS maps, `$` task references (depth-limited to 4), macros (`{OS}`, `{ARCH}`, `{WORKSPACE_ROOT}`, `{CALLER_DIR}`, `{APP_BIN_PATH}`, `{ARGS}`), and `commands.envs`.
- `craft global` maintains `~/.craft/projects.yaml` (a versioned list schema written atomically via temp file + `os.Rename`) so `craft task -g <project>` can execute tasks from any directory. The target project's own `.craft.yaml` remains the single source of truth; tasks run with `cmd.Dir` set to the target project root and `CRAFT_CALLER_DIR` set to the caller's working directory.

### 4. Hot-Reload Watcher (`watcher.go`)
- Uses `fsnotify` with recursive directory discovery (`filepath.WalkDir`) and dynamic watching of newly created subdirectories.
- Debounces rapid IDE save bursts (`delay_ms`, default 500 ms), triggers `pre_build` / `post_build` hooks, compiles to an OS temp file, and cleans up the running child process and temp binary on rebuild or `SIGINT`/`SIGTERM`.

### 5. Asset Minifier & Inline Scripts (`minifier.go`, `tools.go`)
- **Minifier**: Compresses configured web assets into `<dir>_min` using `tdewolff/minify/v2` and streams non-minifiable files via `io.Copy` to keep RAM usage flat.
- **Inline scripts**: `craft run --script <file.go>` caches an isolated module per normalized path and SHA-256 content hash under `~/.craft/script-cache/`, running `go mod tidy` only when content changes and passively expiring caches older than 24 hours.

---

## Output Stream Contract

Craft separates diagnostic output from program output so commands compose safely in pipes and scripts:
- **Craft status, warnings, errors, and `craft run` / `craft global` / `craft doctor` messages** write to `stderr` (respecting TTY detection and `NO_COLOR`).
- **Application and task output** flows directly to `stdout` / `stderr` untouched.
