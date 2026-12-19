# Referencia CLI

Todos los comandos de Craft respetan el toolchain fijado en el `.craft.yaml` de tu proyecto, honran `NO_COLOR` y salen con un código de estado distinto de cero en caso de fallo.

---

## Resumen de comandos

| Comando | Alias | Propósito |
| :--- | :--- | :--- |
| `craft build` | — | Compilar los objetivos configurados (acepta flags nativos de `go build`) |
| `craft run` | — | Compilar y ejecutar el binario del proyecto (o `--script <file.go>`) |
| `craft task` | `craft t` | Ejecutar una tarea personalizada de `.craft.yaml` (local o global con `-g`) |
| `craft global` | — | Administrar proyectos registrados globalmente (`add`, `ls`, `rm`, `prune`) |
| `craft dev` | — | Vigilar archivos y recargar en caliente ante cambios |
| `craft irun` | — | Ejecutar inmediatamente el binario del host previamente compilado |
| `craft install` | `craft i` | Instalar binarios locales (con flags de `.craft.yaml`) o herramientas remotas de Go |
| `craft add` / `remove` / `sync` | — | Administrar dependencias de módulos Go con alias de registros |
| `craft go` | — | Passthrough hacia cualquier comando nativo de `go` con el toolchain fijado |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | Reenviar a subcomandos estándar de Go con el toolchain fijado |
| `craft toolchain` | — | Instalar, listar, cambiar, eliminar y limpiar versiones aisladas de Go |
| `craft check` | — | Ejecutar `fmt`, `vet` y `test` de forma secuencial |
| `craft clean` | — | Eliminar salidas de compilación, binarios temporales de desarrollo y cachés |
| `craft doctor` | — | Inspeccionar el toolchain de Go, `go.mod`/`go.work` y el estado del entorno |
| `craft init` / `create` | — | Adoptar un proyecto Go existente o generar uno nuevo |
| `craft version` | `-v`, `--version` | Imprimir la versión de Craft |

---

## Comandos principales de compilación y ejecución

### `craft build [entry] [flags...] [-- go-build-flags...]`
Compila el proyecto usando `.craft.yaml`, perfiles opcionales y anulaciones desde la CLI.

Acepta todos los flags nativos de `go build` directamente (`-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw`, `-C`).

Los flags de una sola letra de Go que coinciden con abreviaturas de Craft (`-v`, `-n`, `-p`, `-o`) pueden pasarse después de `--`:

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Flags de Craft:**
- `-n, --name <string>`: Anula el nombre del binario.
- `-v, --version <string>`: Anula la cadena de versión inyectada.
- `-e, --entry <string>`: Anula la ruta del paquete `main` (por defecto `.`).
- `-o, --out <string>`: Anula el directorio de salida (por defecto `bin`).
- `--ver-pkg <string>`: Ruta de la variable para inyección de versión con `-ldflags -X` (p. ej., `main.AppVersion`).
- `--all`: Compila de forma cruzada y concurrente para Linux, Windows y macOS (AMD64/ARM64).
- `-p, --platform <strings>`: Apunta a pares `os/arch` específicos (p. ej., `linux/arm64,windows/amd64`).
- `--strip`: Elimina símbolos de depuración (`-s -w`, `true` por defecto).
- `--exact-name`: Omite los sufijos de OS/Arch en los nombres de los archivos de salida.
- `-P, --profile <string>`: Aplica un perfil de compilación de `.craft.yaml`.
- `--no-auto-install`: Desactiva el reintento automático de `go mod tidy` ante módulos faltantes.
- `--verbose`: Imprime la salida sin procesar del compilador de Go en lugar de diagnósticos formateados.

---

### `craft run [go-build-flags...] [-- app-args...]`
Compila el proyecto para el host actual y lo ejecuta de inmediato. La salida de estado (`Building`, `Finished`, `Running`) se escribe en `stderr`, dejando `stdout` intacto.

