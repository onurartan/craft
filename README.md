<div align="center">
  <a href="https://craft.trymagic.xyz">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/banner-dark.svg" />
      <source media="(prefers-color-scheme: light)" srcset="docs/banner-light.svg" />
      <img src="docs/banner-dark.svg" alt="Craft — The Modern Build Engine & Task Runner for Go" width="100%" />
    </picture>
  </a>

  <br /><br />

  <p>
    <a href="https://github.com/onurartan/craft/releases"><img src="https://img.shields.io/badge/version-v1.0.0-18181b?style=flat-square&labelColor=27272a&color=0ea5e9" alt="Version v1.0.0" /></a>
    <a href="https://github.com/onurartan/craft/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/onurartan/craft/ci.yml?branch=main&style=flat-square&label=CI&labelColor=27272a" alt="CI Status" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=27272a" alt="Go 1.25+" /></a>
    <a href="https://github.com/onurartan/craft/stargazers"><img src="https://img.shields.io/github/stars/onurartan/craft?style=flat-square&labelColor=27272a&color=eab308" alt="GitHub Stars" /></a>
    <a href="LICENSE.txt"><img src="https://img.shields.io/badge/license-MIT-22c55e?style=flat-square&labelColor=27272a" alt="MIT License" /></a>
    <a href="https://craft.trymagic.xyz/docs.html"><img src="https://img.shields.io/badge/docs-craft.trymagic.xyz-6366f1?style=flat-square&labelColor=27272a" alt="Documentation" /></a>
  </p>

  <p>
    <a href="https://craft.trymagic.xyz">Website</a> ·
    <a href="https://craft.trymagic.xyz/docs.html">Documentation</a> ·
    <a href=".docs/changelog.md">Changelog (v1.0.0)</a> ·
    <a href="CRAFT.md">Why Craft</a> ·
    <a href="CONTRIBUTING.md">Contributing</a>
  </p>
</div>

<br />

**Craft** is a single-binary build tool, task runner, and Go toolchain manager driven by one `.craft.yaml` file.

Instead of juggling Makefiles, shell scripts, file watchers, and manual `GOOS`/`GOARCH` loops across Linux, macOS, and Windows, Craft brings your everyday Go workflows into one consistent CLI — while staying 100% compatible with standard `go` flags and commands.

---

## Why Craft?

| Capability | What It Solves |
|---|---|
| **One-Command Cross-Builds** | Compile for Linux, macOS, and Windows (AMD64 & ARM64) concurrently without shell loops. |
| **Pinned Go Toolchains** | Lock an exact Go version per project so every teammate and CI runner builds identically. |
| **Built-In Task Runner** | Replace project Makefiles with readable, cross-platform YAML tasks — runnable locally or globally from any directory. |
| **Hot-Reload Development** | Watch your source files and automatically rebuild and restart your app on save with `craft dev`. |
| **Native Go Compatibility** | Pass standard Go flags (`-race`, `-buildvcs=false`, `-gcflags`, `-tags`, `-ldflags`) directly to Craft commands. |
| **Clean Diagnostics** | Readable compiler error reports with hints, plus `craft doctor` for instant environment checks. |
| **Zero Extra Runtimes** | Includes inline `.go` script execution, module shorthand aliases, and built-in web asset minification — no Node.js or external tools needed. |

---

## Installation

Requires Go installed locally (make sure `GOBIN` is on your `PATH`):

```bash
go install github.com/onurartan/craft@latest
```

Verify the installation:

```bash
craft --version
```

---

## Quick Start

### Adopting Craft in an Existing Go Project

```bash
# 1. Generate .craft.yaml automatically from your project
craft init

# 2. Build and run your application
craft run

# 3. Start hot-reload development
craft dev

# 4. Cross-compile for all platforms
craft build --all
```

### Starting a Brand-New Project

Craft can interactively scaffold a Fiber API, Gin API, or Cobra CLI project ready to run:

```bash
craft create
```

---

## Configuration (`.craft.yaml`)

A single `.craft.yaml` at your project root describes how your project builds, runs, and automates tasks:

