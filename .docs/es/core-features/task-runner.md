# Ejecutor de tareas y tareas globales

Craft incluye un ejecutor de tareas multiplataforma configurado bajo `commands:` en `.craft.yaml`. Las tareas sustituyen Makefiles y scripts de shell improvisados por una sintaxis uniforme en Linux, macOS y Windows, y pueden invocarse localmente o desde cualquier directorio mediante `craft global`.

---

## 1. Definición de tareas

Declara las tareas bajo `commands:` en `.craft.yaml`. Craft admite cuatro formatos de tarea:

```yaml
commands:
  # 1. Single shell command
  seed: "go run ./cmd/seed"

  # 2. Sequential steps (aborts immediately on first non-zero exit)
  ci:
    - "go fmt ./..."
    - "go vet ./..."
    - "go test -race ./..."

  # 3. OS-specific command map (keys: windows, linux, darwin/macos, default)
  purge:
    windows: "del /Q /S bin\\*"
    darwin: "rm -rf bin/*"
    linux: "rm -rf bin/*"
    default: "rm -rf bin/*"

  # 4. Nested task groups
  migrate:
    db: "goose -dir ./migrations up {ARGS}"
    status: "goose -dir ./migrations status"
```

---

## 2. Ejecución de tareas (`craft task` / `craft t`)

Usa `craft task` o su alias corto `craft t`:

```bash
# List all tasks defined in .craft.yaml
craft task

# Run a top-level task
craft task seed
craft t seed

# Run a nested task and forward flags verbatim
craft task migrate db --force
craft t migrate db --force
```

### Separación respecto a `craft run` y comandos integrados
- `craft task` ejecuta **únicamente** tareas declaradas bajo `commands:`. Los nombres de tarea desconocidos fallan de inmediato con un código de salida distinto de cero y nunca disparan una compilación de Go.
- `craft run` compila y ejecuta tu binario Go. Si ejecutas accidentalmente `craft run <task-name>` cuando `<task-name>` coincide con una entrada bajo `commands:`, Craft lo rechaza y te indica usar `craft task <name>` (`craft t <name>`). Para pasar un argumento con ese mismo nombre directamente a tu binario Go, escápalo con `--` (`craft run -- migrate`).
- Todos los flags posteriores al nombre de la tarea (p. ej., `--force`, `--port 8080`, `-v`) se reenvían intactos a la tarea.

---

## 3. Composición de tareas (`$`)

Antepón `$` a un paso para reutilizar otra tarea (incluidas tareas anidadas separadas por espacios). Las cadenas circulares o demasiado profundas se rechazan al superar la profundidad 4.

```yaml
commands:
  lint: "golangci-lint run ./..."
  test: "craft test -race ./..."
  migrate:
    db: "goose up"

  verify:
    - "$lint"
    - "$test"
    - "$migrate db"
```

---

## 4. Variables de entorno (`commands.envs`)

Declara variables de entorno compartidas entre tareas bajo `commands.envs`. Se inyectan en el entorno del sistema operativo de cada tarea **y** se exponen como macros `{VAR_NAME}`:

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. Macros

Craft expande los marcadores `{MACRO}` antes de pasar la cadena de comando a la shell del host (`sh -c` en Unix, `cmd /C` en Windows). Las variables de usuario en `commands.envs` tienen prioridad sobre las macros integradas.

| Macro | Valor |
| :--- | :--- |
| `{OS}` | `runtime.GOOS` del host (`linux`, `darwin`, `windows`) |
| `{ARCH}` | `runtime.GOARCH` del host (`amd64`, `arm64`, etc.) |
| `{SRC_DIR}` | `entry_point` del proyecto |
| `{OUT_DIR}` | `output_dir` del proyecto |
| `{APP_NAME}` | `name` del proyecto |
| `{WORKSPACE_ROOT}` | Directorio raíz del proyecto destino (con barras `/`) |
| `{CALLER_DIR}` | Directorio desde donde el usuario invocó `craft task` (también exportado como `CRAFT_CALLER_DIR`) |
| `{TIMESTAMP}` | Marca de tiempo actual (`YYYYMMDD_HHMM`) |
| `{GIT_COMMIT}` | Hash corto del commit `HEAD` en la raíz del proyecto destino (evaluado de forma diferida solo si está presente) |
| `{ARGS}` | Argumentos y flags pasados tras el nombre de la tarea, de forma literal |

