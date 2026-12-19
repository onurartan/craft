# Task Runner & Global Tasks

Craft includes a cross-platform task runner configured under `commands:` in `.craft.yaml`. Tasks replace ad-hoc Makefiles and shell scripts with a consistent syntax across Linux, macOS, and Windows — and can be invoked locally or from any directory via `craft global`.

---

## 1. Defining Tasks

Declare tasks under `commands:` in `.craft.yaml`. Craft supports four task shapes:

```yaml
commands:
  # 1. Single shell command
  seed: "go run ./cmd/seed"

  # 2. Sequential steps (aborts immediately on first non-zero exit)
  ci:
    - "go fmt ./..."
    - "go vet ./..."
    - "go test -race ./..."

  # 3. OS-specific command map (keys: windows, linux, darwin/macos, default)
  purge:
    windows: "del /Q /S bin\\*"
    darwin: "rm -rf bin/*"
    linux: "rm -rf bin/*"
    default: "rm -rf bin/*"

  # 4. Nested task groups
  migrate:
    db: "goose -dir ./migrations up {ARGS}"
    status: "goose -dir ./migrations status"
```

---

## 2. Running Tasks (`craft task` / `craft t`)

Use `craft task` or its short alias `craft t`:

```bash
# List all tasks defined in .craft.yaml
craft task

# Run a top-level task
craft task seed
craft t seed

# Run a nested task and forward flags verbatim
craft task migrate db --force
craft t migrate db --force
```

### Separation from `craft run` and Built-in Commands
- `craft task` **only** executes tasks declared under `commands:`. Unknown task names fail immediately with a non-zero exit code and never trigger a Go build.
- `craft run` compiles and runs your Go binary. If you accidentally run `craft run <task-name>` where `<task-name>` matches an entry under `commands:`, Craft rejects it and points you to `craft task <name>` (`craft t <name>`). To pass an argument with that same name directly to your Go binary, escape it with `--` (`craft run -- migrate`).
- All flags after the task name (e.g. `--force`, `--port 8080`, `-v`) are forwarded untouched to the task.

---

## 3. Task Composition (`$`)

Prefix a step with `$` to reuse another task (including nested tasks with spaces). Circular or overly deep chains are rejected at depth 4.

```yaml
commands:
  lint: "golangci-lint run ./..."
  test: "craft test -race ./..."
  migrate:
    db: "goose up"

  verify:
    - "$lint"
    - "$test"
    - "$migrate db"
```

---

## 4. Environment Variables (`commands.envs`)

Declare shared task environment variables under `commands.envs`. They are injected into the OS environment of every task **and** exposed as `{VAR_NAME}` macros:

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. Macros

Craft expands `{MACRO}` placeholders before passing the command string to the host shell (`sh -c` on Unix, `cmd /C` on Windows). User variables in `commands.envs` take precedence over built-in macros.

| Macro | Value |
| :--- | :--- |
| `{OS}` | Host `runtime.GOOS` (`linux`, `darwin`, `windows`) |
| `{ARCH}` | Host `runtime.GOARCH` (`amd64`, `arm64`, etc.) |
| `{SRC_DIR}` | Project `entry_point` |
| `{OUT_DIR}` | Project `output_dir` |
| `{APP_NAME}` | Project `name` |
| `{WORKSPACE_ROOT}` | Target project root directory (forward slashes) |
| `{CALLER_DIR}` | Directory where the user invoked `craft task` (also exported as `CRAFT_CALLER_DIR`) |
| `{TIMESTAMP}` | Current timestamp (`YYYYMMDD_HHMM`) |
| `{GIT_COMMIT}` | Short `HEAD` commit hash from target project root (evaluated lazily only when present) |
| `{ARGS}` | Arguments/flags passed after the task name, verbatim |

> [!NOTE]
> - For single-string tasks, if `{ARGS}` is omitted, CLI arguments are appended automatically to the end of the command.
> - For composite step arrays, CLI arguments are passed only to steps that explicitly include `{ARGS}`.
> - `{ARGS}` values are **never** auto-rewritten to absolute paths, keeping flags and URLs intact.

### `{APP_BIN_PATH}` Macro
Resolves the project binary path cleanly across operating systems:
- `{APP_BIN_PATH}` — Compiles the current target first, then substitutes the binary path.
- `{APP_BIN_PATH:NOBUILD}` — Substitutes the binary path without triggering a build.
- `{APP_BIN_PATH:linux/amd64}` or `{APP_BIN_PATH:NOBUILD:windows/amd64}` — Resolves a specific platform target.

---

## 6. Global Tasks (`craft global` & `craft task -g`)

Register a Craft project once so you can run its tasks from **any directory** — even directories without a `.craft.yaml`. The target project's own `.craft.yaml` always remains the single source of truth; Craft never caches or duplicates task definitions.

### Registering and Managing Projects

```bash
# Run from inside a Craft project directory (must contain .craft.yaml)
craft global add                  # Uses .craft.yaml 'name:' or folder basename
craft global add my-tools         # Register under an explicit alias
craft global add my-tools --force # Rename an already registered directory

# List all registered projects with ok/missing status
craft global ls

# Inspect tasks for all registered projects matching a name
craft global ls my-tools

# Unregister without touching files on disk
craft global rm my-tools
craft global rm --path /path/to/project

# Remove all missing/deleted entries at once
craft global prune
```

Registry metadata is stored in `~/.craft/projects.yaml` (versioned list schema, written atomically).

### Executing Global Tasks

Pass `-g` / `--project` (and optionally `--path`) **before** the task name:

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### Execution Context Guarantees
When running `craft task -g <project> <task>`:
1. **Working directory (`cmd.Dir`)** is always the **target project root** so relative scripts, virtualenvs (`uv`), and `.env` files resolve reliably.
2. **`CRAFT_CALLER_DIR`** (and `{CALLER_DIR}`) is set to the directory from which you invoked Craft, allowing scripts to reference caller-relative files explicitly when needed.
3. **Toolchain & Envs** come strictly from the **target project's** `.craft.yaml`, not the caller's directory.
4. **Duplicate project names**:
   - In an interactive terminal (TTY), Craft opens a keyboard picker (`↑`/`↓` or `j`/`k`, `Enter` to select, `Esc`/`Ctrl+C` to cancel) showing each project's path and `ok`/`missing` status.
   - In non-TTY environments (pipes, CI, `< /dev/null`), Craft never hangs waiting for input; it prints all candidate paths and exits non-zero with a `--path` hint.

---

## 7. Build & Run Lifecycle Hooks (`scripts`)

Hook tasks into `craft build`, `craft run`, `craft irun`, and `craft dev` using the `scripts:` block:

```yaml
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Artifacts ready in {OUT_DIR}'"
  pre_run:
    - "echo 'Starting {APP_NAME}'"
  post_run:
    - "echo 'Stopped {APP_NAME}'"
```

**Execution order during `craft build`:**
1. `pre_build`
2. Asset minification (if `minify.enabled: true`)
3. Compilation (with `auto_install` retry if enabled)
4. `post_build` (runs only when all targets succeed)

In `craft dev`, `pre_build` and `post_build` also run on every reload cycle.