```yaml
name: "api"
version: "file:.version"
toolchain: "go1.25.0"
entry_point: "./cmd/api"
output_dir: "bin"

build_all: false
platforms: ["current"]
strip_debug: true
trimpath: true
build_flags: []

profiles:
  release:
    output_dir: "releases/v1"
    platforms: ["linux/amd64", "windows/amd64", "darwin/arm64"]
    exact_name: false
    build_flags: ["-buildvcs=false"]

commands:
  envs:
    DB_USER: "admin"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"

  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --user {DB_USER} {ARGS}"

  setup:
    - "$clean"
    - "$migrate db"
    - "echo 'Setup complete for {APP_NAME} ({OS}/{ARCH})'"
```

---

## Everyday Workflows

### Build, Run & Native Go Flags

Pass Go compiler flags right alongside Craft commands, and separate application arguments with `--`:

```bash
craft run -- --port 8080
craft run -race -- --port 8080
craft build -P release
craft build -buildvcs=false -gcflags="-N -l"
```

### Local & Global Tasks (`craft task` / `craft t`)

List or run any task defined under `commands:` in `.craft.yaml`:

```bash
craft task                    # List available tasks
craft task setup              # Run a multi-step task
craft t migrate db --force    # Short alias + forwarded arguments
```

Register a project once with `craft global add` to run its tasks from **any directory** on your machine:

```bash
# Inside your project folder (once)
craft global add

# From anywhere else
craft t -g api migrate db --force
craft global ls
```

### Pinned Toolchains & Environment Checks

Keep every developer on the exact same Go version and spot mismatches early:

```bash
craft toolchain                     # Overview of active toolchain
craft toolchain install --remote    # Interactive Go version picker
craft toolchain use 1.25.0          # Pin Go 1.25.0 in .craft.yaml
craft doctor                        # Check system Go, pinned toolchain, go.mod, and go.work
```

### Package Shortcuts & Inline Scripts

```bash
craft add gh:gofiber/fiber/v2       # Expands gh:, gl:, bb:, x:, in:
craft sync                          # Tidy, download, verify + summary diff
craft run --script scripts/seed.go  # Run a standalone .go file with auto-resolved deps
```

---

## Command Reference

### Core Commands

| Command | Description |
|---|---|
| `craft build [entry]` | Compile configured targets (accepts `-P <profile>`, `--all`, and native `go build` flags) |
| `craft run [flags] [-- args]` | Build and execute the project binary (or run a standalone file with `--script`) |
| `craft dev [flags] [-- args]` | Watch source files and rebuild/restart automatically on save |
| `craft task [name] [args]` (`t`) | Run or list project tasks; use `-g <project>` to run tasks from a global project |
| `craft global <add\|ls\|rm\|prune>` | Register and manage global projects accessible from any directory |
| `craft irun [args]` | Run the previously compiled binary without rebuilding |
| `craft init [name\|fix]` | Generate `.craft.yaml` for an existing Go project or repair missing sections |
| `craft create` | Interactively scaffold a new Go API or CLI project |
| `craft clean [--go-cache] [--all]` | Remove build artifacts, temporary dev binaries, and caches |
| `craft doctor` | Inspect Go versions, pinned toolchain, workspace compatibility, and environment health |

### Toolchain & Go Wrappers

| Command | Description |
|---|---|
| `craft toolchain` | Install, list, switch, remove, and clean isolated Go toolchains |
| `craft go [args...]` | Run any native `go` command using the project's pinned toolchain |
| `craft install [flags] [pkgs]` (`i`) | Install the local project binary or remote packages (with alias support) |
| `craft add <packages...>` | Add Go dependencies (`go get` + `go mod tidy`) with shorthand prefixes |
| `craft remove <packages...>` | Remove dependencies and tidy `go.mod` |
| `craft sync` | Run `tidy`, `download`, and `verify`, showing added, updated, and removed modules |
| `craft check` | Run `fmt`, `vet`, and `test` in sequence |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | Forward directly to the corresponding Go commands |

---

## Documentation & Contributing

* **Full Documentation (6 languages + local AI search):** [craft.trymagic.xyz/docs.html](https://craft.trymagic.xyz/docs.html)
* **Release Notes:** [.docs/changelog.md](.docs/changelog.md)
* **The Story Behind Craft:** [CRAFT.md](CRAFT.md)
* **Contributing Guide:** [CONTRIBUTING.md](CONTRIBUTING.md)

## License

MIT License. See [LICENSE.txt](LICENSE.txt) for details.
