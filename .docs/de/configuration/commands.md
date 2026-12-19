---
deprecated: true
---

> [!WARNING]
> **Veraltetes Dokument**
> Der Inhalt dieses Dokuments wurde stark erweitert und in einen einheitlichen Leitfaden überführt.
> Aktuelle und vollständige Informationen findest du im [Task-Runner-Leitfaden](#core-features/task-runner).

# Konfiguration von Commands & Task Runner

Der Block `commands` in `.craft.yaml` zählt zu den leistungsfähigsten Funktionen von Craft. Er fungiert als integrierter, plattformübergreifender Task Runner (ähnlich `Make`, `npm scripts` oder `Just`), der tief in deinen Build-Lebenszyklus eingebunden ist.

Er unterstützt sequenzielle Arrays, betriebssystemspezifische Ziele und dynamische Befehlsreferenzierung.

---

## 1. Mehrere Befehle ausführen (sequenziell)

Du kannst beliebige Folgen von Shell-Befehlen im `commands`-Block als Liste (Array) definieren. Sie werden nacheinander ausgeführt.

```yaml
commands:
  lint:
    - "echo 'Running golangci-lint...'"
    - "golangci-lint run ./..."
```

**Verwendung:**

```bash
$ craft task lint
```

> [!TIP]
> Schlägt ein Schritt in der Sequenz fehl (Exit-Code ungleich null), bricht der Task Runner die verbleibenden Schritte sofort ab.

---

## 2. Betriebssystemspezifische Befehle

Häufig unterscheiden sich Befehle zwischen Windows und Unix-basierten Systemen. Craft unterstützt betriebssystemspezifische Zuordnungen direkt in deinen Tasks.

Trifft Craft statt auf ein Array auf ein Objekt, wählt es den Befehl automatisch anhand des aktuellen Betriebssystems aus (`windows`, `linux`, `macos` oder `default`).

```yaml
commands:
  open-api:
    windows: "swag.exe init --parseDependency --parseInternal"
    macos: "swag init --parseDependency --parseInternal"
    linux: "swag init --parseDependency --parseInternal"
    default: "swag init"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"
```

---

## 3. Befehlsreferenzierung & Komposition

Durch die Zusammensetzung kleinerer Befehle zu größeren Abläufen reduzierst du Duplikate in deiner `.craft.yaml` erheblich. Stellst du einem Befehlsstring ein `$` voran, löst Craft den referenzierten Befehlsblock dynamisch auf und führt ihn aus.

```yaml
commands:
  # Atomic commands
  lint: "golangci-lint run ./..."
  test: "go test -v ./..."
  build-ui: "npm run build"

  # Composite command using the '$' operator
  ci-pipeline:
    - "$lint"
    - "$test"
    - "$build-ui"
    - "echo 'CI pipeline completed successfully!'"
```

Das verhält sich genau wie der Aufruf von `craft task lint`, `craft task test` usw., hält deine Konfiguration aber DRY (Don't Repeat Yourself).

---

## 4. Build-Lifecycle-Hooks (Pre- & Post-Build)

Über den dedizierten `scripts`-Block in `.craft.yaml` kannst du dich direkt in die Build-Pipeline einklinken. Unterstützt werden die Lifecycle-Hooks `pre_build`, `post_build`, `pre_run` und `post_run`. Alle Hooks unterstützen nativ sämtliche Makro- und OS-spezifischen Features des `commands`-Blocks.

```yaml
scripts:
  pre_build:
    - "$open-api"
    - "echo 'Code generation completed.'"
  post_build:
    - "echo 'Build completed successfully!'"
  pre_run:
    - "echo 'Starting dev server...'"
```

### Ausführungsreihenfolge:

1. **Abhängigkeitsauflösung**: Craft installiert `toolchain` und führt `go mod tidy` aus.
2. **`pre_build`-Hook**: Deine Pre-Build-Skripte laufen (z. B. Codegenerierung, Proto-Kompilierung).
3. **Kompilierung**: Der Go-Compiler kompiliert dein Binary.
4. **Minifizierung**: Craft minifiziert deine HTML-/JS-/CSS-Assets.
5. **`post_build`-Hook**: Deine Post-Build-Skripte laufen (z. B. Archivierung, Upload).

---

## 5. Makros & Variableninterpolation

In `.craft.yaml` definierte Befehle greifen automatisch auf die integrierte Makro-Engine zu. Statt sich auf fehleranfällige Bash-Umgebungsvariablen zu verlassen, ersetzt Craft Platzhalter der Form `{MACRO}` vor der Ausführung direkt in deinen Befehlsstrings.

### Eingebaute Makros

- `{OS}` - Das Zielbetriebssystem (z. B. `linux`, `windows`).
- `{ARCH}` - Die Zielarchitektur (z. B. `amd64`, `arm64`).
- `{SRC_DIR}` - Das in der Konfiguration definierte Einstiegsverzeichnis.
- `{OUT_DIR}` - Das in der Konfiguration definierte Ausgabeverzeichnis.
- `{APP_NAME}` - Der Basisname deiner Anwendung.
- `{WORKSPACE_ROOT}` - Das Wurzelverzeichnis deines Projekts.
- `{TIMESTAMP}` - Aktueller Zeitstempel im Format `YYYYMMDD_HHMM`.
- `{GIT_COMMIT}` - Der aktuelle Git-Commit-Hash.
- `{ARGS}` - Alle zusätzlich über die CLI übergebenen Argumente.

### Dynamischer Binary-Pfad (`{APP_BIN_PATH}`)

Craft kennt den exakten Pfad deines kompilierten Binaries. Mit dem Makro `{APP_BIN_PATH}` referenzierst du die erzeugte ausführbare Datei ohne hartcodierte Pfade.

Modifikatoren:

- `{APP_BIN_PATH:NOBUILD}`: Gibt den Pfad zurück, weist Craft jedoch an, vor dem Task **keine** automatische Kompilierung auszulösen.
- `{APP_BIN_PATH:linux/amd64}`: Liefert den Binary-Pfad für eine bestimmte Zielplattform.

### Benutzerdefinierte Variablen (`envs`)

Unter `commands.envs` kannst du eigene Variablen definieren. Craft verarbeitet sie auf zwei Wegen gleichzeitig:

1. **Als Makros:** Du kannst sie über `{KEY}` direkt in deinen Befehlen verwenden.
2. **Als Shell-Umgebungsvariablen:** Craft injiziert sie direkt in den gestarteten OS-Prozess. Deine Shell-Skripte oder Node-/Go-Anwendungen können sie daher über `$KEY` (Linux/macOS) bzw. `%KEY%` (Windows) auslesen.

```yaml
commands:
  envs:
    DB_USER: "admin"
    DB_HOST: "localhost:5432"

  migrate:
    db: "echo Migrating DB on {OS} for {DB_USER} at {DB_HOST}"
```

## 6. Hintergrund-Tasks im Watch-Modus

Wenn du `craft dev` verwendest, löst der Task Runner deine Hooks bei jedem Hot-Reload-Zyklus automatisch aus:

1. Bei einer Dateiänderung läuft `pre_build`.
2. Das Binary wird neu kompiliert.
3. `post_build` läuft.
4. Der Server startet neu.

Das eignet sich ideal für die Kompilierung von TailwindCSS während der Entwicklung:

```yaml
scripts:
  pre_build:
    - "npx tailwindcss -i ./src/input.css -o ./assets/output.css"
```

---

## 7. Tasks ausführen

Führe benutzerdefinierte Tasks mit `craft task` (oder dem Kurzalias `craft t`) aus:

```bash
$ craft task lint
$ craft t migrate db --force
```

Um ein Argument, das mit einem Task-Namen übereinstimmt, über `craft run` direkt an dein Go-Binary zu übergeben, trenne es mit `--`:

```bash
# Executes the custom YAML task
$ craft task setup

# Compiles the project and passes "setup" to the Go binary
$ craft run -- setup
```

### Plattformübergreifende Shell-Ausführung

Unter der Haube leitet Craft Befehle an die native Shell des Host-Betriebssystems weiter (`cmd.exe /C` unter Windows, `/bin/sh -c` unter Unix/macOS). Dadurch funktionieren native Operatoren wie `&&`, `||` und Ausgabeumleitungen wie `>` direkt in deinen `.craft.yaml`-Strings.
