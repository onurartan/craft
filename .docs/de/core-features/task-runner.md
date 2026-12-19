# Task Runner & Globale Tasks

Craft bringt einen plattformübergreifenden Task Runner mit, der unter `commands:` in `.craft.yaml` konfiguriert wird. Tasks ersetzen Ad-hoc-Makefiles und Shell-Skripte durch eine einheitliche Syntax unter Linux, macOS und Windows — und lassen sich lokal oder über `craft global` aus jedem Verzeichnis heraus aufrufen.

---

## 1. Tasks definieren

Deklariere Tasks unter `commands:` in `.craft.yaml`. Craft unterstützt vier Task-Formate:

```yaml
commands:
  # 1. Single shell command
  seed: "go run ./cmd/seed"

  # 2. Sequential steps (aborts immediately on first non-zero exit)
  ci:
    - "go fmt ./..."
    - "go vet ./..."
    - "go test -race ./..."

  # 3. OS-specific command map (keys: windows, linux, darwin/macos, default)
  purge:
    windows: "del /Q /S bin\\*"
    darwin: "rm -rf bin/*"
    linux: "rm -rf bin/*"
    default: "rm -rf bin/*"

  # 4. Nested task groups
  migrate:
    db: "goose -dir ./migrations up {ARGS}"
    status: "goose -dir ./migrations status"
```

---

## 2. Tasks ausführen (`craft task` / `craft t`)

Nutze `craft task` oder den Kurzalias `craft t`:

```bash
# List all tasks defined in .craft.yaml
craft task

# Run a top-level task
craft task seed
craft t seed

# Run a nested task and forward flags verbatim
craft task migrate db --force
craft t migrate db --force
```

### Trennung von `craft run` und eingebauten Befehlen
- `craft task` führt **ausschließlich** unter `commands:` deklarierte Tasks aus. Unbekannte Task-Namen schlagen sofort mit einem Exit-Code ungleich null fehl und lösen niemals einen Go-Build aus.
- `craft run` kompiliert und startet dein Go-Binary. Führst du versehentlich `craft run <task-name>` aus und `<task-name>` entspricht einem Eintrag unter `commands:`, lehnt Craft den Aufruf ab und verweist auf `craft task <name>` (`craft t <name>`). Um ein gleichnamiges Argument direkt an dein Go-Binary zu übergeben, trenne es mit `--` ab (`craft run -- migrate`).
- Alle Flags nach dem Task-Namen (z. B. `--force`, `--port 8080`, `-v`) werden unverändert an den Task weitergereicht.

---

## 3. Task-Komposition (`$`)

Stelle einem Schritt `$` voran, um einen anderen Task wiederzuverwenden (einschließlich verschachtelter Tasks mit Leerzeichen). Zyklische oder zu tiefe Ketten werden ab Tiefe 4 abgelehnt.

```yaml
commands:
  lint: "golangci-lint run ./..."
  test: "craft test -race ./..."
  migrate:
    db: "goose up"

  verify:
    - "$lint"
    - "$test"
    - "$migrate db"
```

---

## 4. Umgebungsvariablen (`commands.envs`)

Deklariere gemeinsame Task-Umgebungsvariablen unter `commands.envs`. Sie werden sowohl in die OS-Umgebung jedes Tasks injiziert **als auch** als `{VAR_NAME}`-Makros bereitgestellt:

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. Makros

Craft expandiert `{MACRO}`-Platzhalter, bevor der Befehlsstring an die Host-Shell (`sh -c` unter Unix, `cmd /C` unter Windows) übergeben wird. Benutzerdefinierte Variablen in `commands.envs` haben Vorrang vor eingebauten Makros.

| Makro | Wert |
| :--- | :--- |
| `{OS}` | Host-`runtime.GOOS` (`linux`, `darwin`, `windows`) |
| `{ARCH}` | Host-`runtime.GOARCH` (`amd64`, `arm64` usw.) |
| `{SRC_DIR}` | Projekt-`entry_point` |
| `{OUT_DIR}` | Projekt-`output_dir` |
| `{APP_NAME}` | Projekt-`name` |
| `{WORKSPACE_ROOT}` | Wurzelverzeichnis des Zielprojekts (mit Schrägstrichen `/`) |
| `{CALLER_DIR}` | Verzeichnis, in dem der Benutzer `craft task` aufgerufen hat (auch als `CRAFT_CALLER_DIR` exportiert) |
| `{TIMESTAMP}` | Aktueller Zeitstempel (`YYYYMMDD_HHMM`) |
| `{GIT_COMMIT}` | Kurzer `HEAD`-Commit-Hash des Zielprojekts (wird nur bei tatsächlicher Verwendung ausgewertet) |
| `{ARGS}` | Argumente/Flags nach dem Task-Namen, wortwörtlich |

