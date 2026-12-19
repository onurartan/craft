# CLI Reference

Every Craft command respects your project's pinned `.craft.yaml` toolchain, honors `NO_COLOR`, and exits with a non-zero status on failure.

---

## Command Overview

| Command | Alias | Purpose |
| :--- | :--- | :--- |
| `craft build` | — | Compile configured targets (accepts native `go build` flags) |
| `craft run` | — | Build and run the project binary (or `--script <file.go>`) |
| `craft task` | `craft t` | Run a custom task from `.craft.yaml` (local or global via `-g`) |
| `craft global` | — | Manage globally registered projects (`add`, `ls`, `rm`, `prune`) |
| `craft dev` | — | Watch files and hot-reload on changes |
| `craft irun` | — | Execute the previously compiled host binary immediately |
| `craft install` | `craft i` | Install local binaries (with `.craft.yaml` flags) or remote Go tools |
| `craft add` / `remove` / `sync` | — | Manage Go module dependencies with registry aliases |
| `craft go` | — | Passthrough to any native `go` command with pinned toolchain |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | Forward to standard Go subcommands with pinned toolchain |
| `craft toolchain` | — | Install, list, switch, remove, and clean isolated Go versions |
| `craft check` | — | Run `fmt`, `vet`, and `test` sequentially |
| `craft clean` | — | Remove build outputs, temporary dev binaries, and caches |
| `craft doctor` | — | Inspect Go toolchain, `go.mod`/`go.work`, and environment health |
| `craft init` / `create` | — | Adopt an existing Go project or scaffold a new one |
| `craft version` | `-v`, `--version` | Print Craft's version |

---

## Core Build & Execution Commands

### `craft build [entry] [flags...] [-- go-build-flags...]`
Compiles the project using `.craft.yaml`, optional profiles, and CLI overrides.

Accepts all native `go build` flags directly (`-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw`, `-C`).

Single-letter Go flags that overlap with Craft shorthands (`-v`, `-n`, `-p`, `-o`) can be passed after `--`:

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Craft Flags:**
- `-n, --name <string>`: Override binary name.
- `-v, --version <string>`: Override injected version string.
- `-e, --entry <string>`: Override main package path (default `.`).
- `-o, --out <string>`: Override output directory (default `bin`).
- `--ver-pkg <string>`: Variable path for `-ldflags -X` version injection (e.g. `main.AppVersion`).
- `--all`: Cross-compile concurrently for Linux, Windows, and macOS (AMD64/ARM64).
- `-p, --platform <strings>`: Target specific `os/arch` pairs (e.g. `linux/arm64,windows/amd64`).
- `--strip`: Strip debug symbols (`-s -w`, default `true`).
- `--exact-name`: Omit OS/Arch suffixes from output filenames.
- `-P, --profile <string>`: Apply a build profile from `.craft.yaml`.
- `--no-auto-install`: Disable automatic `go mod tidy` retry on missing modules.
- `--verbose`: Print raw Go compiler output instead of formatted diagnostics.

---

### `craft run [go-build-flags...] [-- app-args...]`
Compiles the project for the current host and executes it immediately. Status output (`Building`, `Finished`, `Running`) is written to `stderr`, leaving `stdout` untouched.

