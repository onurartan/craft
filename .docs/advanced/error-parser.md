# Compiler Error Parser

When `go build` fails during `craft build`, `craft run`, or `craft dev`, Craft parses the compiler's diagnostic output into structured file/line entries with targeted hints.

---

## Formatted Output

Raw compiler lines (including Unix paths, paths with spaces, and Windows drive paths such as `C:\project\main.go:12:4: ...`) are formatted as:

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### Built-in Hints

| Compiler Diagnostic Pattern | Hint Shown |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

If compiler output does not match a file/line pattern (for example, linker errors or package cycle errors), Craft prints each non-comment error line verbatim.

---

## Raw Compiler Output (`--verbose`)

Pass `--verbose` to any command to bypass the error parser and print the raw Go compiler output directly:

```bash
craft build --verbose
craft dev --verbose
```