> [!NOTE]
> - Bei einzeiligen String-Tasks werden CLI-Argumente automatisch an das Befehlsende angehängt, falls `{ARGS}` nicht angegeben ist.
> - Bei zusammengesetzten Schritt-Arrays werden CLI-Argumente nur an Schritte weitergereicht, die `{ARGS}` explizit enthalten.
> - Werte in `{ARGS}` werden **niemals** automatisch in absolute Pfade umgeschrieben, sodass Flags und URLs unverändert bleiben.

### Makro `{APP_BIN_PATH}`
Löst den Pfad des Projekt-Binaries betriebssystemübergreifend sauber auf:
- `{APP_BIN_PATH}` — Kompiliert zuerst das aktuelle Ziel und ersetzt anschließend den Binary-Pfad.
- `{APP_BIN_PATH:NOBUILD}` — Ersetzt den Binary-Pfad, ohne einen Build auszulösen.
- `{APP_BIN_PATH:linux/amd64}` oder `{APP_BIN_PATH:NOBUILD:windows/amd64}` — Löst eine spezifische Zielplattform auf.

---

## 6. Globale Tasks (`craft global` & `craft task -g`)

Registriere ein Craft-Projekt einmalig, um seine Tasks aus **jedem beliebigen Verzeichnis** heraus auszuführen — auch aus Verzeichnissen ohne `.craft.yaml`. Die eigene `.craft.yaml` des Zielprojekts bleibt dabei stets die einzige Single Source of Truth; Craft cached oder dupliziert keine Task-Definitionen.

### Projekte registrieren und verwalten

```bash
# Run from inside a Craft project directory (must contain .craft.yaml)
craft global add                  # Uses .craft.yaml 'name:' or folder basename
craft global add my-tools         # Register under an explicit alias
craft global add my-tools --force # Rename an already registered directory

# List all registered projects with ok/missing status
craft global ls

# Inspect tasks for all registered projects matching a name
craft global ls my-tools

# Unregister without touching files on disk
craft global rm my-tools
craft global rm --path /path/to/project

# Remove all missing/deleted entries at once
craft global prune
```

Registry-Metadaten werden in `~/.craft/projects.yaml` gespeichert (versioniertes Listenschema, atomar geschrieben).

### Globale Tasks ausführen

Übergib `-g` / `--project` (und optional `--path`) **vor** dem Task-Namen:

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### Garantien für den Ausführungskontext
Beim Ausführen von `craft task -g <project> <task>` gilt:
1. **Arbeitsverzeichnis (`cmd.Dir`)** ist immer das **Wurzelverzeichnis des Zielprojekts**, sodass relative Skripte, Virtualenvs (`uv`) und `.env`-Dateien zuverlässig aufgelöst werden.
2. **`CRAFT_CALLER_DIR`** (sowie `{CALLER_DIR}`) zeigt auf das Verzeichnis, aus dem Craft aufgerufen wurde, damit Skripte bei Bedarf explizit auf Dateien relativ zum Aufrufer zugreifen können.
3. **Toolchain & Envs** stammen strikt aus der `.craft.yaml` des **Zielprojekts**, nicht aus dem Verzeichnis des Aufrufers.
4. **Doppelte Projektnamen**:
   - In einem interaktiven Terminal (TTY) öffnet Craft ein Tastatur-Auswahlmenü (`↑`/`↓` oder `j`/`k`, `Enter` zum Auswählen, `Esc`/`Ctrl+C` zum Abbrechen) mit Pfad und `ok`/`missing`-Status jedes Projekts.
   - In Non-TTY-Umgebungen (Pipes, CI, `< /dev/null`) blockiert Craft niemals wartend auf Eingaben, sondern gibt alle Kandidatenpfade aus und bricht mit einem Exit-Code ungleich null samt `--path`-Hinweis ab.

---

## 7. Build- & Run-Lifecycle-Hooks (`scripts`)

Klinke Tasks über den `scripts:`-Block in `craft build`, `craft run`, `craft irun` und `craft dev` ein:

```yaml
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Artifacts ready in {OUT_DIR}'"
  pre_run:
    - "echo 'Starting {APP_NAME}'"
  post_run:
    - "echo 'Stopped {APP_NAME}'"
```

**Ausführungsreihenfolge bei `craft build`:**
1. `pre_build`
2. Asset-Minifizierung (sofern `minify.enabled: true`)
3. Kompilierung (mit `auto_install`-Wiederholung, falls aktiviert)
4. `post_build` (läuft nur, wenn alle Ziele erfolgreich kompiliert wurden)

In `craft dev` laufen `pre_build` und `post_build` ebenfalls in jedem Reload-Zyklus.
