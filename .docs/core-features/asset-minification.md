# Asset Minification

Craft embeds `tdewolff/minify/v2` to compress web assets during `craft build` and `craft run` without requiring Node.js or external bundlers.

---

## Configuration

Enable minification in `.craft.yaml`:

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

Supported MIME types by extension:
- `.css` (`text/css`)
- `.html`, `.htm`, `.tpl` (`text/html`)
- `.js` (`application/javascript`)
- `.json` (`application/json`)
- `.svg` (`image/svg+xml`)

---

## How It Works

Before compilation begins, for each configured directory (e.g. `public`):
1. Craft cleans the path and creates a sibling mirror directory `<dir>_min` (e.g. `public_min`).
2. Recursively traverses `dir` using `filepath.WalkDir`.
3. Minifies files whose extensions match `minify.extensions` and reports total files minified and bytes saved.
4. Copies non-matching assets (images, fonts, binary files) using streaming `io.Copy` so large files do not spike memory usage. If minifying an individual file fails, Craft logs the error and falls back to copying the original file.

---

## Embedding Minified Assets in Go

Point `//go:embed` at the generated `_min` directory:

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> Add `*_min/` to `.gitignore` if you generate minified assets fresh during every build and CI release.
