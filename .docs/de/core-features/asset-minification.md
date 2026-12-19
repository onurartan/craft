# Asset-Minifizierung

Craft bindet `tdewolff/minify/v2` direkt ein, um Web-Assets während `craft build` und `craft run` zu komprimieren — ganz ohne Node.js oder externe Bundler.

---

## Konfiguration

Aktiviere die Minifizierung in `.craft.yaml`:

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

Unterstützte MIME-Typen nach Dateiendung:
- `.css` (`text/css`)
- `.html`, `.htm`, `.tpl` (`text/html`)
- `.js` (`application/javascript`)
- `.json` (`application/json`)
- `.svg` (`image/svg+xml`)

---

## Funktionsweise

Vor Beginn der Kompilierung führt Craft für jedes konfigurierte Verzeichnis (z. B. `public`) folgende Schritte aus:
1. Bereinigt den Pfad und legt ein benachbartes Spiegelverzeichnis `<dir>_min` an (z. B. `public_min`).
2. Durchläuft `dir` rekursiv über `filepath.WalkDir`.
3. Minifiziert Dateien, deren Endung in `minify.extensions` enthalten ist, und gibt die Anzahl der minifizierten Dateien sowie die eingesparten Bytes aus.
4. Kopiert nicht passende Assets (Bilder, Schriftarten, Binärdateien) per Streaming via `io.Copy`, damit große Dateien keine Speicherspitzen verursachen. Schlägt die Minifizierung einer einzelnen Datei fehl, protokolliert Craft den Fehler und kopiert stattdessen die Originaldatei.

---

## Minifizierte Assets in Go einbetten

Richte `//go:embed` auf das erzeugte `_min`-Verzeichnis aus:

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> Füge `*_min/` zu `.gitignore` hinzu, wenn du minifizierte Assets bei jedem Build und CI-Release frisch generieren lässt.
