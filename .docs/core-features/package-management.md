# Package Management & Go Wrappers

Craft wraps Go's module commands (`go get`, `go mod`, `go install`) with registry shortcuts and automatic `go mod tidy`, while always respecting your project's pinned `.craft.yaml` toolchain.

---

## Registry Aliases

Shortcuts expand automatically in `craft add`, `craft remove`, and `craft install`:

| Prefix | Expands To | Example |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## Adding & Removing Dependencies

### `craft add`
Runs `go get` followed by `go mod tidy`, forwarding native Go flags (`-u`, `-t`, `-v`):

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
Drops packages with `go get <pkg>@none` and runs `go mod tidy`:

```bash
craft remove gh:joho/godotenv
```

### Automatic Module Resolution (`auto_install`)
When `auto_install: true` in `.craft.yaml` (the default), if `craft build`, `craft run`, `craft dev`, or local `craft install` fails because of a missing module or `go.sum` entry, Craft runs `go mod tidy` once and retries the build automatically. Disable per-run with `--no-auto-install`.

---

## Synchronizing Dependencies (`craft sync`)

`craft sync` runs `go mod tidy`, `go mod download`, and `go mod verify` sequentially, then prints a summary of added, removed, and updated modules:

```bash
craft sync
```

---

## Installing Binaries (`craft install` / `craft i`)

`craft install` supports both local projects and remote Go tools while preserving native `go install` flags (`-p`, `-buildvcs=false`, `-ldflags`, `-tags`, `-race`, `-v`):

```bash
# Local project install (applies .craft.yaml flags such as strip_debug, trimpath, version_pkg)
craft install
craft install -ldflags="-X main.commit=abc123" .
craft install ./cmd/server

# Remote tool install (expands aliases, appends @latest when version is omitted,
# and does NOT inject local .craft.yaml flags into third-party tools)
craft install gh:air-verse/air
craft install golang.org/x/tools/gopls@v0.16.0
```

---

## Direct Go Passthrough (`craft go`)

For any Go subcommand without a dedicated Craft wrapper (`go env`, `go work`, `go list`, `go doc`, `go tool`, `go mod graph`, `go fix`, etc.), use `craft go` to execute it directly through the project's pinned toolchain:

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
