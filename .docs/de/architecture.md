# Architekturüberblick

Craft ist eine einzelne Go-CLI-Binärdatei, die die native `go`-Toolchain kapselt, statt sie zu ersetzen. Das gesamte Projektverhalten ergibt sich aus `.craft.yaml`, zusammengeführt mit optionalen Profilen und CLI-Flags, und mündet in isolierten Go-Subprozessen.

---

## Übergeordneter Ausführungsfluss

```mermaid
graph TD
    A[CLI-Aufruf] --> B[Cobra-Router & Extraktor für native Go-Flags]
    B --> C[.craft.yaml + Profil + CLI-Overrides laden]
    C --> D[Toolchain-Resolver]
    D --> D1["go.work / go.mod validieren"]
    D --> D2["Isolierte Umgebung aufbauen (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{Befehls-Engine}

    E -->|craft build| F[Paralleler Multi-Target-Builder]
    E -->|craft run| G[Run-Engine + Artefakt-Isolation]
    E -->|craft dev| H[fsnotify-Watcher + Debouncer]
    E -->|craft task / global| I[Task Runner + Globale Registry]
    E -->|craft go / test / install| J[Go-Toolchain-Wrapper]
```

---

## Konfigurationspriorität

Beim Ausführen eines Build-Befehls werden Einstellungen in einer strikten Rangfolge zusammengeführt, sodass CI-Pipelines lokale Vorgaben überschreiben können, ohne `.craft.yaml` zu ändern:

1. **CLI-Flags** (höchste Priorität, z. B. `--out dist`, `-buildvcs=false`, `-- -v`)
2. **Build-Profil** (`craft build -P release`)
3. **Projekt-`.craft.yaml`**
4. **Eingebaute Defaults** (niedrigste Priorität)

---

## Zentrale Subsysteme

### 1. Toolchain-Resolver & Isolation (`toolchain.go`)
Jeder von Craft gestartete `go`-Subprozess durchläuft einen zentralen Resolver (`ResolveToolchain`):
- Normalisiert gepinnte Versionen (erfordert explizite Patch-Versionen wie `go1.25.0`).
- Prüft `go.work` (sofern nicht `GOWORK=off`) sowie die nächste `go.mod` ausgehend von `entry_point`; bricht sofort ab, wenn eine der beiden Dateien eine neuere Go-Version verlangt als in `.craft.yaml` gepinnt.
- Lädt fehlende Toolchains unter versionsspezifischen, plattformübergreifenden File-Locks (`flock` unter Unix, `LockFileEx` unter Windows) herunter, verifiziert offizielle `go.dev`-SHA-256-Prüfsummen, entpackt sicher auf demselben Dateisystem, prüft `go version` in einem leeren temporären Verzeichnis mit `GOTOOLCHAIN=local`, schreibt eine Abschlussmarkierung und verschiebt das Ergebnis atomar nach `~/.craft/toolchains/<version>`.
- Ruft `<toolchainDir>/bin/go` direkt auf, mit `GOTOOLCHAIN=local`, `GOROOT` und `<toolchainDir>/bin` am Anfang von `PATH`.

### 2. Builder-Engine (`builder.go`)
- Löst `platforms`- oder `build_all`-Ziele auf und kompiliert sie parallel in deterministischer Reihenfolge.
- Führt Craft-Defaults (`-trimpath`, `-s -w`, `-X`-Versionsinjektion, `tags`) mit `build_flags` und nativen CLI-`go build`-Flags zusammen (behält Pattern-bezogene `-ldflags` wie `all=-N` bei, platziert `-C` an erster Stelle und aktiviert `CGO_ENABLED=1` für `-race`/`-msan`/`-asan`).
- Vergleicht bei `craft run` die effektiven Go-Build-Flags mit `craft build`: Identische Flags verwenden `./bin/<app>` wieder, während abweichende Flags (wie `-race`) das Binary unter `./.craft/bin/<app>` isolieren, sodass Produktions-Binaries nie überschrieben werden.
- Führt bei `auto_install: true` und Kompilierungsfehlern durch fehlende Module oder `go.sum`-Einträge einmalig `go mod tidy` aus und wiederholt den Build.

### 3. Task Runner & Globale Registry (`task_runner.go`, `global.go`)
- Führt unter `commands:` deklarierte Tasks über `craft task` (Alias `craft t`) aus und unterstützt Strings, sequenzielle Arrays, verschachtelte Task-Gruppen, OS-Maps, `$`-Task-Referenzen (tiefenbegrenzt auf 4), Makros (`{OS}`, `{ARCH}`, `{WORKSPACE_ROOT}`, `{CALLER_DIR}`, `{APP_BIN_PATH}`, `{ARGS}`) sowie `commands.envs`.
- `craft global` verwaltet `~/.craft/projects.yaml` (ein versioniertes Listenschema, atomar über eine temporäre Datei + `os.Rename` geschrieben), damit `craft task -g <project>` Tasks aus jedem Verzeichnis heraus ausführen kann. Die `.craft.yaml` des Zielprojekts bleibt die einzige Single Source of Truth; Tasks laufen mit `cmd.Dir` auf dem Wurzelverzeichnis des Zielprojekts und `CRAFT_CALLER_DIR` auf dem Arbeitsverzeichnis des Aufrufers.

### 4. Hot-Reload-Watcher (`watcher.go`)
- Verwendet `fsnotify` mit rekursiver Verzeichnissuche (`filepath.WalkDir`) und dynamischer Überwachung neu angelegter Unterverzeichnisse.
- Entprellt schnelle Speicherfolgen aus IDEs (`delay_ms`, Standard 500 ms), löst `pre_build`- und `post_build`-Hooks aus, kompiliert in eine temporäre Datei des Betriebssystems und bereinigt den laufenden Kindprozess sowie das temporäre Binary bei einem Rebuild oder bei `SIGINT`/`SIGTERM`.

### 5. Asset-Minifier & Inline-Skripte (`minifier.go`, `tools.go`)
- **Minifier**: Komprimiert konfigurierte Web-Assets mit `tdewolff/minify/v2` in `<dir>_min` und streamt nicht minifizierbare Dateien per `io.Copy`, damit der RAM-Verbrauch konstant bleibt.
- **Inline-Skripte**: `craft run --script <file.go>` cached ein isoliertes Modul pro normalisiertem Pfad und SHA-256-Inhalts-Hash unter `~/.craft/script-cache/`, führt `go mod tidy` nur bei Inhaltsänderungen aus und bereinigt passiv Caches, die älter als 24 Stunden sind.

---

## Ausgabestream-Vertrag

Craft trennt Diagnoseausgaben sauber von der Programmausgabe, sodass sich Befehle sicher in Pipes und Skripten verketten lassen:
- **Craft-Statusmeldungen, Warnungen, Fehler sowie Ausgaben von `craft run`, `craft global` und `craft doctor`** werden nach `stderr` geschrieben (unter Berücksichtigung von TTY-Erkennung und `NO_COLOR`).
- **Ausgaben von Anwendungen und Tasks** fließen unverändert an `stdout` bzw. `stderr`.
