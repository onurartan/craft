# Gestión de paquetes y envoltorios de Go

Craft envuelve los comandos de módulos de Go (`go get`, `go mod`, `go install`) añadiendo atajos de registros y `go mod tidy` automático, respetando siempre el toolchain fijado en el `.craft.yaml` de tu proyecto.

---

## Alias de registros

Los atajos se expanden automáticamente en `craft add`, `craft remove` y `craft install`:

| Prefijo | Se expande a | Ejemplo |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## Añadir y eliminar dependencias

### `craft add`
Ejecuta `go get` seguido de `go mod tidy`, reenviando flags nativos de Go (`-u`, `-t`, `-v`):

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
Elimina paquetes mediante `go get <pkg>@none` y ejecuta `go mod tidy`:

```bash
craft remove gh:joho/godotenv
```

### Resolución automática de módulos (`auto_install`)
Cuando `auto_install: true` en `.craft.yaml` (valor predeterminado), si `craft build`, `craft run`, `craft dev` o un `craft install` local falla debido a un módulo faltante o una entrada ausente en `go.sum`, Craft ejecuta `go mod tidy` una vez y reintenta la compilación automáticamente. Puedes desactivarlo por ejecución con `--no-auto-install`.

---

## Sincronización de dependencias (`craft sync`)

`craft sync` ejecuta `go mod tidy`, `go mod download` y `go mod verify` de forma secuencial, y después muestra un resumen de los módulos añadidos, eliminados y actualizados:

```bash
craft sync
```

---

## Instalación de binarios (`craft install` / `craft i`)

`craft install` admite tanto proyectos locales como herramientas remotas de Go preservando los flags nativos de `go install` (`-p`, `-buildvcs=false`, `-ldflags`, `-tags`, `-race`, `-v`):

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

## Passthrough directo a Go (`craft go`)

Para cualquier subcomando de Go sin un envoltorio dedicado de Craft (`go env`, `go work`, `go list`, `go doc`, `go tool`, `go mod graph`, `go fix`, etc.), usa `craft go` para ejecutarlo directamente con el toolchain fijado del proyecto:

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
