# Hot-Reload-Entwicklung (`craft dev`)

`craft dev` überwacht deine Projektdateien, kompiliert bei Änderungen neu und startet dein Binary automatisch neu.

```bash
craft dev
craft dev -race -- --port 8080
```

Alle nativen `go build`-Flags (wie `-race`, `-buildvcs=false`, `-tags=dev`) können vor `--` angegeben werden; Anwendungsargumente folgen nach `--`.

---

## Funktionsweise

1. **Rekursive Überwachung + dynamische Unterverzeichnisse**: Scannt den Workspace mit `filepath.WalkDir` und registriert überwachte Verzeichnisse bei `fsnotify`. Legst du bei laufendem `craft dev` ein neues Paketverzeichnis an, überwacht Craft es automatisch ohne Neustart.
2. **Event-Debouncing**: Wartet `delay_ms` (Standard `500` ms) nach der letzten relevanten Dateiänderung, bevor ein Rebuild ausgelöst wird — so werden redundante Builds bei Multi-File-Speichervorgängen in IDEs vermieden.
3. **Lifecycle-Hooks**: Führt in jedem Reload-Zyklus `scripts.pre_build` vor der Kompilierung und `scripts.post_build` nach einem erfolgreichen Build aus.
4. **Temporäre Binaries**: Kompiliert in das temporäre Verzeichnis des Betriebssystems (`craft-dev-<name>-<timestamp>`), sodass dein Workspace sauber bleibt, und löscht das alte Binary bei jedem Rebuild sowie bei `SIGINT`/`SIGTERM`.
5. **Auto-Install-Wiederholung**: Ist `auto_install: true` gesetzt und schlägt ein Reload wegen eines neu importierten, fehlenden Moduls fehl, führt Craft einmalig `go mod tidy` aus und startet den Build automatisch erneut.

---

## Konfiguration

Passe das Überwachungsverhalten in `.craft.yaml` an:

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs` passt sowohl auf Verzeichnis-Basisnamen (z. B. `node_modules`) als auch auf relative Pfade (z. B. `web/dist`).
- `exclude_files` passt auf exakte Dateinamen oder Dateinamens-Suffixe (z. B. `_test.go`).

---

## Fehlerbehebung

### Linux-`inotify`-Watch-Limit
Unter Linux können große Repositories das Standardlimit `fs.inotify.max_user_watches` (häufig `8192`) überschreiten. Prüfe dein aktuelles Limit mit `craft doctor` und erhöhe es bei Bedarf:

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### Verwaiste temporäre Binaries bereinigen
Wurde eine Sitzung abrupt per `SIGKILL` beendet, kannst du zurückgebliebene temporäre Binaries wie folgt entfernen:

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
