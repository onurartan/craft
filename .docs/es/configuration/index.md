# Guía de configuración (`.craft.yaml`)

`.craft.yaml` es el único archivo de configuración de un proyecto Craft. Cada campo tiene un valor predeterminado sensato, por lo que solo necesitas declarar lo que difiera de las necesidades de tu proyecto.

---

## Ejemplo completo de esquema

```yaml
# Metadata & Layout
name: "my-api"
toolchain: "go1.25.0"
version: "file:.version"
version_pkg: "main.Version"
entry_point: "./cmd/api"
output_dir: "bin"

# Target Platforms
build_all: false
exact_name: true
platforms:
  - "current"

# Build Flags & Optimization
auto_install: true
strip_debug: true
trimpath: true
cgo_enabled: false
race: false
tags: ["prod"]
build_flags:
  - "-buildvcs=false"

# Build Profiles (craft build -P <name>)
profiles:
  release:
    output_dir: "dist/release"
    build_all: true
    exact_name: false
    tags: ["release"]
    build_flags:
      - "-buildvcs=false"

# Hot-Reload Watcher (craft dev)
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "testdata"]
    exclude_files: [".craft.yaml", ".version"]

# Asset Minification
minify:
  enabled: false
  extensions: [".html", ".css", ".js", ".json", ".svg"]
  dirs: ["public"]

# Lifecycle Hooks
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Build complete for {APP_NAME}'"
  pre_run:
    - "echo 'Starting {APP_NAME}...'"

# Task Runner (craft task <name> / craft t <name>)
commands:
  envs:
    DB_HOST: "localhost:5432"
  lint: "golangci-lint run ./..."
  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --host {DB_HOST} {ARGS}"
  ci:
    - "$lint"
    - "craft check"
```

---

## Referencia de campos

### 1. Metadatos, toolchain y rutas

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | Nombre base del binario de salida. Obligatorio para compilar. |
| `toolchain` | `string` | `""` | Versión de Go fijada con parche explícito (p. ej., `go1.25.0` o `1.25.0`). Si está vacío, usa el Go del sistema. |
| `entry_point` | `string` | `"."` | Ruta del paquete `main` (`"."` o `"./cmd/api"`). Los directorios relativos sin `./` se normalizan automáticamente. |
| `output_dir` | `string` | `"bin"` | Directorio destino para los artefactos compilados. |
| `auto_install` | `bool` | `true` | Ejecuta `go mod tidy` una vez y reintenta cuando una compilación falla por módulos faltantes o entradas ausentes en `go.sum`. |

---

### 2. Versionado e inyección con LDFLAGS

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | Cadena estática, `file:<path>`, `file:<path>\|<key.path>` o `in_go:<pkg>.<Var>`. |
| `version_pkg` | `string` | `""` | Ruta del símbolo Go para inyección con `-ldflags -X` (p. ej., `main.Version`). También inyecta `<version_pkg>_Date`. |

**Extractores de `version` soportados:**
- **Cadena estática:** `"1.0.0"`
- **Archivo de texto plano:** `"file:.version"` (lee y recorta espacios del contenido del archivo)
- **Clave JSON / YAML:** `"file:package.json|version"` o `"file:meta.yaml|app.release.version"`
- **Inspección del AST de Go:** `"in_go:./pkg/version.AppVersion"` (lee un literal de cadena `const` o `var` sin compilar)

---

### 3. Plataformas objetivo

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | Compila de forma concurrente para `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64` y `darwin/arm64`. |
| `platforms` | `[]string` | `["current"]` | Lista explícita de objetivos `os/arch` (`"current"` se resuelve al `GOOS/GOARCH` del host). Se ignora cuando `build_all: true`. |
| `exact_name` | `bool` | `false` | Omite los sufijos `-<os>-<arch>` incluso durante compilaciones multiobjetivo (en Windows sigue añadiéndose `.exe`). |

---

### 4. Flags del compilador y optimización

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | Añade `-s -w` a `-ldflags` para eliminar tablas de símbolos e información de depuración DWARF. |
| `trimpath` | `bool` | `true` | Pasa `-trimpath` para eliminar las rutas del sistema de archivos del host en los binarios. |
| `cgo_enabled` | `bool` | `false` | Establece `CGO_ENABLED=1` cuando es `true`, y `0` cuando es `false`. Se fuerza automáticamente a `1` cuando `-race`, `-msan` o `-asan` están activos. |
| `race` | `bool` | `false` | Pasa `-race` (activa CGO automáticamente). |
| `tags` | `[]string` | `[]` | Etiquetas de compilación (*build tags*) de Go combinadas en `-tags`. |
| `build_flags` | `[]string` | `[]` | Flags nativos adicionales de `go build` (p. ej., `["-buildvcs=false", "-gcflags=-N -l"]`). Se combinan limpiamente con los valores predeterminados de Craft. |

---

### 5. Perfiles de compilación (`profiles`)

Los perfiles anulan los campos base al seleccionarse con `craft build -P <name>` o `craft run -P <name>`.

| Campo del perfil | Tipo | Comportamiento |
| :--- | :--- | :--- |
| `name` | `string` | Anula el nombre del binario si no está vacío. |
| `output_dir` | `string` | Anula el directorio de salida si no está vacío. |
| `build_all` | `bool` | Activa la compilación de matriz completa cuando es `true`. |
| `platforms` | `[]string` | Anula `platforms` cuando no está vacío. |
| `exact_name` | `bool` | Activa `exact_name` cuando es `true`. |
| `tags` | `[]string` | Añade los tags del perfil a los `tags` base. |
| `build_flags` | `[]string` | Añade los flags del perfil a los `build_flags` base. |

---

### 6. Watcher de desarrollo (`dev.watch`)

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | Ventana de *debounce* en milisegundos antes de recompilar tras cambios de archivo. |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | Extensiones de archivo que disparan una recompilación (el punto inicial es opcional). |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | Nombres de directorio o rutas relativas omitidas por el watcher. |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | Nombres de archivo o sufijos ignorados por el watcher. |

---

### 7. Minificador de recursos (`minify`)

| Campo | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | Activa la minificación antes de la compilación. |
| `dirs` | `[]string` | `[]` | Directorios de origen a replicar en `<dir>_min`. |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | Tipos de archivo comprimidos; todos los demás archivos en `dirs` se copian literalmente en streaming mediante `io.Copy`. |

---

### 8. Hooks de ciclo de vida (`scripts`) y tareas personalizadas (`commands`)

- **`scripts`**: Admite `pre_build`, `post_build`, `pre_run` y `post_run`. Cada uno acepta cualquier formato válido de tarea (cadena, arreglo de pasos, mapa por sistema operativo, referencia `$`).
- **`commands`**: Tareas definidas por el usuario que se ejecutan con `craft task <name>` / `craft t <name>` (y globalmente con `craft task -g <project> <name>`). Consulta la [Guía del ejecutor de tareas](#core-features/task-runner) para ver la sintaxis completa, las macros y las tareas globales.

---

## Guías relacionadas

- [Referencia CLI](#cli-reference) — Anulaciones por flags y uso de comandos.
- [Guía del ejecutor de tareas](#core-features/task-runner) — Tareas, macros, hooks y `craft global`.
- [Aislamiento del toolchain](#core-features/toolchain) — Fijación y verificación de versiones de Go.
