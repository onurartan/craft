# Primeros pasos

Craft es una herramienta declarativa de compilación y un ejecutor de tareas (*task runner*) para proyectos Go. Envuelve el toolchain estándar de Go alrededor de un único archivo `.craft.yaml` para que tu equipo pueda fijar versiones de Go, compilar de forma cruzada, usar recarga en caliente (*hot-reload*) y ejecutar tareas del proyecto de manera consistente en Linux, macOS y Windows.

---

## Prerrequisitos

- Go instalado localmente (para instalar Craft)
- `GOBIN` en tu `PATH` (por defecto: `~/go/bin` en Linux/macOS o `%USERPROFILE%\go\bin` en Windows)

---

## Instalación

Instala la última versión estable con `go install`:

```bash
go install github.com/onurartan/craft@latest
```

Verifica la instalación e inspecciona tu entorno:

```bash
craft --version
craft doctor
```

---

## Opción 1: Iniciar un proyecto nuevo

Usa el comando interactivo de generación de proyectos (*scaffolding*) para crear un nuevo repositorio Go:

```bash
craft create
```

Craft solicita una plantilla (API REST con Fiber, API REST con Gin o CLI con Cobra), el nombre del módulo y el directorio de salida; luego inicializa `go.mod`, descarga las dependencias y genera un `.craft.yaml` inicial.

---

## Opción 2: Adoptar Craft en un proyecto existente

Desde la raíz de un proyecto Go existente, ejecuta:

```bash
craft init
```

Craft lee `go.mod`, detecta el punto de entrada del paquete `main` (`.` o `./cmd/<name>`), detecta tu versión local de Go y genera `.craft.yaml` y `.version`.

---

## Flujo de trabajo diario principal

### 1. Compilar y ejecutar

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run` escribe sus líneas concisas de estado (`Building`, `Finished`, `Running`) en `stderr`, manteniendo limpio el `stdout` de tu aplicación para tuberías (*pipes*) y redirecciones.

### 2. Desarrollo con recarga en caliente (*hot-reload*)

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev` observa las extensiones de archivo configuradas (incluidos los subdirectorios creados dinámicamente), ejecuta los hooks `pre_build` / `post_build`, compila en un binario temporal y reinicia tu proceso ante cualquier cambio de archivo.

### 3. Ejecutar tareas personalizadas (locales y globales)

Define comandos reutilizables bajo `commands:` en `.craft.yaml` y ejecútalos con `craft task` (o su alias `craft t`):

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. Validar, sincronizar y limpiar

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## Siguientes pasos

- [Guía de configuración](#configuration) — Esquema completo de `.craft.yaml`, perfiles de compilación e inyección de versión.
- [Referencia CLI](#cli-reference) — Todos los comandos, flags y códigos de salida.
- [Aislamiento del toolchain](#core-features/toolchain) — Fijación de versión de Go por proyecto, verificación SHA-256 y comprobaciones de `go.mod`/`go.work`.
- [Ejecutor de tareas](#core-features/task-runner) — Macros, composición con `$`, hooks de ciclo de vida y tareas globales.
- [Registro de cambios](#changelog) — Novedades introducidas en `v1.0.0`.
