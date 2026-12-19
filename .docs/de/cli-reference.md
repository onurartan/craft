# CLI-Referenz

Jeder Craft-Befehl berücksichtigt die gepinnte Toolchain aus `.craft.yaml`, respektiert `NO_COLOR` und beendet sich im Fehlerfall mit einem Exit-Code ungleich null.

---

## Befehlsübersicht

| Befehl | Alias | Zweck |
| :--- | :--- | :--- |
| `craft build` | — | Konfigurierte Ziele kompilieren (akzeptiert native `go build`-Flags) |
| `craft run` | — | Projekt-Binary bauen und ausführen (oder `--script <file.go>`) |
| `craft task` | `craft t` | Eigenen Task aus `.craft.yaml` ausführen (lokal oder global via `-g`) |
| `craft global` | — | Global registrierte Projekte verwalten (`add`, `ls`, `rm`, `prune`) |
| `craft dev` | — | Dateien überwachen und bei Änderungen per Hot-Reload neu starten |
| `craft irun` | — | Zuvor kompiliertes Host-Binary sofort ausführen |
| `craft install` | `craft i` | Lokale Binaries (mit `.craft.yaml`-Flags) oder Remote-Go-Tools installieren |
| `craft add` / `remove` / `sync` | — | Go-Modulabhängigkeiten mit Registry-Aliassen verwalten |
| `craft go` | — | Passthrough an beliebige native `go`-Befehle mit gepinnter Toolchain |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | Weiterleitung an Standard-Go-Unterbefehle mit gepinnter Toolchain |
| `craft toolchain` | — | Isolierte Go-Versionen installieren, auflisten, wechseln, entfernen und bereinigen |
| `craft check` | — | `fmt`, `vet` und `test` sequenziell ausführen |
| `craft clean` | — | Build-Ausgaben, temporäre Dev-Binaries und Caches entfernen |
| `craft doctor` | — | Go-Toolchain, `go.mod`/`go.work` und Umgebungszustand prüfen |
| `craft init` / `create` | — | Bestehendes Go-Projekt einbinden oder neues Projekt per Scaffolding anlegen |
| `craft version` | `-v`, `--version` | Craft-Version ausgeben |

---

## Zentrale Build- und Ausführungsbefehle

### `craft build [entry] [flags...] [-- go-build-flags...]`
Kompiliert das Projekt anhand von `.craft.yaml`, optionalen Profilen und CLI-Overrides.

Akzeptiert sämtliche nativen `go build`-Flags direkt (`-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw`, `-C`).

Einbuchstabige Go-Flags, die sich mit Craft-Kurzoptionen überschneiden (`-v`, `-n`, `-p`, `-o`), können nach `--` übergeben werden:

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Craft-Flags:**
- `-n, --name <string>`: Namen des Binaries überschreiben.
- `-v, --version <string>`: Injizierten Versionsstring überschreiben.
- `-e, --entry <string>`: Pfad zum `main`-Paket überschreiben (Standard `.`).
- `-o, --out <string>`: Ausgabeverzeichnis überschreiben (Standard `bin`).
- `--ver-pkg <string>`: Variablenpfad für die Versionsinjektion via `-ldflags -X` (z. B. `main.AppVersion`).
- `--all`: Parallele Cross-Compilation für Linux, Windows und macOS (AMD64/ARM64).
- `-p, --platform <strings>`: Spezifische `os/arch`-Paare als Ziel festlegen (z. B. `linux/arm64,windows/amd64`).
- `--strip`: Debug-Symbole entfernen (`-s -w`, Standard `true`).
- `--exact-name`: OS-/Arch-Suffixe bei Ausgabedateinamen weglassen.
- `-P, --profile <string>`: Ein Build-Profil aus `.craft.yaml` anwenden.
- `--no-auto-install`: Automatischen Wiederholungsversuch mit `go mod tidy` bei fehlenden Modulen deaktivieren.
- `--verbose`: Rohe Go-Compiler-Ausgabe statt formatierter Diagnosen anzeigen.

---

### `craft run [go-build-flags...] [-- app-args...]`
Kompiliert das Projekt für den aktuellen Host und führt es sofort aus. Statusausgaben (`Building`, `Finished`, `Running`) landen auf `stderr`, während `stdout` unberührt bleibt.

