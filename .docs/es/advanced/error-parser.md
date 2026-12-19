# Analizador de errores del compilador

Cuando `go build` falla durante `craft build`, `craft run` o `craft dev`, Craft analiza la salida de diagnóstico del compilador y la formatea en entradas estructuradas por archivo y línea con sugerencias específicas.

---

## Salida formateada

Las líneas sin procesar del compilador (incluidas rutas Unix, rutas con espacios y rutas con letra de unidad en Windows como `C:\project\main.go:12:4: ...`) se muestran con este formato:

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### Sugerencias integradas

| Patrón de diagnóstico del compilador | Sugerencia mostrada |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

Si la salida del compilador no coincide con un patrón de archivo y línea (por ejemplo, errores del enlazador o ciclos de paquetes), Craft imprime cada línea de error que no sea comentario de forma literal.

---

## Salida sin procesar del compilador (`--verbose`)

Pasa `--verbose` a cualquier comando para omitir el analizador de errores e imprimir directamente la salida original del compilador de Go:

```bash
craft build --verbose
craft dev --verbose
```
