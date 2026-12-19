# The Story of Craft

Every tool is born out of a specific frustration. For Craft, that frustration was the repetitive, boilerplate-heavy nature of building Go applications.

For a long time, I used a crude version of Craft. It wasn't a CLI; it was just a `scripts/gocraft.go` file that I shamelessly copy-pasted from project to project. It did the heavy lifting, but carrying it around felt wrong.

The Go toolchain is incredibly powerful, but interacting with it for complex, multi-platform releases can be exhausting. Every time I needed to compile binaries for Linux, Windows, and macOS, I found myself wrestling with `GOOS` and `GOARCH` environment variables. I tried Makefiles, but writing OS-specific bash scripts and dealing with syntax quirks quickly turned my project roots into a messy graveyard of build instructions.

I needed something lightweight that just _worked_ without draining my energy.

So, I converted my trusty script into a standalone CLI tool and named it **Craft**. Initially, I built it purely for myself to replace Makefiles and cross-compile apps cleanly. As I added more features—like a built-in hot-reload watcher as a simpler alternative to separate reload tools—I realized I wasn't the only developer facing this problem.

I decided to open-source Craft for Go developers who want standard Go tooling backed by a single declarative configuration file.

---

## How Craft Works

Craft wraps the native Go compiler rather than replacing it. By defining your build settings in one file, Craft handles environment variables, cross-compilation targets, and readable build output automatically.

### The Source of Truth: `.craft.yaml`

Instead of imperative shell commands, Craft uses a declarative YAML configuration. You define _what_ you want, and Craft figures out _how_ to build it.

```yaml
name: "api-server"
entry_point: "."
output_dir: "bin"

# Dynamic LDFLAGS Injection
version: "in_go:main.AppVersion"
version_pkg: "main.Version"

# Default Targets
build_all: false
platforms: ["current"]

# Hot-Reload Engine
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "env"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules"]
```

With this simple file, running `craft build` automatically injects your version via `-ldflags`, applies `-trimpath` and `-s -w` for production optimization, and drops the compiled binary right into your `bin/` folder. No bash required.

### Build Profiles

The real reason developers cling to Makefiles is to handle different deployment scenarios (e.g., `make build-local` vs `make build-release`).

Craft handles this with **Profiles**. You can define specific workflows in your `.craft.yaml` that override your base settings dynamically.

```yaml
profiles:
  # For local NPM distribution
  npm:
    output_dir: "npm/bin"
    build_all: true
    exact_name: false

  # For production GitHub releases
  release:
    output_dir: "releases/v1"
    platforms: ["linux/amd64", "windows/amd64", "darwin/arm64"]
    exact_name: false
```

Need to package your app for an NPM release? Just run:

```bash
$ craft build -P npm
```

Craft overrides the default `bin/` directory, compiles each target concurrently, and writes the platform-specific binaries into `npm/bin/`.

### The Evolution: Task Runner & Toolchain Manager

As Craft grew, two new frustrations emerged:

1. **The Scripts Problem:** Even with Craft handling builds, developers still needed Makefiles or `package.json` to run database migrations, test suites, or setup scripts.
2. **The SDK Problem:** Different projects require different Go versions, and switching between them manually quickly got tedious.

Instead of stitching together separate tools like `nvm` and `make`, Craft grew to cover those gaps:

- **Task Runner:** With the `commands` and `scripts` blocks, Craft natively executes custom OS-specific macros and hooks into the build lifecycle. Running `craft task db-migrate` (or `craft t db-migrate`) completely eliminates the need for Makefiles.
- **Toolchain Manager:** Craft can natively download, cache, and switch between official Go compiler versions on the fly. You can bind a specific Go version to your project, ensuring every developer on your team compiles with the exact same environment.

### Simplicity is Everything

Software engineering is already complex enough; your build tools shouldn't add to the cognitive load. Craft was built on a single philosophy: **Simplicity is everything.** Write your code, define your workflows, and let Craft handle the rest.
