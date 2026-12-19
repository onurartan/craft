# Minificación de recursos

Craft integra `tdewolff/minify/v2` para comprimir recursos web durante `craft build` y `craft run` sin requerir Node.js ni empaquetadores externos.

---

## Configuración

Activa la minificación en `.craft.yaml`:

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

Tipos MIME soportados por extensión:
- `.css` (`text/css`)
- `.html`, `.htm`, `.tpl` (`text/html`)
- `.js` (`application/javascript`)
- `.json` (`application/json`)
- `.svg` (`image/svg+xml`)

---

## Cómo funciona

Antes de iniciar la compilación, para cada directorio configurado (p. ej., `public`):
1. Craft normaliza la ruta y crea un directorio espejo hermano `<dir>_min` (p. ej., `public_min`).
2. Recorre `dir` recursivamente usando `filepath.WalkDir`.
3. Minifica los archivos cuyas extensiones coinciden con `minify.extensions` e informa del total de archivos minificados y bytes ahorrados.
4. Copia los recursos no coincidentes (imágenes, fuentes, archivos binarios) en streaming mediante `io.Copy` para evitar picos de memoria con archivos grandes. Si falla la minificación de un archivo individual, Craft registra el error y recurre a copiar el archivo original.

---

## Incrustar recursos minificados en Go

Apunta `//go:embed` al directorio `_min` generado:

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> Añade `*_min/` a `.gitignore` si generas los recursos minificados desde cero en cada compilación y release de CI.