- **Artefakt-Isolation:** Verwendet `./bin/<name>` wieder, wenn die effektiven Go-Build-Flags mit `craft build` übereinstimmen. Weichen laufzeitspezifische Flags ab (wie `-race` oder `-gcflags`), schreibt Craft nach `./.craft/bin/<name>`, sodass Produktions-Binaries in `./bin/` niemals überschrieben werden.
- **Argumente weiterleiten:** Nutze `--`, um Argumente wortwörtlich an dein Binary durchzureichen (z. B. `craft run -- --port 8080`, `craft run -race -- migrate`).
- **Entfernte Task-Syntax:** Entspricht das erste Argument (nicht nach `--`) einem Task unter `commands:`, bricht Craft mit einem Exit-Code ungleich null ab und verweist auf `craft task <name>` (`craft t <name>`).
- **Inline-Skripte:** Übergib `--script <file.go> [args...]`, um eine eigenständige Go-Datei in einem isolierten, gecachten Modul auszuführen.

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]` (Alias: `craft t`)
Führt benutzerdefinierte Tasks aus, die unter `commands:` in `.craft.yaml` deklariert sind.

- `craft task` / `craft t`: Listet alle verfügbaren Tasks auf.
- `craft task <name> [args...]`: Führt den passenden Task aus (einschließlich verschachtelter Gruppen wie `craft t migrate db --force`) und leitet alle nachfolgenden Argumente und Flags wortwörtlich an `{ARGS}` weiter. Fällt niemals auf einen Projekt-Build zurück.
- `-g, --project <name>`: Führt einen Task eines global registrierten Projekts aus (funktioniert aus jedem Verzeichnis, auch ohne lokale `.craft.yaml`). Läuft im Wurzelverzeichnis des Zielprojekts und setzt `CRAFT_CALLER_DIR` / `{CALLER_DIR}` auf dein aktuelles Verzeichnis.
- `--path <path>`: Wählt ein konkretes registriertes Verzeichnis aus, wenn mehrere globale Projekte denselben Namen tragen (in Non-TTY-/CI-Umgebungen erforderlich).

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
Verwaltet global registrierte Craft-Projekte, die in `~/.craft/projects.yaml` gespeichert sind.

- `craft global add [name] [--force]`: Registriert das aktuelle Verzeichnis (muss `.craft.yaml` enthalten). Standardmäßig wird das `name:`-Feld aus `.craft.yaml` oder der Basisname des Verzeichnisses verwendet. Gleicher Pfad + gleicher Name ist idempotent; gleicher Pfad + anderer Name erfordert `--force`; identische Namen für unterschiedliche Pfade sind erlaubt.
- `craft global ls [name]`: Listet alle registrierten Projekte mit dem Status `ok`/`missing` auf oder zeigt alle Tasks nach Pfad gruppiert für sämtliche Projekte mit dem Namen `<name>`.
- `craft global rm [name] [--path <path>]`: Entfernt einen Registry-Eintrag, ohne Projektdateien auf der Festplatte anzutasten. Öffnet in TTYs ein interaktives Auswahlmenü, falls mehrere Projekte unter `<name>` registriert sind.
- `craft global prune`: Entfernt alle Einträge, deren Verzeichnis oder `.craft.yaml` nicht mehr existiert.

---

### `craft irun [args...]`
Überspringt die Kompilierung und führt das zuvor kompilierte Host-Binary aus `output_dir` aus. Leitet alle Argumente und Flags an das Binary weiter.

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
Startet den Hot-Reload-Watcher. Überwacht konfigurierte Dateiendungen sowie neu erstellte Unterverzeichnisse, führt `pre_build`/`post_build`-Hooks aus, kompiliert in ein temporäres Binary und startet den Prozess beim Speichern neu.

```bash
craft dev
craft dev -race -- --port 8080
```

---

## Projekt- & Abhängigkeitsverwaltung

### `craft create`
Interaktiver Scaffolding-Assistent für neue Fiber-API-, Gin-API- oder Cobra-CLI-Projekte.

### `craft init [name|fix]`
- `craft init [name]`: Analysiert `go.mod` und die Projektstruktur, um `.craft.yaml` und `.version` zu generieren.
- `craft init fix`: Hängt einen fehlenden `commands:`-Abschnitt an eine bestehende `.craft.yaml` an.

### `craft add [flags...] <packages...>`
Kapselt `go get` + `go mod tidy` mit Registry-Aliassen (`gh:`, `gl:`, `bb:`, `x:`, `in:`) und leitet native Go-Flags (`-u`, `-t`, `-v`) weiter.

### `craft remove <packages...>`
Entfernt Abhängigkeiten (`go get pkg@none` + `go mod tidy`) mit Unterstützung für Registry-Aliase.

### `craft sync`
Führt `go mod tidy`, `go mod download` und `go mod verify` aus und gibt anschließend eine Zusammenfassung hinzugefügter, entfernter und aktualisierter Module aus.

### `craft install [flags...] [packages...]` (Alias: `craft i`)
- **Lokale Installationen** (`craft install`, `craft install .`, `craft install ./cmd/api`): Wendet die Build-Einstellungen aus `.craft.yaml` (`strip_debug`, `trimpath`, `version_pkg`, `tags`, `build_flags`, `cgo_enabled`) kombiniert mit CLI-Flags an und unterstützt den `auto_install`-Wiederholungsversuch. Außerhalb eines Craft-Projekts verhält sich der Befehl identisch zu `go install`.
- **Remote-Installationen** (`craft install gh:air-verse/air`, `craft install golang.org/x/tools/gopls@v0.16.0`): Erweitert Registry-Aliase, hängt `@latest` nur an Remote-Modulpfade ohne Versionsangabe an und leakt niemals lokale `.craft.yaml`-Flags in Drittanbieter-Tools.

---

## Diagnose & Wartung

### `craft doctor`
Gibt eine Versions- und Umgebungs-Diagnosematrix nach `stderr` aus: System-`go`, Status/Pfad der gepinnten Craft-Toolchain, Versionen aus `go.mod` und `go.work` / `GOWORK`, effektive Werte für `GOTOOLCHAIN`, `GOROOT`, `GOPATH` sowie Linux-`inotify`-Limits. Meldet Konflikte (etwa wenn `go.mod` eine neuere Go-Version verlangt als `.craft.yaml` pinnt oder `GOPATH == GOROOT`) und zeigt einen Hinweis zum Tracing per `GODEBUG=toolchaintrace=1`.

### `craft check`
Führt `craft fmt`, `craft vet` und `craft test` sequenziell aus und beendet sich mit einem Exit-Code ungleich null, falls ein Schritt fehlschlägt.

### `craft clean [--go-cache] [--all]`
Entfernt `output_dir`, heruntergeladene Toolchain-Archiv-Caches sowie temporäre `craft-dev-*`-Binaries des Projekts.
- `--go-cache`: Führt zusätzlich `go clean -cache` aus.
- `--all`: Entfernt alle temporären `craft-dev-*`-Binaries über alle Projekte hinweg.

---

## Go-Toolchain-Wrapper & Versionsmanager

### Native Wrapper
Alle Wrapper laufen über die gepinnte Toolchain des Projekts (`GOTOOLCHAIN=local`) und leiten native Go-Flags weiter:
- `craft go [args...]`: Passthrough an jeden nativen `go`-Befehl (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run` usw.).
- `craft tidy [flags...]`: Führt `go mod tidy` aus.
- `craft fmt [packages/flags...]`: Führt `go fmt` aus (Standard: `./...`).
- `craft vet [packages/flags...]`: Führt `go vet` aus (Standard: `./...`).
- `craft test [packages/flags...]`: Führt `go test` aus (Standard: `./...`; streamt bei `-v`, `-json` oder `-bench` live).
- `craft gen [packages/flags...]`: Führt `go generate` aus (Standard: `./...`).

### `craft toolchain`
Verwaltet isolierte Go-Compiler unter `~/.craft/toolchains`:
- `craft toolchain`: Zeigt eine Zusammenfassung der aktiven Toolchain sowie Schnellbefehle.
- `craft toolchain install <version> [--remote] [--no-cache]`: Lädt `<version>` herunter, verifiziert SHA-256 gegen die offiziellen `go.dev`-Metadaten, prüft `go version` und installiert atomar. Erfordert eine vollständige Patch-Version (z. B. `1.25.0`).
- `craft toolchain use <version>`: Pinnt `toolchain` in `.craft.yaml` (lädt bei Bedarf herunter).
- `craft toolchain list [--remote] [--select-mode]`: Listet lokale Toolchains samt Speicherbedarf auf oder durchsucht `go.dev`-Releases interaktiv.
- `craft toolchain remove <version>`: Entfernt ein installiertes Toolchain-Verzeichnis.
- `craft toolchain clean [version]`: Löscht gecachte `.tar.gz`/`.zip`-Archive aus `~/.craft/cache/archives`.
