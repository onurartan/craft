# Compiler-Error-Parser

Wenn `go build` während `craft build`, `craft run` oder `craft dev` fehlschlägt, parst Craft die Diagnoseausgabe des Compilers in strukturierte Datei-/Zeileneinträge mit gezielten Hinweisen.

---

## Formatierte Ausgabe

Rohe Compiler-Zeilen (einschließlich Unix-Pfaden, Pfaden mit Leerzeichen und Windows-Laufwerkspfaden wie `C:\project\main.go:12:4: ...`) werden wie folgt formatiert:

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### Eingebaute Hinweise

| Compiler-Diagnosemuster | Angezeigter Hinweis |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

Passt die Compiler-Ausgabe nicht auf ein Datei-/Zeilenmuster (z. B. bei Linker-Fehlern oder Paketzyklen), gibt Craft jede Nicht-Kommentar-Fehlerzeile wortwörtlich aus.

---

## Rohe Compiler-Ausgabe (`--verbose`)

Übergib `--verbose` an einen beliebigen Befehl, um den Error-Parser zu umgehen und die rohe Go-Compiler-Ausgabe direkt auszugeben:

```bash
craft build --verbose
craft dev --verbose
```
