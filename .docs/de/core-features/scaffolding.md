# Projekt-Scaffolding & Initialisierung

Craft bietet zwei Wege, `.craft.yaml` einzurichten: ein neues Projekt aus eingebetteten Templates zu generieren (`craft create`) oder eine bestehende Go-Codebasis einzubinden (`craft init`).

---

## Ein neues Projekt erstellen (`craft create`)

Starte den interaktiven Assistenten:

```bash
craft create
```

Craft fragt nacheinander Folgendes ab:
1. **Projekttyp**:
   - **REST API Server** — Fiber- oder Gin-Starter mit Routing und Konfiguration
   - **CLI Tool** — Cobra-CLI-Starter mit Root- und Subcommand-Boilerplate
2. **Modul- / Projektname** (z. B. `my-api`)
3. **Ausgabeverzeichnis** (Standard: `./<project-name>`)

Craft rendert die eingebetteten Templates, führt `go mod init` sowie `go mod tidy` aus und erzeugt eine auf das neue Verzeichnis zugeschnittene `.craft.yaml`. Mit `Ctrl+C` lässt sich der Vorgang an jedem Prompt sauber abbrechen.

---

## Ein bestehendes Projekt einbinden (`craft init`)

Führe `craft init` im Wurzelverzeichnis eines bestehenden Go-Projekts aus:

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

Was `craft init` im Einzelnen tut:
1. Ermittelt den Projektnamen aus der `module`-Zeile in `go.mod` (oder fällt auf den Basisnamen des aktuellen Verzeichnisses zurück).
2. Sucht nach `main.go` im Wurzelverzeichnis oder nach `cmd/<name>/main.go`, um `entry_point` festzulegen (`.` oder `./cmd/<name>`).
3. Erkennt deine lokale Go-Version (ohne etwaige `GOEXPERIMENT`-Suffixe wie `-X:nodwarf5`) und trägt `toolchain` ein.
4. Schreibt `.craft.yaml` sowie eine Standard-`.version`-Datei (`0.1.0`), falls noch keine existiert.

### Bestehende Konfiguration reparieren (`craft init fix`)

Fehlt einer älteren `.craft.yaml` ein `commands:`-Abschnitt, kannst du sicher einen Starter-Block anhängen, ohne vorhandene Einstellungen oder Kommentare zu überschreiben:

```bash
craft init fix
```
