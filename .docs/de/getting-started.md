# Erste Schritte

Craft ist ein deklaratives Build-Tool und ein Task Runner für Go-Projekte. Es kapselt die Standard-Go-Toolchain um eine einzelne `.craft.yaml`-Datei, sodass dein Team Go-Versionen pinnen, Cross-Compilation durchführen, Hot-Reload nutzen und Projekttasks konsistent unter Linux, macOS und Windows ausführen kann.

---

## Voraussetzungen

- Lokal installiertes Go (zur Installation von Craft selbst)
- `GOBIN` im `PATH` (Standard: `~/go/bin` unter Linux/macOS bzw. `%USERPROFILE%\go\bin` unter Windows)

---

## Installation

Installiere das aktuelle Release über `go install`:

```bash
go install github.com/onurartan/craft@latest
```

Überprüfe die Installation und deine Umgebung:

```bash
craft --version
craft doctor
```

---

## Option 1: Neues Projekt erstellen

Nutze den interaktiven Scaffolding-Befehl, um ein neues Go-Repository aufzusetzen:

```bash
craft create
```

Craft fragt nach einem Template (Fiber REST API, Gin REST API oder Cobra CLI), dem Modulnamen und dem Zielverzeichnis, initialisiert anschließend `go.mod`, lädt die Abhängigkeiten herunter und erzeugt eine Starter-`.craft.yaml`.

---

## Option 2: Craft in einem bestehenden Projekt einführen

Führe im Wurzelverzeichnis eines bestehenden Go-Projekts folgenden Befehl aus:

```bash
craft init
```

Craft liest `go.mod` aus, erkennt den Einstiegspunkt des `main`-Pakets (`.` oder `./cmd/<name>`), ermittelt deine lokale Go-Version und generiert `.craft.yaml` sowie `.version`.

---

## Zentraler Entwickler-Workflow

### 1. Bauen und Ausführen

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run` schreibt seine kompakten Statuszeilen (`Building`, `Finished`, `Running`) nach `stderr`, sodass `stdout` deiner Anwendung für Pipes und Umleitungen unverfälscht bleibt.

### 2. Entwicklung mit Hot-Reload

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev` überwacht die konfigurierten Dateiendungen (einschließlich neu angelegter Unterverzeichnisse), führt die Hooks `pre_build` und `post_build` aus, kompiliert in ein temporäres Binary und startet deinen Prozess bei Dateiänderungen neu.

### 3. Eigene Tasks ausführen (lokal und global)

Definiere wiederverwendbare Befehle unter `commands:` in `.craft.yaml` und führe sie mit `craft task` (oder dem Alias `craft t`) aus:

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. Prüfen, Synchronisieren und Bereinigen

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## Nächste Schritte

- [Konfigurationsleitfaden](#configuration) — Vollständiges `.craft.yaml`-Schema, Build-Profile und Versionsinjektion.
- [CLI-Referenz](#cli-reference) — Alle Befehle, Flags und Exit-Verhalten im Detail.
- [Toolchain-Isolation](#core-features/toolchain) — Projektbezogenes Pinnen von Go-Versionen, SHA-256-Verifizierung und `go.mod`/`go.work`-Prüfungen.
- [Task Runner](#core-features/task-runner) — Makros, `$`-Komposition, Lifecycle-Hooks und globale Tasks.
- [Changelog](#changelog) — Alle Änderungen in `v1.0.0`.
