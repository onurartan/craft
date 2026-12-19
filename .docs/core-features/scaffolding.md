# Project Scaffolding & Initialization

Craft provides two ways to set up `.craft.yaml`: creating a new project from embedded templates (`craft create`), or adopting an existing Go codebase (`craft init`).

---

## Creating a New Project (`craft create`)

Start the interactive wizard:

```bash
craft create
```

Craft prompts for:
1. **Project type**:
   - **REST API Server** — Fiber or Gin starter with routing and configuration
   - **CLI Tool** — Cobra CLI starter with root and subcommand boilerplate
2. **Module / project name** (e.g. `my-api`)
3. **Output directory** (defaults to `./<project-name>`)

Craft renders the embedded templates, runs `go mod init` and `go mod tidy`, and writes a `.craft.yaml` configured for the new directory. Press `Ctrl+C` at any prompt to cancel cleanly.

---

## Adopting an Existing Project (`craft init`)

Run `craft init` in the root of an existing Go project:

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

What `craft init` does:
1. Detects the project name from the `module` line in `go.mod` (or falls back to the current directory basename).
2. Scans for `main.go` at the root or `cmd/<name>/main.go` to set `entry_point` (`.` or `./cmd/<name>`).
3. Detects your local Go version (stripping any `GOEXPERIMENT` suffixes like `-X:nodwarf5`) and sets `toolchain`.
4. Writes `.craft.yaml` and a default `.version` file (`0.1.0`) if one does not exist.

### Repairing an Existing Configuration (`craft init fix`)

If an older `.craft.yaml` is missing a `commands:` section, append a starter block safely without overwriting existing settings or comments:

```bash
craft init fix
```
