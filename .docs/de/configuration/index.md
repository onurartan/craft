# Konfigurationsleitfaden (`.craft.yaml`)

`.craft.yaml` ist die zentrale Konfigurationsdatei eines Craft-Projekts. Jedes Feld besitzt sinnvolle Standardwerte, sodass du nur die Einstellungen deklarieren musst, die von den Defaults abweichen.

---

## Vollständiges Schema-Beispiel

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

## Feldreferenz

### 1. Metadaten, Toolchain & Pfade

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | Basisname des Ausgabebinaries. Für Builds erforderlich. |
| `toolchain` | `string` | `""` | Gepinnte Go-Version mit expliziter Patch-Angabe (z. B. `go1.25.0` oder `1.25.0`). Leer nutzt System-Go. |
| `entry_point` | `string` | `"."` | Pfad zum `main`-Paket (`"."` oder `"./cmd/api"`). Relative Verzeichnisse ohne `./` werden automatisch normalisiert. |
| `output_dir` | `string` | `"bin"` | Zielverzeichnis für kompilierte Artefakte. |
| `auto_install` | `bool` | `true` | Führt einmalig `go mod tidy` aus und wiederholt den Build, wenn er wegen fehlender Module oder `go.sum`-Einträge scheitert. |

---

### 2. Versionierung & LDFLAGS-Injektion

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | Statischer String, `file:<path>`, `file:<path>\|<key.path>` oder `in_go:<pkg>.<Var>`. |
| `version_pkg` | `string` | `""` | Go-Symbolpfad für die Injektion via `-ldflags -X` (z. B. `main.Version`). Injiziert zusätzlich `<version_pkg>_Date`. |

**Unterstützte `version`-Extraktoren:**
- **Statischer String:** `"1.0.0"`
- **Reine Textdatei:** `"file:.version"` (liest den Dateiinhalt aus und entfernt führende/abschließende Leerzeichen)
- **JSON-/YAML-Schlüssel:** `"file:package.json|version"` oder `"file:meta.yaml|app.release.version"`
- **Go-AST-Inspektion:** `"in_go:./pkg/version.AppVersion"` (liest ein `const`- oder `var`-String-Literal aus, ohne zu kompilieren)

---

### 3. Zielplattformen

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | Kompiliert parallel für `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64` und `darwin/arm64`. |
| `platforms` | `[]string` | `["current"]` | Explizite Liste von `os/arch`-Zielen (`"current"` wird zu Host-`GOOS/GOARCH` aufgelöst). Wird bei `build_all: true` ignoriert. |
| `exact_name` | `bool` | `false` | Lässt `-<os>-<arch>`-Suffixe auch bei Multi-Target-Builds weg (`.exe` wird unter Windows weiterhin angehängt). |

---

### 4. Compiler-Flags & Optimierung

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | Hängt `-s -w` an `-ldflags` an, um Symboltabellen und DWARF-Debug-Informationen zu entfernen. |
| `trimpath` | `bool` | `true` | Übergibt `-trimpath`, um Dateisystempfade des Build-Hosts aus Binaries zu entfernen. |
| `cgo_enabled` | `bool` | `false` | Setzt `CGO_ENABLED=1` bei `true` und `0` bei `false`. Wird automatisch auf `1` erzwungen, wenn `-race`, `-msan` oder `-asan` aktiv ist. |
| `race` | `bool` | `false` | Übergibt `-race` (aktiviert CGO automatisch). |
| `tags` | `[]string` | `[]` | Go-Build-Tags, die in `-tags` zusammengeführt werden. |
| `build_flags` | `[]string` | `[]` | Zusätzliche native `go build`-Flags (z. B. `["-buildvcs=false", "-gcflags=-N -l"]`). Werden sauber mit den Craft-Defaults zusammengeführt. |

---

### 5. Build-Profile (`profiles`)

Profile überschreiben Basisfelder, sobald sie über `craft build -P <name>` oder `craft run -P <name>` ausgewählt werden.

| Profil-Feld | Typ | Verhalten |
| :--- | :--- | :--- |
| `name` | `string` | Überschreibt den Binary-Namen, sofern nicht leer. |
| `output_dir` | `string` | Überschreibt das Ausgabeverzeichnis, sofern nicht leer. |
| `build_all` | `bool` | Aktiviert bei `true` den vollständigen Matrix-Build. |
| `platforms` | `[]string` | Überschreibt `platforms`, sofern nicht leer. |
| `exact_name` | `bool` | Aktiviert `exact_name`, wenn `true`. |
| `tags` | `[]string` | Hängt Profil-Tags an die Basis-`tags` an. |
| `build_flags` | `[]string` | Hängt Profil-Flags an die Basis-`build_flags` an. |

---

### 6. Entwicklungs-Watcher (`dev.watch`)

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | Debounce-Zeitfenster in Millisekunden vor dem Rebuild nach Dateiänderungen. |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | Dateiendungen, die einen Rebuild auslösen (führender Punkt optional). |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | Verzeichnisnamen oder relative Pfade, die der Watcher ignoriert. |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | Dateinamen oder Suffixe, die der Watcher ignoriert. |

---

### 7. Asset-Minifier (`minify`)

| Feld | Typ | Standard | Beschreibung |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | Aktiviert die Minifizierung vor dem Kompilieren. |
| `dirs` | `[]string` | `[]` | Quellverzeichnisse, die nach `<dir>_min` gespiegelt werden. |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | Dateitypen, die komprimiert werden; alle übrigen Dateien in `dirs` werden unverändert per `io.Copy` gestreamt. |

---

### 8. Lifecycle-Hooks (`scripts`) & Benutzerdefinierte Tasks (`commands`)

- **`scripts`**: Unterstützt `pre_build`, `post_build`, `pre_run` und `post_run`. Jeder Hook akzeptiert jedes gültige Task-Format (String, Schritt-Array, OS-Map, `$`-Referenz).
- **`commands`**: Benutzerdefinierte Tasks, die über `craft task <name>` / `craft t <name>` (sowie global über `craft task -g <project> <name>`) ausgeführt werden. Details zu Syntax, Makros und globalen Tasks findest du im [Task-Runner-Leitfaden](#core-features/task-runner).

---

## Weiterführende Leitfäden

- [CLI-Referenz](#cli-reference) — Flag-Overrides und Befehlsverwendung.
- [Task-Runner-Leitfaden](#core-features/task-runner) — Tasks, Makros, Hooks und `craft global`.
- [Toolchain-Isolation](#core-features/toolchain) — Go-Versionen pinnen und verifizieren.
