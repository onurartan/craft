# Toolchain Isolation

Craft manages per-project Go toolchains under `~/.craft/toolchains`, guaranteeing that every developer and CI runner compiles with the exact Go version declared in `.craft.yaml` — without altering system-wide Go installations.

---

## 1. Pinning a Go Version

Add a full patch version to `.craft.yaml` (both `go1.25.0` and `1.25.0` normalize to `go1.25.0`):

```yaml
toolchain: "go1.25.0"
```

Or pin it via the CLI:

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> Minor-only versions such as `1.25` or `go1.25` are rejected intentionally so builds never silently drift between patch releases. Always specify an explicit patch version (e.g. `go1.25.0`) or a valid prerelease (e.g. `go1.25rc1`).

---

## 2. Managing Toolchains (`craft toolchain`)

| Command | Description |
| :--- | :--- |
| `craft toolchain` | Show active project rule, resolved Go engine, and quick commands |
| `craft toolchain install <ver>` | Download, verify SHA-256, verify `go version`, and install `<ver>` |
| `craft toolchain install --remote` | Interactive menu to pick and install a release from `go.dev` |
| `craft toolchain install <ver> --no-cache` | Skip `~/.craft/cache/archives` and download fresh |
| `craft toolchain use <ver>` | Pin `<ver>` in `.craft.yaml` (installs automatically if missing) |
| `craft toolchain list` | List installed toolchains with disk usage and active marker |
| `craft toolchain list --remote` | Browse available releases from `go.dev` |
| `craft toolchain list --select-mode` | Interactively switch between installed local toolchains |
| `craft toolchain remove <ver>` | Delete an installed toolchain directory from `~/.craft/toolchains` |
| `craft toolchain clean [ver]` | Remove cached archive(s) from `~/.craft/cache/archives` |

---

## 3. Isolation & Security Guarantees

### Strict Subprocess Environment
Every `go` command and task executed by Craft passes through a single environment builder (`ResolveToolchain` / `BuildToolchainEnvForDir`):
- Invokes `<toolchainDir>/bin/go` directly rather than relying on the host `PATH`.
- Forces **`GOTOOLCHAIN=local`**, overriding `go env -w` or `$GOROOT/go.env` so Go never silently downloads or switches versions behind Craft's back.
- Overrides **`GOROOT`** to the isolated toolchain directory and prepends **`<toolchainDir>/bin`** to `PATH` (so child processes like `go generate` and shell tasks also resolve the pinned `go`).
- Warns on `stderr` if `GOPATH` resolves to the same directory as `GOROOT`.
- For global tasks (`craft task -g <project>`), resolves the toolchain strictly from the **target project's** `.craft.yaml`.

### Checksums, Locking & Atomic Installation
1. **Per-version file locks**: Concurrent downloads for the same version (across goroutines or separate Craft processes) serialize on `~/.craft/toolchains/.locks/<version>.lock` (`flock` on Unix, `LockFileEx` on Windows) with double-check locking.
2. **Official SHA-256 verification**: Craft fetches the official `sha256` digest from `go.dev/dl/?mode=json&include=all` and validates every downloaded or cached archive before extraction. Mismatches abort immediately and delete temp files.
3. **Hardened archive extraction**: Strips the leading `go/` folder, preserves Unix executable (`+x`) permissions, and rejects `..` traversal, absolute paths, Windows drive prefixes, escaping hardlinks, and direct or chained escaping symlinks.
4. **Isolated `go version` check**: Before finalizing, Craft runs `<staged>/bin/go version` inside an **empty temporary directory** with `GOTOOLCHAIN=local` so no workspace `go.mod` can distort the output.
5. **Atomic promotion**: Extraction runs on the same filesystem under `~/.craft/toolchains/.tmp-*`, writes a `.craft-toolchain-ok` completion marker, and promotes via atomic `os.Rename`. Interrupted or markerless directories are never treated as installed.

---

## 4. `go.work` and `go.mod` Compatibility Checks

Before launching Go with a pinned toolchain, Craft validates version constraints in order:
1. **`go.work`**: Unless `GOWORK=off`, checks the file specified by an absolute `GOWORK` or the nearest `go.work` walking upward from `entry_point`.
2. **`go.mod`**: Walks upward from the active `entry_point` directory to find the nearest `go.mod` (catching nested submodules under `cmd/` or `services/`).

If either file declares a `go` version strictly higher than `.craft.yaml`'s pinned `toolchain`, Craft exits non-zero with a clear diagnostic rather than silently switching toolchains:

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. Troubleshooting

Run `craft doctor` to inspect the full version matrix (`System Go`, `Craft Toolchain`, `go.mod`, `go.work`, `GOTOOLCHAIN`, `GOROOT`, `GOPATH`, and any mismatch warnings):

```bash
craft doctor
```

For low-level Go toolchain tracing, run any command with:

```bash
GODEBUG=toolchaintrace=1 craft build
```
