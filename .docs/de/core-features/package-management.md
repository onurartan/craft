# Paketverwaltung & Go-Wrapper

Craft kapselt Gos Modulbefehle (`go get`, `go mod`, `go install`) mit Registry-Kurzbefehlen und automatischem `go mod tidy` und nutzt dabei stets die in `.craft.yaml` gepinnte Toolchain deines Projekts.

---

## Registry-Aliase

Kurzbefehle werden in `craft add`, `craft remove` und `craft install` automatisch expandiert:

| Präfix | Expandiert zu | Beispiel |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## Abhängigkeiten hinzufügen & entfernen

### `craft add`
Führt `go get` gefolgt von `go mod tidy` aus und leitet native Go-Flags (`-u`, `-t`, `-v`) weiter:

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
Entfernt Pakete mittels `go get <pkg>@none` und führt anschließend `go mod tidy` aus:

```bash
craft remove gh:joho/godotenv
```

### Automatische Modulauflösung (`auto_install`)
Wenn in `.craft.yaml` `auto_install: true` gesetzt ist (Standard) und `craft build`, `craft run`, `craft dev` oder ein lokales `craft install` wegen eines fehlenden Moduls oder `go.sum`-Eintrags scheitert, führt Craft einmalig `go mod tidy` aus und wiederholt den Build automatisch. Für einzelne Aufrufe lässt sich das Verhalten mit `--no-auto-install` abschalten.

---

## Abhängigkeiten synchronisieren (`craft sync`)

`craft sync` führt `go mod tidy`, `go mod download` und `go mod verify` nacheinander aus und gibt anschließend eine Zusammenfassung hinzugefügter, entfernter und aktualisierter Module aus:

```bash
craft sync
```

---

## Binaries installieren (`craft install` / `craft i`)

`craft install` unterstützt sowohl lokale Projekte als auch Remote-Go-Tools und erhält native `go install`-Flags (`-p`, `-buildvcs=false`, `-ldflags`, `-tags`, `-race`, `-v`):

```bash
# Local project install (applies .craft.yaml flags such as strip_debug, trimpath, version_pkg)
craft install
craft install -ldflags="-X main.commit=abc123" .
craft install ./cmd/server

# Remote tool install (expands aliases, appends @latest when version is omitted,
# and does NOT inject local .craft.yaml flags into third-party tools)
craft install gh:air-verse/air
craft install golang.org/x/tools/gopls@v0.16.0
```

---

## Direktes Go-Passthrough (`craft go`)

Für jeden Go-Unterbefehl ohne eigenen Craft-Wrapper (`go env`, `go work`, `go list`, `go doc`, `go tool`, `go mod graph`, `go fix` usw.) nutzt du `craft go`, um ihn direkt mit der gepinnten Projekt-Toolchain auszuführen:

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
