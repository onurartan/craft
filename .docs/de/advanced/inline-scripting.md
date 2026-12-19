# Inline-Go-Scripting

Führe eigenständige `.go`-Dateien mit externen Imports direkt aus — ganz ohne lokale `go.mod` oder Projekt-Setup:

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

Alle Argumente nach dem Skript-Dateinamen werden direkt an das Go-Programm weitergereicht.

---

## Funktionsweise von Caching & Ausführung

Craft isoliert jedes Skript in einem deterministischen Cache-Verzeichnis, sodass wiederholte Ausführungen die Abhängigkeitsauflösung überspringen und sofort starten:

1. Berechnet eine **Cache-ID** aus dem SHA-256-Hash des normalisierten absoluten Skriptpfads und legt das isolierte Modul unter `~/.craft/script-cache/<cache-id>/` ab.
2. Berechnet einen **Inhalts-Hash** (SHA-256 des Dateiinhalts) und vergleicht ihn mit `.craft-content-hash`:
   - **Cache-Hit (unveränderte Datei):** Überspringt `go mod tidy` und führt `go run <script.go> [args...]` unmittelbar aus.
   - **Cache-Miss (erster Lauf oder geänderte Datei):** Kopiert das Skript in das Cache-Verzeichnis, initialisiert bei Bedarf `go.mod` (`craft-inline`), führt `go mod tidy` zum Auflösen und Herunterladen importierter Pakete aus, aktualisiert `.craft-content-hash` und startet das Skript.
3. Aktualisiert den Änderungszeitstempel des Cache-Verzeichnisses und stößt eine passive Hintergrund-Garbage-Collection an, die inaktive Skript-Caches entfernt, die älter als **24 Stunden** sind.

Befindet sich im aktuellen Arbeitsverzeichnis eine `.craft.yaml` mit konfigurierter `toolchain`, wird das Skript über diese gepinnte Go-Toolchain (`GOTOOLCHAIN=local`) ausgeführt.

---

## Beispielskript

```go
package main

import (
	"fmt"
	"os"

	"github.com/pterm/pterm"
)

func main() {
	pterm.Success.Printf("Arguments: %v\n", os.Args[1:])
	fmt.Println("Executed from isolated cached module.")
}
```

Ausführen mit:

```bash
craft run --script example/script.go --hello world
```

Beim ersten Lauf lädt Craft `github.com/pterm/pterm` in den isolierten Cache des Skripts herunter und führt die Datei aus. Bei nachfolgenden Läufen ohne Änderungen startet das Skript sofort aus dem Cache.