- **Aislamiento de artefactos:** Reutiliza `./bin/<name>` cuando los flags efectivos de compilación de Go coinciden con `craft build`. Cuando difieren los flags específicos de ejecución (como `-race` o `-gcflags`), escribe en `./.craft/bin/<name>` para que los binarios de producción en `./bin/` nunca se sobrescriban.
- **Reenvío de argumentos:** Usa `--` para pasar argumentos de forma literal a tu binario (p. ej., `craft run -- --port 8080`, `craft run -race -- migrate`).
- **Sintaxis de tareas eliminada:** Si el primer argumento (fuera de `--`) coincide con una tarea bajo `commands:`, Craft finaliza con código distinto de cero indicando usar `craft task <name>` (`craft t <name>`).
- **Scripts en línea:** Pasa `--script <file.go> [args...]` para ejecutar un archivo Go independiente dentro de un módulo aislado en caché.

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]` (alias: `craft t`)
Ejecuta tareas personalizadas declaradas bajo `commands:` en `.craft.yaml`.

- `craft task` / `craft t`: Lista las tareas disponibles.
- `craft task <name> [args...]`: Ejecuta la tarea coincidente (incluidos grupos anidados como `craft t migrate db --force`) y reenvía todos los argumentos y flags posteriores de forma literal a `{ARGS}`. Nunca recurre a compilar el proyecto.
- `-g, --project <name>`: Ejecuta una tarea de un proyecto registrado globalmente (funciona desde cualquier directorio, incluso sin un `.craft.yaml` local). Se ejecuta en la raíz del proyecto destino y establece `CRAFT_CALLER_DIR` / `{CALLER_DIR}` en tu directorio actual.
- `--path <path>`: Selecciona un directorio registrado específico cuando varios proyectos globales comparten el mismo nombre (obligatorio en entornos no-TTY / CI).

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
Administra proyectos Craft registrados globalmente en `~/.craft/projects.yaml`.

- `craft global add [name] [--force]`: Registra el directorio actual (debe contener `.craft.yaml`). Por defecto usa el campo `name:` de `.craft.yaml` o el nombre base del directorio. La misma ruta + el mismo nombre es idempotente; la misma ruta + un nombre distinto requiere `--force`; se permiten nombres duplicados en rutas diferentes.
- `craft global ls [name]`: Lista todos los proyectos registrados con estado `ok`/`missing`, o lista las tareas agrupadas por ruta para todos los proyectos que coincidan con `<name>`.
- `craft global rm [name] [--path <path>]`: Elimina una entrada del registro sin tocar los archivos del proyecto en disco. Abre un selector interactivo en terminales TTY si varios proyectos comparten `<name>`.
- `craft global prune`: Elimina todas las entradas cuyo directorio o `.craft.yaml` ya no existen.

---

### `craft irun [args...]`
Omite la compilación y ejecuta el binario del host compilado previamente desde `output_dir`. Reenvía todos los argumentos y flags al binario.

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
Inicia el watcher de recarga en caliente. Supervisa las extensiones configuradas y los subdirectorios recién creados, ejecuta los hooks `pre_build`/`post_build`, compila en un binario temporal y reinicia el proceso al guardar archivos.

```bash
craft dev
craft dev -race -- --port 8080
```

---

## Gestión de proyectos y dependencias

### `craft create`
Asistente interactivo de scaffolding para nuevos proyectos de API con Fiber, API con Gin o CLI con Cobra.

### `craft init [name|fix]`
- `craft init [name]`: Inspecciona `go.mod` y la estructura del proyecto para generar `.craft.yaml` y `.version`.
- `craft init fix`: Añade una sección `commands:` faltante a un `.craft.yaml` existente.

### `craft add [flags...] <packages...>`
Envuelve `go get` + `go mod tidy` con alias de registros (`gh:`, `gl:`, `bb:`, `x:`, `in:`) reenviando flags nativos de Go (`-u`, `-t`, `-v`).

### `craft remove <packages...>`
Elimina dependencias (`go get pkg@none` + `go mod tidy`) con soporte para alias de registros.

### `craft sync`
Ejecuta `go mod tidy`, `go mod download` y `go mod verify`, y luego imprime un resumen de los módulos añadidos, eliminados y actualizados.

### `craft install [flags...] [packages...]` (alias: `craft i`)
- **Instalaciones locales** (`craft install`, `craft install .`, `craft install ./cmd/api`): Aplica los ajustes de compilación de `.craft.yaml` (`strip_debug`, `trimpath`, `version_pkg`, `tags`, `build_flags`, `cgo_enabled`) combinados con flags de la CLI y admite el reintento de `auto_install`. Fuera de un proyecto Craft, se comporta de forma idéntica a `go install`.
- **Instalaciones remotas** (`craft install gh:air-verse/air`, `craft install golang.org/x/tools/gopls@v0.16.0`): Expande alias de registros, añade `@latest` únicamente a rutas de módulos remotos sin versión y nunca filtra flags locales de `.craft.yaml` hacia herramientas de terceros.

---

## Diagnóstico y mantenimiento

### `craft doctor`
Imprime en `stderr` una matriz de diagnóstico de versiones y entorno: `go` del sistema, estado/ruta del toolchain fijado de Craft, versiones de `go.mod` y `go.work` / `GOWORK`, `GOTOOLCHAIN`, `GOROOT` y `GOPATH` efectivos, y límites de `inotify` en Linux. Señala discrepancias (como que `go.mod` exija una versión de Go más reciente que la fijada en `.craft.yaml` o que `GOPATH == GOROOT`) e incluye una sugerencia de trazado con `GODEBUG=toolchaintrace=1`.

### `craft check`
Ejecuta `craft fmt`, `craft vet` y `craft test` de forma secuencial y sale con código distinto de cero si algún paso falla.

### `craft clean [--go-cache] [--all]`
Elimina `output_dir`, cachés de archivos comprimidos de toolchains descargados y binarios temporales `craft-dev-*` del proyecto.
- `--go-cache`: Ejecuta también `go clean -cache`.
- `--all`: Elimina todos los binarios temporales `craft-dev-*` de todos los proyectos.

---

## Envoltorios del toolchain de Go y gestor de versiones

### Envoltorios nativos
Todos los envoltorios se ejecutan con el toolchain fijado del proyecto (`GOTOOLCHAIN=local`) y reenvían flags nativos de Go:
- `craft go [args...]`: Passthrough hacia cualquier comando nativo de `go` (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run`, etc.).
- `craft tidy [flags...]`: Ejecuta `go mod tidy`.
- `craft fmt [packages/flags...]`: Ejecuta `go fmt` (`./...` por defecto).
- `craft vet [packages/flags...]`: Ejecuta `go vet` (`./...` por defecto).
- `craft test [packages/flags...]`: Ejecuta `go test` (`./...` por defecto; transmite la salida en vivo al pasar `-v`, `-json` o `-bench`).
- `craft gen [packages/flags...]`: Ejecuta `go generate` (`./...` por defecto).

### `craft toolchain`
Administra compiladores Go aislados en `~/.craft/toolchains`:
- `craft toolchain`: Muestra el resumen del toolchain activo y comandos rápidos.
- `craft toolchain install <version> [--remote] [--no-cache]`: Descarga, verifica el SHA-256 frente a los metadatos oficiales de `go.dev`, valida `go version` e instala `<version>` de forma atómica. Requiere una versión de parche completa (p. ej., `1.25.0`).
- `craft toolchain use <version>`: Fija `toolchain` en `.craft.yaml` (descargándolo si hace falta).
- `craft toolchain list [--remote] [--select-mode]`: Lista los toolchains locales con su espacio en disco o explora lanzamientos de `go.dev` de forma interactiva.
- `craft toolchain remove <version>`: Elimina un directorio de toolchain instalado.
- `craft toolchain clean [version]`: Limpia archivos `.tar.gz`/`.zip` almacenados en caché en `~/.craft/cache/archives`.
