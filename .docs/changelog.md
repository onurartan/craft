# Changelog

All notable changes to **Craft** are documented here. Craft follows [Semantic Versioning](https://semver.org/).

---

## v1.0.0 — Stable Release

Craft officially graduates from beta (`v1.0.0-beta` / `v1.0.1-beta`) to its first production-ready stable release. This release resolves core architectural ambiguities around task execution, adds full compatibility with native `go` flags and commands, and fixes performance, concurrency, and reliability bottlenecks across the toolchain, watcher, and minifier.

### Breaking Changes

* **Clear Separation Between `craft run` and `craft task` (`craft t`)**:
  * **`craft run [go-build-flags...] [-- app-args...]`** now exclusively compiles and runs your Go project (plus inline scripts via `craft run --script <file.go>`).
  * **`craft task <name> [args...]`** (short alias **`craft t`**) now exclusively executes user-defined tasks declared under `commands:` in `.craft.yaml`. Running `craft task` / `craft t` with no arguments lists all available tasks; unknown tasks exit with a non-zero status without triggering a build.
  * Calling `craft run <task>` when `<task>` matches an entry under `commands:` (and is not escaped after `--`) no longer executes the task — instead, it prints `error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` to stderr and exits non-zero. Use `craft run -- <arg>` to pass an argument with the same name directly to your Go binary.
  * Deprecated top-level custom task aliases (`craft <custom-task>`) have been removed to keep Craft's CLI namespace clean and collision-free.

### `craft run` Output & Artifact Safety

* **Minimal Cargo-Style Output**: Removed the banner, `INFO Orchestrating...`, and `# Spawning Process:` lines from `craft run`. Status lines (`Building`, `Finished`, `Running`) are written cleanly to `stderr` with project-relative paths (`./bin/<app>` or `./.craft/bin/<app>`) and full `NO_COLOR`/TTY awareness, keeping your application's `stdout` untouched.
* **Automatic Artifact Isolation**: `craft run` compares its effective Go build flags against `craft build`. When flags match identically, it reuses `./bin/<app-name>`; when run-specific flags differ (such as `-race` or `-gcflags`), it writes to `./.craft/bin/<app-name>` so production artifacts in `./bin/` are never overwritten by debug/race binaries.

### Global Project Tasks (`craft global` & `craft task -g`)

* **Global Project Registry (`~/.craft/projects.yaml`)**: Manage registered Craft projects from any directory via `craft global add [name] [--force]`, `craft global ls [name]`, `craft global rm [name] [--path <path>]`, and `craft global prune`. Uses a versioned list schema with atomic writes, symlink-aware path deduplication, and support for multiple projects sharing a name.
* **Run Tasks from Any Directory**: Run a registered project's tasks via `craft task -g <name> <task> [args...]` (or `craft t --project <name> [--path <path>] ...`) without needing a local `.craft.yaml`. Commands run with `cmd.Dir` set to the target project root, export `CRAFT_CALLER_DIR` / `{CALLER_DIR}`, and use the target project's pinned toolchain. Duplicate project names open an interactive picker in TTY terminals or exit with candidate paths and `--path` hints in non-TTY/CI environments.

### Toolchain Isolation & Security Hardening

* **Strict Subprocess Isolation**: Every `go` subprocess spawned by Craft now runs through a single environment builder that invokes the pinned `<toolchainDir>/bin/go` directly, enforces `GOTOOLCHAIN=local`, overrides `GOROOT`, prepends `<toolchainDir>/bin` to `PATH`, and warns if `GOPATH == GOROOT`.
* **Official SHA-256 Verification & Safe Extraction**: Downloads verify official `go.dev` release SHA-256 checksums before extraction. `tar.gz` and `zip` extraction strips the leading `go/` directory, preserves Unix executable (`+x`) permissions, and rejects traversal (`..`), absolute paths, Windows drive paths, hardlinks, and direct or chained symlink escapes.
* **Cross-Platform Locking & Atomic Installs**: Concurrent downloads for the same version are serialized via per-version file locks (`flock` on Unix, `LockFileEx` on Windows) with double-check locking, same-filesystem staging, isolated `go version` verification in an empty temp directory, a `.craft-toolchain-ok` completion marker, and atomic `os.Rename`.
* **Version Validation & `go.mod`/`go.work` Checks**: Enforces explicit patch versions (e.g. `go1.25.0`), checks `go.work` (unless `GOWORK=off`) and the nearest `go.mod` from `entry_point`, and fails clearly when either requires a newer Go version than `.craft.yaml` pins.
* **Enhanced `craft doctor` Matrix**: Displays `System Go`, `Craft Toolchain`, `go.mod`, `go.work`, effective `GOTOOLCHAIN`/`GOROOT`/`GOPATH`, mismatch warnings, and `GODEBUG=toolchaintrace=1` tracing hints.

### Full Native Go Compatibility

* **Native `go build` Flags Everywhere**: `craft build`, `craft dev`, and default `craft` builds now natively accept standard `go build` flags directly on the command line (including `-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw`, and `-C`).
* **Pass-Through with `--` & Entry Override**: Pass any additional Go flags—including single-letter flags that overlap with Craft shorthands such as `-v`, `-n`, `-p`, or `-o`—via `craft build -- <go flags...>`. You can also pass an entry point directly (`craft build ./cmd/api`).
* **Smart Flag Merging**: User `-ldflags` and `-tags` merge cleanly with Craft's defaults (e.g., `-s -w` and version injection), pattern-scoped `-ldflags` (such as `all=-N`) are preserved intact, `-C` is placed first as required by Go, and `-race`/`-msan`/`-asan` automatically enable `CGO_ENABLED=1`.
* **Persistent `build_flags` in `.craft.yaml`**: Declare default or per-profile `build_flags` (and per-profile `tags`) directly in `.craft.yaml`.
* **New `craft go [args...]` Passthrough**: Execute any native `go` subcommand (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run`, etc.) directly using the project's pinned Craft toolchain.
* **Flag Forwarding on Toolchain Wrappers**: `craft install`, `craft tidy`, `craft add`, `craft test`, `craft fmt`, `craft vet`, and `craft gen` now properly forward native Go flags without misinterpreting them as package names or unknown Cobra flags. `craft test` also streams output live when `-v`, `-json`, or `-bench` is passed.

### Bug Fixes (Resolved from Beta)

* **Nested Tasks in `craft task`**: Fixed a bug where nested task groups (e.g., `craft task migrate db --force`) failed with `No command defined for OS` instead of traversing the task tree.
* **Task Arguments & Flags**: Flags passed to custom tasks (e.g., `craft task migrate db --force`) are no longer rejected by Cobra's flag parser.
* **Non-Zero Exit Codes & Visible Errors**:
  * Fixed silent failures where Cobra/command errors exited with status `1` without printing an error message.
  * `craft build` now returns a non-zero exit code when any target fails to compile and skips `post_build` hooks on failure.
  * Child process exit codes are mirrored accurately.
* **Working `auto_install`**: Wired up `auto_install` so builds and `craft dev` automatically run `go mod tidy` and retry once when compilation fails due to missing modules or `go.sum` entries.
* **Toolchain Manager Fixes**:
  * Fixed a concurrency race condition where multi-platform builds simultaneously triggered `InstallToolchain`.
  * Fixed `InstallToolchain` deleting cached archives even when `--no-cache` was not set, and fixed extraction running against a stopped spinner.
  * Made archive extraction crash-safe via a staging directory, added missing parent directory creation, `O_TRUNC`, and safe symlink handling to `untar`.
  * Added HTTP timeouts for `go.dev` API and archive downloads so stalled connections cannot hang indefinitely.
  * Fixed case-insensitive `PATH`/`GOROOT` environment replacement on Windows.
* **Hot-Reload (`craft dev`) Fixes**:
  * Wired `pre_build` and `post_build` lifecycle hooks into every reload cycle as documented.
  * Newly created subdirectories are now watched dynamically without restarting `craft dev`.
  * Fixed debounce timer goroutine leaks, event filename race conditions, and `0ms` delay panics.
* **Minifier & Error Parser Fixes**:
  * Replaced full-file `os.ReadFile` copies in `minifier.go` with streaming `io.Copy` to avoid RAM spikes on large assets, and fixed infinite recursion when `minify.dirs` contained trailing slashes (e.g. `public/`).
  * Fixed `error_parser.go` regex to support file paths with spaces and Windows drive letters, removed hardcoded module path stripping, and compiled the regex once at startup.
* **Inline Script & Scaffolding Fixes**:
  * Fixed potential nil-pointer panics in `ExecuteInlineScript` when toolchain validation failed.
  * Fixed `craft create` ignoring `Ctrl+C` cancellations and resolving `entry_point` from the wrong working directory.
  * Fixed `craft doctor` lexicographical Go version comparison (`go1.9` vs `go1.21`).
  * Fixed `craft irun` falsely rejecting valid small binaries under 500 KB.

### Performance Improvements

* **Eliminated Artificial Delays**: Removed hardcoded `300ms–500ms` `time.Sleep` pauses across `RunGoCommand`, `craft clean`, `craft gen`, and `craft create`.
* **Lazy `{GIT_COMMIT}` Evaluation**: `task_runner` now invokes `git rev-parse` only when a task actually references `{GIT_COMMIT}`.
* **Cached System Go Version Check**: Eliminated redundant `go version` subprocess spawns on every toolchain check.
* **Faster Directory Traversal**: Switched watcher and minifier scans from `filepath.Walk` to `filepath.WalkDir` with pre-indexed lookup maps.

---

## v1.0.0-beta / v1.0.1-beta

Initial public beta releases introducing the Craft build engine, `.craft.yaml` declarative configuration, isolated Go toolchain management, hot-reload watcher, asset minifier, inline Go scripting, interactive project scaffolding, and initial task runner support.
