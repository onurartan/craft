# Hot-Reload Development (`craft dev`)

`craft dev` watches your project files, rebuilds on changes, and restarts your binary automatically.

```bash
craft dev
craft dev -race -- --port 8080
```

Any native `go build` flags (such as `-race`, `-buildvcs=false`, `-tags=dev`) can be placed before `--`, and application arguments can be passed after `--`.

---

## How It Works

1. **Recursive watch + dynamic subdirectories**: Scans the workspace with `filepath.WalkDir` and registers watched directories with `fsnotify`. When you create a new package directory while `craft dev` is running, Craft watches it automatically without needing a restart.
2. **Event debouncing**: Waits `delay_ms` (default `500` ms) after the last relevant file change before rebuilding, avoiding redundant builds during multi-file IDE saves.
3. **Lifecycle hooks**: Runs `scripts.pre_build` before compiling and `scripts.post_build` after a successful build on each reload cycle.
4. **Temporary binaries**: Compiles into your OS temp directory (`craft-dev-<name>-<timestamp>`) so your workspace stays clean, and removes the old binary on every rebuild and on `SIGINT`/`SIGTERM`.
5. **Auto-install retry**: When `auto_install: true` and a reload fails due to a newly imported missing module, Craft runs `go mod tidy` once and retries the build automatically.

---

## Configuration

Customize watch behavior in `.craft.yaml`:

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs` matches both directory basenames (e.g. `node_modules`) and relative paths (e.g. `web/dist`).
- `exclude_files` matches exact filenames or filename suffixes (e.g. `_test.go`).

---

## Troubleshooting

### Linux `inotify` Watch Limit
On Linux, large repositories can exceed the default `fs.inotify.max_user_watches` limit (often `8192`). Check your current limit with `craft doctor`, and increase it if needed:

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### Cleaning Up Stale Temp Binaries
If a session was terminated abruptly with `SIGKILL`, sweep leftover temporary binaries with:

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
