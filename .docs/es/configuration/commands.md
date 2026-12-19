---
deprecated: true
---

> [!WARNING]
> **Documento obsoleto**
> El contenido de este documento se ha ampliado considerablemente y migrado a una guía unificada.
> Consulta la [Guía del ejecutor de tareas](#core-features/task-runner) para obtener la información más actualizada y completa.

# Configuración de comandos y ejecutor de tareas

El bloque `commands` en `.craft.yaml` es una de las funcionalidades más potentes de Craft. Actúa como un ejecutor de tareas multiplataforma integrado (similar a `Make`, `npm scripts` o `Just`), profundamente conectado al ciclo de vida de compilación.

Admite arreglos secuenciales, objetivos específicos por sistema operativo e incluso referencias dinámicas entre comandos.

---

## 1. Ejecución multicomando (secuencial)

Puedes definir cualquier secuencia de scripts de shell dentro del bloque `commands` proporcionando una lista (arreglo) de comandos. Estos se ejecutarán de forma secuencial.

```yaml
commands:
  lint:
    - "echo 'Running golangci-lint...'"
    - "golangci-lint run ./..."
```

**Uso:**

```bash
$ craft task lint
```

> [!TIP]
> Si algún paso de la secuencia falla (devuelve un código de salida distinto de cero), el ejecutor de tareas aborta inmediatamente el resto de la secuencia.

---

## 2. Comandos específicos por sistema operativo

Con frecuencia los comandos difieren según si el desarrollador utiliza Windows o un sistema basado en UNIX. Craft admite de forma nativa diccionarios por sistema operativo dentro de tus tareas.

Si Craft encuentra un objeto en lugar de un arreglo, resuelve automáticamente el comando según tu sistema operativo actual (`windows`, `linux`, `macos` o `default`).

```yaml
commands:
  open-api:
    windows: "swag.exe init --parseDependency --parseInternal"
    macos: "swag init --parseDependency --parseInternal"
    linux: "swag init --parseDependency --parseInternal"
    default: "swag init"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"
```

---

## 3. Referencias y composición de comandos

Puedes reducir drásticamente la duplicación en tu `.craft.yaml` componiendo comandos más pequeños en otros más grandes. Al anteponer `$` a una cadena de comando, Craft resolverá y llamará dinámicamente al bloque de comando referenciado.

```yaml
commands:
  # Atomic commands
  lint: "golangci-lint run ./..."
  test: "go test -v ./..."
  build-ui: "npm run build"

  # Composite command using the '$' operator
  ci-pipeline:
    - "$lint"
    - "$test"
    - "$build-ui"
    - "echo 'CI pipeline completed successfully!'"
```

Esto funciona exactamente igual que invocar `craft task lint`, `craft task test`, etc., pero mantiene tu configuración DRY (*Don't Repeat Yourself*).

---

## 4. Hooks del ciclo de vida de compilación (pre y post compilación)

Craft permite integrarte directamente en el pipeline de compilación mediante el bloque dedicado `scripts` de tu `.craft.yaml`. Los hooks de ciclo de vida soportados son `pre_build`, `post_build`, `pre_run` y `post_run`. Estos hooks soportan de forma nativa todas las macros y opciones por sistema operativo disponibles en el bloque `commands`.

```yaml
scripts:
  pre_build:
    - "$open-api"
    - "echo 'Code generation completed.'"
  post_build:
    - "echo 'Build completed successfully!'"
  pre_run:
    - "echo 'Starting dev server...'"
```

### Flujo de ejecución:

1. **Resolución de dependencias**: Craft instala `toolchain` y ejecuta `go mod tidy`.
2. **Hook `pre_build`**: Se ejecutan tus scripts previos a la compilación (p. ej., generación de código, compilación de protobuf).
3. **Compilación**: El compilador de Go compila tu binario.
4. **Minificación**: Craft minifica tus recursos HTML/JS/CSS.
5. **Hook `post_build`**: Se ejecutan tus scripts posteriores a la compilación (p. ej., empaquetado, subida de artefactos).

---

## 5. Macros e interpolación de variables

Los comandos definidos en `.craft.yaml` tienen acceso automático a un motor de macros integrado. En lugar de depender de variables de entorno de bash poco portables, Craft inyecta valores directamente en tus cadenas mediante la sintaxis `{MACRO}` antes de la ejecución.

### Macros integradas

- `{OS}` - El sistema operativo objetivo (p. ej., `linux`, `windows`).
- `{ARCH}` - La arquitectura objetivo (p. ej., `amd64`, `arm64`).
- `{SRC_DIR}` - El directorio de punto de entrada definido en tu configuración.
- `{OUT_DIR}` - El directorio de salida definido en tu configuración.
- `{APP_NAME}` - El nombre base de tu aplicación.
- `{WORKSPACE_ROOT}` - El directorio raíz de tu proyecto.
- `{TIMESTAMP}` - Hora actual en formato `YYYYMMDD_HHMM`.
- `{GIT_COMMIT}` - El hash del commit actual de Git.
- `{ARGS}` - Cualquier argumento adicional pasado desde la CLI.

### Ruta dinámica del binario (`{APP_BIN_PATH}`)

Craft sabe exactamente dónde quedará tu binario compilado. Puedes usar la macro `{APP_BIN_PATH}` para referenciar el ejecutable generado, evitando rutas fijas.

Modificadores:

- `{APP_BIN_PATH:NOBUILD}`: Devuelve la ruta pero indica a Craft que **no** dispare una compilación automática antes de ejecutar la tarea.
- `{APP_BIN_PATH:linux/amd64}`: Obtiene la ruta del binario para una plataforma específica.

### Variables personalizadas (`envs`)

Puedes definir tus propias variables personalizadas bajo `commands.envs`. Craft las gestiona de dos formas complementarias:

1. **Como macros:** Puedes usarlas directamente en tus comandos con `{KEY}`.
2. **Como variables de entorno de shell:** Craft las inyecta de forma nativa en el proceso del sistema operativo que lanza. Esto permite que tus scripts de shell o aplicaciones Node/Go las lean con `$KEY` (Linux/Mac) o `%KEY%` (Windows).

```yaml
commands:
  envs:
    DB_USER: "admin"
    DB_HOST: "localhost:5432"

  migrate:
    db: "echo Migrating DB on {OS} for {DB_USER} at {DB_HOST}"
```

## 6. Tareas en modo observación (*watch*)

Si utilizas `craft dev`, el ejecutor de tareas dispara tus hooks en cada ciclo de recarga en caliente:

1. Cuando cambia un archivo, se ejecuta `pre_build`.
2. Se recompila el binario.
3. Se ejecuta `post_build`.
4. Se reinicia el servidor.

Esto encaja bien para compilar TailwindCSS durante el desarrollo:

```yaml
scripts:
  pre_build:
    - "npx tailwindcss -i ./src/input.css -o ./assets/output.css"
```

---

## 7. Ejecución de tareas

Ejecuta tareas personalizadas con `craft task` (o su alias corto `craft t`):

```bash
$ craft task lint
$ craft t migrate db --force
```

Para pasar directamente a tu binario Go un argumento que coincide con el nombre de una tarea usando `craft run`, utiliza `--`:

```bash
# Executes the custom YAML task
$ craft task setup

# Compiles the project and passes "setup" to the Go binary
$ craft run -- setup
```

### Ejecución multiplataforma mediante shell

Internamente, Craft encamina los comandos a través de la shell nativa del sistema operativo anfitrión (`cmd.exe /C` en Windows, `/bin/sh -c` en Unix/macOS). Esto significa que operadores nativos como `&&`, `||` y redirecciones de salida `>` funcionan de serie en tus cadenas de `.craft.yaml`.
