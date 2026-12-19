# Registro de cambios

Todos los cambios relevantes en **Craft** se documentan aquí. Craft sigue [Semantic Versioning](https://semver.org/).

---

## v1.0.0 — Lanzamiento estable

Craft pasa oficialmente de fase beta (`v1.0.0-beta` / `v1.0.1-beta`) a su primera versión estable lista para producción. Esta versión resuelve ambigüedades arquitectónicas clave en la ejecución de tareas, añade compatibilidad total con los flags y comandos nativos de `go`, y corrige cuellos de botella de rendimiento, concurrencia y fiabilidad en el toolchain, el observador de archivos (*watcher*) y el minificador.

### Cambios incompatibles (*Breaking Changes*)

* **Separación clara entre `craft run` y `craft task` (`craft t`)**:
  * **`craft run [go-build-flags...] [-- app-args...]`** ahora compila y ejecuta exclusivamente tu proyecto Go (además de scripts en línea mediante `craft run --script <file.go>`).
  * **`craft task <name> [args...]`** (alias corto **`craft t`**) ahora ejecuta exclusivamente tareas definidas por el usuario bajo `commands:` en `.craft.yaml`. Ejecutar `craft task` / `craft t` sin argumentos lista todas las tareas disponibles; las tareas desconocidas terminan con un código de salida distinto de cero sin disparar una compilación.
  * Invocar `craft run <task>` cuando `<task>` coincide con una entrada en `commands:` (y no está escapado después de `--`) ya no ejecuta la tarea; en su lugar, imprime `error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` en `stderr` y finaliza con código distinto de cero. Usa `craft run -- <arg>` para pasar un argumento con el mismo nombre directamente a tu binario Go.
  * Se eliminaron los alias de nivel superior obsoletos para tareas personalizadas (`craft <custom-task>`) con el fin de mantener limpio y libre de colisiones el espacio de nombres CLI de Craft.

### Salida de `craft run` y seguridad de artefactos

* **Salida mínima al estilo Cargo**: Se eliminaron el banner, `INFO Orchestrating...` y las líneas `# Spawning Process:` de `craft run`. Las líneas de estado (`Building`, `Finished`, `Running`) se escriben limpiamente en `stderr` con rutas relativas al proyecto (`./bin/<app>` o `./.craft/bin/<app>`) y soporte completo de `NO_COLOR`/TTY, dejando intacto el `stdout` de tu aplicación.
* **Aislamiento automático de artefactos**: `craft run` compara sus flags efectivos de compilación de Go con los de `craft build`. Cuando coinciden exactamente, reutiliza `./bin/<app-name>`; cuando difieren los flags específicos de ejecución (como `-race` o `-gcflags`), escribe en `./.craft/bin/<app-name>` para que los artefactos de producción en `./bin/` nunca se sobrescriban con binarios de depuración o `-race`.

### Tareas globales de proyecto (`craft global` y `craft task -g`)

* **Registro global de proyectos (`~/.craft/projects.yaml`)**: Administra proyectos Craft registrados desde cualquier directorio mediante `craft global add [name] [--force]`, `craft global ls [name]`, `craft global rm [name] [--path <path>]` y `craft global prune`. Utiliza un esquema de lista versionado con escrituras atómicas, deduplicación de rutas consciente de enlaces simbólicos y soporte para múltiples proyectos que comparten el mismo nombre.
* **Ejecución de tareas desde cualquier directorio**: Ejecuta las tareas de un proyecto registrado con `craft task -g <name> <task> [args...]` (o `craft t --project <name> [--path <path>] ...`) sin necesidad de contar con un `.craft.yaml` local. Los comandos se ejecutan con `cmd.Dir` apuntando a la raíz del proyecto destino, exportan `CRAFT_CALLER_DIR` / `{CALLER_DIR}` y utilizan el toolchain fijado en el proyecto destino. Si hay nombres de proyecto duplicados, se abre un selector interactivo en terminales TTY o se sale con las rutas candidatas y sugerencias de `--path` en entornos no-TTY/CI.

### Aislamiento del toolchain y endurecimiento de seguridad

* **Aislamiento estricto de subprocesos**: Cada subproceso `go` lanzado por Craft pasa ahora por un único constructor de entorno que invoca directamente el `<toolchainDir>/bin/go` fijado, fuerza `GOTOOLCHAIN=local`, sobrescribe `GOROOT`, antepone `<toolchainDir>/bin` al `PATH` y advierte si `GOPATH == GOROOT`.
* **Verificación oficial SHA-256 y extracción segura**: Las descargas verifican las sumas de comprobación SHA-256 oficiales de `go.dev` antes de la extracción. La extracción de `tar.gz` y `zip` elimina el directorio inicial `go/`, preserva los permisos de ejecución de Unix (`+x`) y rechaza recorridos de ruta (`..`), rutas absolutas, rutas de unidad de Windows, enlaces duros (*hardlinks*) y escapes mediante enlaces simbólicos directos o encadenados.
* **Bloqueo multiplataforma e instalaciones atómicas**: Las descargas concurrentes de una misma versión se serializan mediante bloqueos de archivo por versión (`flock` en Unix, `LockFileEx` en Windows) con *double-check locking*, preparación (*staging*) en el mismo sistema de archivos, verificación aislada de `go version` en un directorio temporal vacío, un marcador de finalización `.craft-toolchain-ok` y `os.Rename` atómico.
* **Validación de versiones y comprobaciones de `go.mod`/`go.work`**: Exige versiones con parche explícito (p. ej., `go1.25.0`), comprueba `go.work` (salvo que `GOWORK=off`) y el `go.mod` más cercano desde `entry_point`, y falla con un mensaje claro si alguno requiere una versión de Go más reciente que la fijada en `.craft.yaml`.
* **Matriz mejorada en `craft doctor`**: Muestra `System Go`, `Craft Toolchain`, `go.mod`, `go.work`, `GOTOOLCHAIN`/`GOROOT`/`GOPATH` efectivos, advertencias de discrepancias y sugerencias de trazado con `GODEBUG=toolchaintrace=1`.

### Compatibilidad total con Go nativo

* **Flags nativos de `go build` en todas partes**: `craft build`, `craft dev` y las compilaciones predeterminadas de `craft` aceptan ahora de forma nativa los flags estándar de `go build` directamente en la línea de comandos (incluidos `-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw` y `-C`).
* **Reenvío con `--` y anulación de punto de entrada**: Pasa cualquier flag adicional de Go —incluidos los flags de una sola letra que colisionan con abreviaturas de Craft como `-v`, `-n`, `-p` u `-o`— mediante `craft build -- <go flags...>`. También puedes indicar un punto de entrada directamente (`craft build ./cmd/api`).
* **Fusión inteligente de flags**: Los `-ldflags` y `-tags` del usuario se combinan limpiamente con los valores predeterminados de Craft (p. ej., `-s -w` e inyección de versión), se preservan intactos los `-ldflags` con patrón (como `all=-N`), `-C` se coloca primero tal como exige Go, y `-race`/`-msan`/`-asan` activan automáticamente `CGO_ENABLED=1`.
* **`build_flags` persistentes en `.craft.yaml`**: Declara `build_flags` predeterminados o por perfil (así como `tags` por perfil) directamente en `.craft.yaml`.
* **Nuevo comando passthrough `craft go [args...]`**: Ejecuta cualquier subcomando nativo de `go` (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run`, etc.) directamente con el toolchain fijado del proyecto.
* **Reenvío de flags en envoltorios del toolchain**: `craft install`, `craft tidy`, `craft add`, `craft test`, `craft fmt`, `craft vet` y `craft gen` ahora reenvían correctamente los flags nativos de Go sin interpretarlos erróneamente como nombres de paquete o flags desconocidos de Cobra. Además, `craft test` transmite la salida en vivo cuando se pasa `-v`, `-json` o `-bench`.

### Correcciones de errores (resueltos desde Beta)

* **Tareas anidadas en `craft task`**: Corregido un error donde los grupos de tareas anidados (p. ej., `craft task migrate db --force`) fallaban con `No command defined for OS` en lugar de recorrer el árbol de tareas.
* **Argumentos y flags de tareas**: Los flags pasados a tareas personalizadas (p. ej., `craft task migrate db --force`) ya no son rechazados por el analizador de flags de Cobra.
* **Códigos de salida distintos de cero y errores visibles**:
  * Corregidos los fallos silenciosos donde errores de Cobra o de comandos salían con estado `1` sin imprimir ningún mensaje de error.
  * `craft build` ahora devuelve un código de salida distinto de cero cuando cualquier objetivo falla al compilar y omite los hooks `post_build` en caso de fallo.
  * Los códigos de salida de los procesos hijos se replican con precisión.
* **`auto_install` operativo**: Se conectó `auto_install` para que las compilaciones y `craft dev` ejecuten automáticamente `go mod tidy` y reintenten una vez cuando la compilación falla por módulos faltantes o entradas ausentes en `go.sum`.
* **Correcciones en el gestor de toolchains**:
  * Corregida una condición de carrera donde compilaciones multiplataforma disparaban `InstallToolchain` simultáneamente.
  * Corregido el problema por el cual `InstallToolchain` eliminaba los archivos comprimidos en caché incluso cuando no se especificaba `--no-cache`, así como la extracción ejecutándose sobre un spinner detenido.
  * Se hizo la extracción de archivos tolerante a fallos mediante un directorio de preparación (*staging*), añadiendo creación de directorios padres faltantes, `O_TRUNC` y manejo seguro de enlaces simbólicos en `untar`.
  * Se añadieron timeouts HTTP para la API de `go.dev` y las descargas de archivos para que las conexiones bloqueadas no queden colgadas indefinidamente.
  * Corregido el reemplazo insensible a mayúsculas/minúsculas de las variables de entorno `PATH`/`GOROOT` en Windows.
* **Correcciones en recarga en caliente (`craft dev`)**:
  * Se conectaron los hooks de ciclo de vida `pre_build` y `post_build` en cada ciclo de recarga, tal como estaba documentado.
  * Los subdirectorios recién creados ahora se observan dinámicamente sin necesidad de reiniciar `craft dev`.
  * Corregidas fugas de goroutines en el temporizador de *debounce*, condiciones de carrera con nombres de archivo de eventos y *panics* con retardo de `0ms`.
* **Correcciones en minificador y analizador de errores**:
  * Se reemplazaron las copias completas con `os.ReadFile` en `minifier.go` por copias en streaming con `io.Copy` para evitar picos de RAM con archivos grandes, y se corrigió una recursión infinita cuando `minify.dirs` contenía barras finales (p. ej., `public/`).
  * Corregida la expresión regular de `error_parser.go` para admitir rutas con espacios y letras de unidad de Windows, eliminada la sustitución fija de rutas de módulo y compilada la regex una sola vez al iniciar.
* **Correcciones en scripts en línea y scaffolding**:
  * Corregidos posibles *panics* por puntero nulo en `ExecuteInlineScript` cuando fallaba la validación del toolchain.
  * Corregido que `craft create` ignorara cancelaciones con `Ctrl+C` y resolviera `entry_point` desde el directorio de trabajo incorrecto.
  * Corregida la comparación lexicográfica de versiones de Go en `craft doctor` (`go1.9` frente a `go1.21`).
  * Corregido que `craft irun` rechazara erróneamente binarios válidos pequeños de menos de 500 KB.

### Mejoras de rendimiento

* **Eliminación de retardos artificiales**: Se eliminaron pausas `time.Sleep` fijas de `300ms–500ms` en `RunGoCommand`, `craft clean`, `craft gen` y `craft create`.
* **Evaluación diferida de `{GIT_COMMIT}`**: `task_runner` ahora invoca `git rev-parse` únicamente cuando una tarea referencia realmente `{GIT_COMMIT}`.
* **Comprobación en caché de la versión de Go del sistema**: Eliminadas las invocaciones redundantes al subproceso `go version` en cada verificación de toolchain.
* **Recorrido de directorios más rápido**: Se migraron los escaneos del watcher y del minificador de `filepath.Walk` a `filepath.WalkDir` con mapas de búsqueda preindexados.

---

## v1.0.0-beta / v1.0.1-beta

Versiones beta públicas iniciales que introdujeron el motor de compilación de Craft, la configuración declarativa `.craft.yaml`, la gestión aislada de toolchains de Go, el watcher de recarga en caliente, el minificador de recursos, la ejecución de scripts Go en línea, el scaffolding interactivo de proyectos y el soporte inicial del ejecutor de tareas.
