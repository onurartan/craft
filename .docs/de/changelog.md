# Changelog

Alle wesentlichen Änderungen an **Craft** werden hier dokumentiert. Craft folgt [Semantic Versioning](https://semver.org/).

---

## v1.0.0 — Stabiles Release

Craft verlässt offiziell die Beta-Phase (`v1.0.0-beta` / `v1.0.1-beta`) und erscheint als erstes produktionsreifes, stabiles Release. Diese Version beseitigt zentrale architektonische Mehrdeutigkeiten bei der Task-Ausführung, bietet volle Kompatibilität mit nativen `go`-Flags und -Befehlen und behebt Performance-, Nebenläufigkeits- und Zuverlässigkeitsengpässe in Toolchain, Watcher und Minifier.

### Breaking Changes

* **Klare Trennung zwischen `craft run` und `craft task` (`craft t`)**:
  * **`craft run [go-build-flags...] [-- app-args...]`** kompiliert und startet ab sofort ausschließlich dein Go-Projekt (sowie Inline-Skripte über `craft run --script <file.go>`).
  * **`craft task <name> [args...]`** (Kurzalias **`craft t`**) führt ab sofort ausschließlich benutzerdefinierte Tasks aus, die unter `commands:` in `.craft.yaml` deklariert sind. Der Aufruf von `craft task` / `craft t` ohne Argumente listet alle verfügbaren Tasks auf; unbekannte Tasks beenden sich mit einem Exit-Code ungleich null, ohne einen Build auszulösen.
  * Der Aufruf `craft run <task>`, wenn `<task>` einem Eintrag unter `commands:` entspricht (und nicht nach `--` maskiert wurde), führt den Task nicht mehr aus — stattdessen wird `error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` auf `stderr` ausgegeben und der Prozess mit einem Exit-Code ungleich null beendet. Nutze `craft run -- <arg>`, um ein gleichnamiges Argument direkt an dein Go-Binary zu übergeben.
  * Veraltete Top-Level-Aliase für benutzerdefinierte Tasks (`craft <custom-task>`) wurden entfernt, um den CLI-Namespace von Craft sauber und kollisionsfrei zu halten.

### `craft run`-Ausgabe & Artefakt-Sicherheit

* **Minimale Ausgabe im Cargo-Stil**: Das Banner sowie die Zeilen `INFO Orchestrating...` und `# Spawning Process:` wurden aus `craft run` entfernt. Statuszeilen (`Building`, `Finished`, `Running`) werden sauber mit projektrelativen Pfaden (`./bin/<app>` oder `./.craft/bin/<app>`) sowie voller `NO_COLOR`- und TTY-Unterstützung nach `stderr` geschrieben, sodass `stdout` deiner Anwendung unberührt bleibt.
* **Automatische Artefakt-Isolation**: `craft run` vergleicht seine effektiven Go-Build-Flags mit denen von `craft build`. Bei identischen Flags wird `./bin/<app-name>` wiederverwendet; weichen laufzeitspezifische Flags ab (wie `-race` oder `-gcflags`), schreibt Craft nach `./.craft/bin/<app-name>`, damit Produktionsartefakte in `./bin/` niemals durch Debug- oder Race-Binaries überschrieben werden.

### Globale Projekttasks (`craft global` & `craft task -g`)

* **Globale Projekt-Registry (`~/.craft/projects.yaml`)**: Verwalte registrierte Craft-Projekte aus jedem Verzeichnis heraus über `craft global add [name] [--force]`, `craft global ls [name]`, `craft global rm [name] [--path <path>]` und `craft global prune`. Verwendet ein versioniertes Listenschema mit atomaren Schreibvorgängen, Symlink-bewusster Pfad-Deduplizierung und Unterstützung für mehrere Projekte mit demselben Namen.
* **Tasks aus jedem Verzeichnis ausführen**: Führe Tasks eines registrierten Projekts über `craft task -g <name> <task> [args...]` (oder `craft t --project <name> [--path <path>] ...`) aus, ohne dass eine lokale `.craft.yaml` erforderlich ist. Befehle laufen mit `cmd.Dir` auf dem Ziel-Projektwurzelverzeichnis, exportieren `CRAFT_CALLER_DIR` / `{CALLER_DIR}` und nutzen die gepinnte Toolchain des Zielprojekts. Bei doppelten Projektnamen öffnet Craft in TTY-Terminals ein interaktives Auswahlmenü oder bricht in Non-TTY-/CI-Umgebungen mit Kandidatenpfaden und `--path`-Hinweisen ab.

### Toolchain-Isolation & Sicherheitshärtung

* **Strikte Subprozess-Isolation**: Jeder von Craft gestartete `go`-Subprozess läuft nun über einen zentralen Environment-Builder, der das gepinnte `<toolchainDir>/bin/go` direkt aufruft, `GOTOOLCHAIN=local` erzwingt, `GOROOT` überschreibt, `<toolchainDir>/bin` vor `PATH` setzt und warnt, falls `GOPATH == GOROOT`.
* **Offizielle SHA-256-Verifizierung & sicheres Entpacken**: Downloads prüfen vor dem Entpacken die offiziellen SHA-256-Prüfsummen von `go.dev`. Das Entpacken von `tar.gz` und `zip` entfernt das führende `go/`-Verzeichnis, erhält Unix-Ausführungsrechte (`+x`) und lehnt Pfad-Traversal (`..`), absolute Pfade, Windows-Laufwerkspfade, Hardlinks sowie direkte oder verkettete Symlink-Ausbrüche ab.
* **Plattformübergreifendes Locking & atomare Installationen**: Parallele Downloads derselben Version werden über versionsspezifische File-Locks (`flock` unter Unix, `LockFileEx` unter Windows) mit Double-Check-Locking, Staging auf demselben Dateisystem, isolierter `go version`-Prüfung in einem leeren temporären Verzeichnis, einer `.craft-toolchain-ok`-Abschlussmarkierung und atomarem `os.Rename` serialisiert.
* **Versionsvalidierung & `go.mod`/`go.work`-Prüfungen**: Erzwingt explizite Patch-Versionen (z. B. `go1.25.0`), prüft `go.work` (sofern nicht `GOWORK=off`) sowie die nächste `go.mod` ab `entry_point` und bricht mit einer klaren Fehlermeldung ab, wenn eine der Dateien eine neuere Go-Version verlangt als in `.craft.yaml` gepinnt.
* **Erweiterte `craft doctor`-Matrix**: Zeigt `System Go`, `Craft Toolchain`, `go.mod`, `go.work`, effektive Werte für `GOTOOLCHAIN`/`GOROOT`/`GOPATH`, Abweichungswarnungen sowie Hinweise zum Tracing per `GODEBUG=toolchaintrace=1`.

### Volle native Go-Kompatibilität

* **Native `go build`-Flags überall**: `craft build`, `craft dev` und Standard-`craft`-Builds akzeptieren Standard-`go build`-Flags nun direkt auf der Kommandozeile (einschließlich `-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw` und `-C`).
* **Pass-Through mit `--` & Entry-Override**: Übergib beliebige weitere Go-Flags — auch einbuchstabige Flags, die sich mit Craft-Kurzoptionen überschneiden wie `-v`, `-n`, `-p` oder `-o` — über `craft build -- <go flags...>`. Ein Einstiegspunkt lässt sich ebenfalls direkt übergeben (`craft build ./cmd/api`).
* **Intelligentes Flag-Merging**: Benutzerdefinierte `-ldflags` und `-tags` werden sauber mit den Craft-Defaults (z. B. `-s -w` und Versionsinjektion) zusammengeführt; Pattern-bezogene `-ldflags` (wie `all=-N`) bleiben unverändert erhalten, `-C` wird wie von Go verlangt an erster Stelle platziert und `-race`/`-msan`/`-asan` aktivieren automatisch `CGO_ENABLED=1`.
* **Persistente `build_flags` in `.craft.yaml`**: Deklariere globale oder profilspezifische `build_flags` (sowie profilspezifische `tags`) direkt in `.craft.yaml`.
* **Neues `craft go [args...]`-Passthrough**: Führe beliebige native `go`-Unterbefehle (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run` usw.) direkt mit der gepinnten Craft-Toolchain des Projekts aus.
* **Flag-Weiterleitung in Toolchain-Wrappern**: `craft install`, `craft tidy`, `craft add`, `craft test`, `craft fmt`, `craft vet` und `craft gen` leiten native Go-Flags nun korrekt weiter, ohne sie als Paketnamen oder unbekannte Cobra-Flags fehlzuinterpretieren. `craft test` streamt die Ausgabe bei `-v`, `-json` oder `-bench` zudem live.

### Fehlerbehebungen (aus der Beta behoben)

* **Verschachtelte Tasks in `craft task`**: Fehler behoben, bei dem verschachtelte Task-Gruppen (z. B. `craft task migrate db --force`) mit `No command defined for OS` fehlschlugen, statt den Task-Baum zu durchlaufen.
* **Task-Argumente & -Flags**: Flags, die an benutzerdefinierte Tasks übergeben werden (z. B. `craft task migrate db --force`), werden nicht mehr von Cobras Flag-Parser abgelehnt.
* **Exit-Codes ungleich null & sichtbare Fehler**:
  * Stille Fehler behoben, bei denen Cobra- oder Befehlsfehler mit Status `1` abbrachen, ohne eine Fehlermeldung auszugeben.
  * `craft build` liefert nun einen Exit-Code ungleich null, sobald mindestens ein Ziel nicht kompiliert, und überspringt im Fehlerfall `post_build`-Hooks.
  * Exit-Codes von Kindprozessen werden exakt durchgereicht.
* **Funktionsfähiges `auto_install`**: `auto_install` wurde vollständig angebunden, sodass Builds und `craft dev` bei fehlenden Modulen oder `go.sum`-Einträgen automatisch `go mod tidy` ausführen und einmalig erneut versuchen.
* **Fixes im Toolchain Manager**:
  * Race Condition bei Multi-Plattform-Builds behoben, die gleichzeitig `InstallToolchain` auslösten.
  * Fehler behoben, bei dem `InstallToolchain` gecachte Archive löschte, obwohl `--no-cache` nicht gesetzt war, sowie das Entpacken gegen einen bereits gestoppten Spinner.
  * Entpacken von Archiven per Staging-Verzeichnis absturzsicher gemacht; fehlende Elternverzeichnisse, `O_TRUNC` und sichere Symlink-Behandlung in `untar` ergänzt.
  * HTTP-Timeouts für die `go.dev`-API und Archiv-Downloads ergänzt, damit hängende Verbindungen nicht endlos blockieren.
  * Groß-/Kleinschreibungs-unabhängige Ersetzung von `PATH`/`GOROOT` unter Windows korrigiert.
* **Hot-Reload (`craft dev`)-Fixes**:
  * Lifecycle-Hooks `pre_build` und `post_build` wie dokumentiert in jeden Reload-Zyklus eingebunden.
  * Neu angelegte Unterverzeichnisse werden nun dynamisch überwacht, ohne `craft dev` neu starten zu müssen.
  * Goroutine-Leaks im Debounce-Timer, Race Conditions bei Event-Dateinamen und Panics bei `0ms` Verzögerung behoben.
* **Minifier- & Error-Parser-Fixes**:
  * Vollständiges Einlesen über `os.ReadFile` in `minifier.go` durch Streaming per `io.Copy` ersetzt, um RAM-Spitzen bei großen Assets zu vermeiden; Endlosrekursion bei abschließenden Slashes in `minify.dirs` (z. B. `public/`) behoben.
  * Regex in `error_parser.go` angepasst, um Dateipfade mit Leerzeichen und Windows-Laufwerksbuchstaben zu unterstützen, hartcodiertes Entfernen von Modulpfaden beseitigt und die Regex einmalig beim Start kompiliert.
* **Inline-Script- & Scaffolding-Fixes**:
  * Potenzielle Nil-Pointer-Panics in `ExecuteInlineScript` bei fehlgeschlagener Toolchain-Validierung behoben.
  * Fehler in `craft create` behoben, bei dem `Ctrl+C`-Abbrüche ignoriert und `entry_point` aus dem falschen Arbeitsverzeichnis aufgelöst wurden.
  * Lexikografischen Go-Versionsvergleich (`go1.9` vs. `go1.21`) in `craft doctor` korrigiert.
  * Fehler in `craft irun` behoben, bei dem valide kleine Binaries unter 500 KB fälschlicherweise abgelehnt wurden.

### Performance-Verbesserungen

* **Künstliche Verzögerungen entfernt**: Hartcodierte `time.Sleep`-Pausen von `300ms–500ms` aus `RunGoCommand`, `craft clean`, `craft gen` und `craft create` entfernt.
* **Verzögerte Auswertung von `{GIT_COMMIT}`**: `task_runner` ruft `git rev-parse` nur noch auf, wenn ein Task tatsächlich `{GIT_COMMIT}` referenziert.
* **Gecachte Prüfung der System-Go-Version**: Redundante `go version`-Subprozess-Aufrufe bei jeder Toolchain-Prüfung eliminiert.
* **Schnellere Verzeichnis-Traversierung**: Scans in Watcher und Minifier von `filepath.Walk` auf `filepath.WalkDir` mit vorindizierten Lookup-Maps umgestellt.

---

## v1.0.0-beta / v1.0.1-beta

Erste öffentliche Beta-Releases mit der Craft-Build-Engine, deklarativer `.craft.yaml`-Konfiguration, isolierter Go-Toolchain-Verwaltung, Hot-Reload-Watcher, Asset-Minifier, Inline-Go-Scripting, interaktivem Projekt-Scaffolding und erster Task-Runner-Unterstützung.