- **Artifact isolation:** Reuses `./bin/<name>` when effective Go build flags match `craft build`. When run-specific flags differ (such as `-race` or `-gcflags`), writes to `./.craft/bin/<name>` so production binaries in `./bin/` are never overwritten.
- **Forwarding arguments:** Use `--` to pass arguments verbatim to your binary (e.g. `craft run -- --port 8080`, `craft run -race -- migrate`).
- **Removed task syntax:** If the first argument (not after `--`) matches a task under `commands:`, Craft exits non-zero with a pointer to `craft task <name>` (`craft t <name>`).
- **Inline scripts:** Pass `--script <file.go> [args...]` to run a standalone Go file in an isolated cached module.

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]` (alias: `craft t`)
Executes custom tasks declared under `commands:` in `.craft.yaml`.

- `craft task` / `craft t`: Lists available tasks.
- `craft task <name> [args...]`: Runs the matching task (including nested groups like `craft t migrate db --force`) and forwards all subsequent arguments and flags verbatim to `{ARGS}`. Never falls back to building the project.
- `-g, --project <name>`: Runs a task from a globally registered project (works from any directory, even without a local `.craft.yaml`). Executes in the target project root and sets `CRAFT_CALLER_DIR` / `{CALLER_DIR}` to your current directory.
- `--path <path>`: Selects a specific registered directory when multiple global projects share a name (required in non-TTY / CI environments).

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
Manages globally registered Craft projects stored in `~/.craft/projects.yaml`.

- `craft global add [name] [--force]`: Registers the current directory (must contain `.craft.yaml`). Defaults to `.craft.yaml`'s `name:` field or the directory basename. Same path + same name is idempotent; same path + different name requires `--force`; duplicate names across different paths are allowed.
- `craft global ls [name]`: Lists all registered projects with `ok`/`missing` status, or lists tasks grouped by path for all projects matching `<name>`.
- `craft global rm [name] [--path <path>]`: Removes a registry entry without touching project files on disk. Opens an interactive picker in TTYs if multiple projects share `<name>`.
- `craft global prune`: Removes all entries whose directory or `.craft.yaml` no longer exists.

---

### `craft irun [args...]`
Skips compilation and runs the previously compiled host binary from `output_dir`. Forwards all arguments and flags to the binary.

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
Starts the hot-reload watcher. Monitors configured extensions and newly created subdirectories, executes `pre_build`/`post_build` hooks, compiles to a temporary binary, and restarts the process on saves.

```bash
craft dev
craft dev -race -- --port 8080
```

---

## Project & Dependency Management

### `craft create`
Interactive scaffolding wizard for new Fiber API, Gin API, or Cobra CLI projects.

### `craft init [name|fix]`
- `craft init [name]`: Inspects `go.mod` and project layout to generate `.craft.yaml` and `.version`.
- `craft init fix`: Appends a missing `commands:` section to an existing `.craft.yaml`.

### `craft add [flags...] <packages...>`
Wraps `go get` + `go mod tidy` with registry aliases (`gh:`, `gl:`, `bb:`, `x:`, `in:`) while forwarding native Go flags (`-u`, `-t`, `-v`).

### `craft remove <packages...>`
Removes dependencies (`go get pkg@none` + `go mod tidy`) with registry alias support.

### `craft sync`
Runs `go mod tidy`, `go mod download`, and `go mod verify`, then prints a summary of added, removed, and updated modules.

### `craft install [flags...] [packages...]` (alias: `craft i`)
- **Local installs** (`craft install`, `craft install .`, `craft install ./cmd/api`): Applies `.craft.yaml` build settings (`strip_debug`, `trimpath`, `version_pkg`, `tags`, `build_flags`, `cgo_enabled`) merged with CLI flags and supports `auto_install` retry. Outside a Craft project, behaves identically to `go install`.
- **Remote installs** (`craft install gh:air-verse/air`, `craft install golang.org/x/tools/gopls@v0.16.0`): Expands registry aliases, appends `@latest` only to versionless remote module paths, and never leaks local `.craft.yaml` flags into third-party tools.

---

## Diagnostics & Maintenance

### `craft doctor`
Prints a version and environment diagnostic matrix to `stderr`: system `go`, pinned Craft toolchain status/path, `go.mod` and `go.work` / `GOWORK` versions, effective `GOTOOLCHAIN`, `GOROOT`, `GOPATH`, and Linux inotify limits. Flags mismatches (such as `go.mod` requiring a newer Go version than `.craft.yaml` pins or `GOPATH == GOROOT`) and includes a `GODEBUG=toolchaintrace=1` tracing hint.

### `craft check`
Runs `craft fmt`, `craft vet`, and `craft test` sequentially and exits non-zero if any step fails.

### `craft clean [--go-cache] [--all]`
Removes `output_dir`, downloaded toolchain archive caches, and project `craft-dev-*` temporary binaries.
- `--go-cache`: Also runs `go clean -cache`.
- `--all`: Removes all `craft-dev-*` temporary binaries across all projects.

---

## Go Toolchain Wrappers & Version Manager

### Native Wrappers
All wrappers run through the project's pinned toolchain (`GOTOOLCHAIN=local`) and forward native Go flags:
- `craft go [args...]`: Passthrough to any native `go` command (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run`, etc.).
- `craft tidy [flags...]`: Runs `go mod tidy`.
- `craft fmt [packages/flags...]`: Runs `go fmt` (defaults to `./...`).
- `craft vet [packages/flags...]`: Runs `go vet` (defaults to `./...`).
- `craft test [packages/flags...]`: Runs `go test` (defaults to `./...`; streams live when `-v`, `-json`, or `-bench` is passed).
- `craft gen [packages/flags...]`: Runs `go generate` (defaults to `./...`).

### `craft toolchain`
Manages isolated Go compilers under `~/.craft/toolchains`:
- `craft toolchain`: Displays the active toolchain summary and quick commands.
- `craft toolchain install <version> [--remote] [--no-cache]`: Downloads, verifies SHA-256 against official `go.dev` metadata, verifies `go version`, and installs `<version>` atomically. Requires a full patch version (e.g. `1.25.0`).
- `craft toolchain use <version>`: Pins `toolchain` in `.craft.yaml` (downloading if needed).
- `craft toolchain list [--remote] [--select-mode]`: Lists local toolchains with disk sizes, or browses `go.dev` releases interactively.
- `craft toolchain remove <version>`: Removes an installed toolchain directory.
- `craft toolchain clean [version]`: Clears cached `.tar.gz`/`.zip` archives from `~/.craft/cache/archives`.
