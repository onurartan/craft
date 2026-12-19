# Configuration Guide (`.craft.yaml`)

`.craft.yaml` is the single configuration file for a Craft project. Every field has a sensible default, so you only need to declare what differs from your project's needs.

---

## Complete Schema Example

```yaml
# Metadata & Layout
name: "my-api"
toolchain: "go1.25.0"
version: "file:.version"
version_pkg: "main.Version"
entry_point: "./cmd/api"
output_dir: "bin"

# Target Platforms
build_all: false
exact_name: true
platforms:
  - "current"

# Build Flags & Optimization
auto_install: true
strip_debug: true
trimpath: true
cgo_enabled: false
race: false
tags: ["prod"]
build_flags:
  - "-buildvcs=false"

# Build Profiles (craft build -P <name>)
profiles:
  release:
    output_dir: "dist/release"
    build_all: true
    exact_name: false
    tags: ["release"]
    build_flags:
      - "-buildvcs=false"

# Hot-Reload Watcher (craft dev)
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "testdata"]
    exclude_files: [".craft.yaml", ".version"]

# Asset Minification
minify:
  enabled: false
  extensions: [".html", ".css", ".js", ".json", ".svg"]
  dirs: ["public"]

# Lifecycle Hooks
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Build complete for {APP_NAME}'"
  pre_run:
    - "echo 'Starting {APP_NAME}...'"

# Task Runner (craft task <name> / craft t <name>)
commands:
  envs:
    DB_HOST: "localhost:5432"
  lint: "golangci-lint run ./..."
  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --host {DB_HOST} {ARGS}"
  ci:
    - "$lint"
    - "craft check"
```

---

## Field Reference

### 1. Metadata, Toolchain & Paths

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | Output binary base name. Required for builds. |
| `toolchain` | `string` | `""` | Pinned Go version with explicit patch (e.g. `go1.25.0` or `1.25.0`). Empty uses system Go. |
| `entry_point` | `string` | `"."` | Main package path (`"."` or `"./cmd/api"`). Relative dirs without `./` are normalized automatically. |
| `output_dir` | `string` | `"bin"` | Destination directory for compiled artifacts. |
| `auto_install` | `bool` | `true` | Runs `go mod tidy` once and retries when a build fails due to missing modules or `go.sum` entries. |

---

### 2. Versioning & LDFLAGS Injection

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | Static string, `file:<path>`, `file:<path>\|<key.path>`, or `in_go:<pkg>.<Var>`. |
| `version_pkg` | `string` | `""` | Go symbol path for `-ldflags -X` injection (e.g. `main.Version`). Also injects `<version_pkg>_Date`. |

**Supported `version` extractors:**
- **Static string:** `"1.0.0"`
- **Raw text file:** `"file:.version"` (reads and trims the file contents)
- **JSON / YAML key:** `"file:package.json|version"` or `"file:meta.yaml|app.release.version"`
- **Go AST inspection:** `"in_go:./pkg/version.AppVersion"` (reads a `const` or `var` string literal without compiling)

---

### 3. Target Platforms

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | Compiles concurrently for `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64`, and `darwin/arm64`. |
| `platforms` | `[]string` | `["current"]` | Explicit list of `os/arch` targets (`"current"` resolves to host `GOOS/GOARCH`). Ignored when `build_all: true`. |
| `exact_name` | `bool` | `false` | Omits `-<os>-<arch>` suffixes even during multi-target builds (`.exe` is still appended on Windows). |

---

### 4. Compiler Flags & Optimization

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | Appends `-s -w` to `-ldflags` to strip symbol tables and DWARF debug info. |
| `trimpath` | `bool` | `true` | Passes `-trimpath` to remove host filesystem paths from binaries. |
| `cgo_enabled` | `bool` | `false` | Sets `CGO_ENABLED=1` when `true`, `0` when `false`. Automatically forced to `1` when `-race`, `-msan`, or `-asan` is active. |
| `race` | `bool` | `false` | Passes `-race` (automatically enables CGO). |
| `tags` | `[]string` | `[]` | Go build tags merged into `-tags`. |
| `build_flags` | `[]string` | `[]` | Extra native `go build` flags (e.g. `["-buildvcs=false", "-gcflags=-N -l"]`). Merged cleanly with Craft defaults. |

---

### 5. Build Profiles (`profiles`)

Profiles override base fields when selected via `craft build -P <name>` or `craft run -P <name>`.

| Profile Field | Type | Behavior |
| :--- | :--- | :--- |
| `name` | `string` | Overrides binary name if non-empty. |
| `output_dir` | `string` | Overrides output directory if non-empty. |
| `build_all` | `bool` | Enables full matrix build when `true`. |
| `platforms` | `[]string` | Overrides `platforms` when non-empty. |
| `exact_name` | `bool` | Enables `exact_name` when `true`. |
| `tags` | `[]string` | Appends profile tags to base `tags`. |
| `build_flags` | `[]string` | Appends profile flags to base `build_flags`. |

---

### 6. Development Watcher (`dev.watch`)

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | Debounce window in milliseconds before rebuilding after file changes. |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | File extensions that trigger a rebuild (leading dot optional). |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | Directory names or relative paths skipped by the watcher. |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | Filenames or suffixes ignored by the watcher. |

---

### 7. Asset Minifier (`minify`)

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | Enables minification before compilation. |
| `dirs` | `[]string` | `[]` | Source directories to mirror into `<dir>_min`. |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | File types compressed; all other files in `dirs` are streamed verbatim via `io.Copy`. |

---

### 8. Lifecycle Hooks (`scripts`) & Custom Tasks (`commands`)

- **`scripts`**: Supports `pre_build`, `post_build`, `pre_run`, and `post_run`. Each accepts any valid task format (string, step array, OS map, `$` reference).
- **`commands`**: User-defined tasks executed via `craft task <name>` / `craft t <name>` (and globally via `craft task -g <project> <name>`). See the [Task Runner Guide](#core-features/task-runner) for full syntax, macros, and global tasks.

---

## Related Guides

- [CLI Reference](#cli-reference) — Flag overrides and command usage.
- [Task Runner Guide](#core-features/task-runner) — Tasks, macros, hooks, and `craft global`.
- [Toolchain Isolation](#core-features/toolchain) — Pinning and verifying Go versions.