> [!NOTE]
> - En tareas de una sola cadena, si se omite `{ARGS}`, los argumentos de la CLI se añaden automáticamente al final del comando.
> - En arreglos de pasos compuestos, los argumentos de la CLI se pasan solo a los pasos que incluyan explícitamente `{ARGS}`.
> - Los valores de `{ARGS}` **nunca** se reescriben automáticamente a rutas absolutas, preservando intactos flags y URLs.

### Macro `{APP_BIN_PATH}`
Resuelve de forma limpia la ruta del binario del proyecto en todos los sistemas operativos:
- `{APP_BIN_PATH}` — Compila primero el objetivo actual y luego sustituye la ruta del binario.
- `{APP_BIN_PATH:NOBUILD}` — Sustituye la ruta del binario sin disparar una compilación.
- `{APP_BIN_PATH:linux/amd64}` o `{APP_BIN_PATH:NOBUILD:windows/amd64}` — Resuelve un objetivo de plataforma específico.

---

## 6. Tareas globales (`craft global` y `craft task -g`)

Registra un proyecto Craft una sola vez para ejecutar sus tareas desde **cualquier directorio**, incluso directorios sin `.craft.yaml`. El propio `.craft.yaml` del proyecto destino sigue siendo siempre la única fuente de verdad; Craft nunca guarda en caché ni duplica las definiciones de tareas.

### Registro y gestión de proyectos

```bash
# Run from inside a Craft project directory (must contain .craft.yaml)
craft global add                  # Uses .craft.yaml 'name:' or folder basename
craft global add my-tools         # Register under an explicit alias
craft global add my-tools --force # Rename an already registered directory

# List all registered projects with ok/missing status
craft global ls

# Inspect tasks for all registered projects matching a name
craft global ls my-tools

# Unregister without touching files on disk
craft global rm my-tools
craft global rm --path /path/to/project

# Remove all missing/deleted entries at once
craft global prune
```

Los metadatos del registro se guardan en `~/.craft/projects.yaml` (esquema de lista versionado, escrito de forma atómica).

### Ejecución de tareas globales

Pasa `-g` / `--project` (y opcionalmente `--path`) **antes** del nombre de la tarea:

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### Garantías del contexto de ejecución
Al ejecutar `craft task -g <project> <task>`:
1. **El directorio de trabajo (`cmd.Dir`)** es siempre la **raíz del proyecto destino**, de modo que los scripts relativos, entornos virtuales (`uv`) y archivos `.env` se resuelven de forma fiable.
2. **`CRAFT_CALLER_DIR`** (y `{CALLER_DIR}`) apunta al directorio desde donde invocaste Craft, permitiendo que los scripts referencien explícitamente archivos relativos al invocador cuando sea necesario.
3. **El toolchain y las variables de entorno** provienen estrictamente del `.craft.yaml` del **proyecto destino**, no del directorio del invocador.
4. **Nombres de proyecto duplicados**:
   - En una terminal interactiva (TTY), Craft abre un selector por teclado (`↑`/`↓` o `j`/`k`, `Enter` para seleccionar, `Esc`/`Ctrl+C` para cancelar) mostrando la ruta de cada proyecto y su estado `ok`/`missing`.
   - En entornos no-TTY (tuberías, CI, `< /dev/null`), Craft nunca se queda bloqueado esperando entrada; imprime todas las rutas candidatas y sale con código distinto de cero indicando usar `--path`.

---

## 7. Hooks de ciclo de vida de compilación y ejecución (`scripts`)

Engancha tareas en `craft build`, `craft run`, `craft irun` y `craft dev` mediante el bloque `scripts:`:

```yaml
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Artifacts ready in {OUT_DIR}'"
  pre_run:
    - "echo 'Starting {APP_NAME}'"
  post_run:
    - "echo 'Stopped {APP_NAME}'"
```

**Orden de ejecución durante `craft build`:**
1. `pre_build`
2. Minificación de recursos (si `minify.enabled: true`)
3. Compilación (con reintento `auto_install` si está habilitado)
4. `post_build` (solo se ejecuta cuando todos los objetivos compilan correctamente)

En `craft dev`, `pre_build` y `post_build` también se ejecutan en cada ciclo de recarga.
