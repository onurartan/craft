# Visión general de la arquitectura

Craft es una CLI de Go en un único binario que envuelve el toolchain nativo de `go` en lugar de reemplazarlo. Todo el comportamiento del proyecto fluye desde `.craft.yaml`, combinado con perfiles opcionales y flags de CLI, hacia subprocesos aislados de Go.

---

## Flujo de ejecución de alto nivel

```mermaid
graph TD
    A["Invocación CLI"] --> B["Router Cobra y extractor de flags nativos de Go"]
    B --> C["Cargar .craft.yaml + Perfil + Anulaciones CLI"]
    C --> D["Resolutor de Toolchain"]
    D --> D1["Validar go.work / go.mod"]
    D --> D2["Construir entorno aislado (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{"Motor de comandos"}

    E -->|craft build| F["Compilador multiobjetivo concurrente"]
    E -->|craft run| G["Motor de ejecución + Aislamiento de artefactos"]
    E -->|craft dev| H["Watcher fsnotify + Debouncer"]
    E -->|craft task / global| I["Ejecutor de tareas + Registro global"]
    E -->|craft go / test / install| J["Envoltorios del toolchain de Go"]
```

---

## Precedencia de configuración

Cuando se ejecuta un comando de compilación, los ajustes se combinan en un orden estricto para que los pipelines de CI puedan anular valores locales sin modificar `.craft.yaml`:

1. **Flags de CLI** (máxima prioridad, p. ej., `--out dist`, `-buildvcs=false`, `-- -v`)
2. **Perfil de compilación** (`craft build -P release`)
3. **Archivo `.craft.yaml` del proyecto**
4. **Valores predeterminados integrados** (menor prioridad)

---

## Subsistemas principales

### 1. Resolutor y aislamiento del toolchain (`toolchain.go`)
Cada subproceso `go` lanzado por Craft pasa por un único resolutor (`ResolveToolchain`):
- Normaliza las versiones fijadas (exigiendo versiones con parche explícito como `go1.25.0`).
- Comprueba `go.work` (salvo que `GOWORK=off`) y el `go.mod` más cercano partiendo desde `entry_point`; falla rápido si alguno exige una versión de Go más reciente que la fijada en `.craft.yaml`.
- Descarga los toolchains faltantes bajo bloqueos de archivo multiplataforma por versión (`flock` en Unix, `LockFileEx` en Windows), verifica las sumas de comprobación SHA-256 oficiales de `go.dev`, extrae de forma segura en el mismo sistema de archivos, verifica `go version` en un directorio temporal vacío con `GOTOOLCHAIN=local`, escribe un marcador de finalización y mueve el directorio de forma atómica a `~/.craft/toolchains/<version>`.
- Invoca `<toolchainDir>/bin/go` directamente con `GOTOOLCHAIN=local`, `GOROOT` y `<toolchainDir>/bin` antepuesto al `PATH`.

### 2. Motor de compilación (`builder.go`)
- Resuelve los objetivos de `platforms` o `build_all` y los compila de forma concurrente en orden determinista.
- Combina los valores predeterminados de Craft (`-trimpath`, `-s -w`, inyección de versión con `-X`, `tags`) con `build_flags` y los flags nativos de `go build` de la CLI (preservando `-ldflags` con patrón como `all=-N`, colocando `-C` primero y activando `CGO_ENABLED=1` para `-race`/`-msan`/`-asan`).
- En `craft run`, compara los flags efectivos de compilación de Go frente a `craft build`: si coinciden, reutiliza `./bin/<app>`; si difieren (como `-race`), aísla el binario en `./.craft/bin/<app>` para no sobrescribir nunca los binarios de producción.
- Cuando `auto_install: true` y la compilación falla por módulos faltantes o entradas ausentes en `go.sum`, ejecuta `go mod tidy` una vez y reintenta.

### 3. Ejecutor de tareas y registro global (`task_runner.go`, `global.go`)
- Ejecuta tareas declaradas bajo `commands:` mediante `craft task` (alias `craft t`), admitiendo cadenas simples, arreglos secuenciales, grupos de tareas anidados, mapas por sistema operativo, referencias de tareas con `$` (limitadas a profundidad 4), macros (`{OS}`, `{ARCH}`, `{WORKSPACE_ROOT}`, `{CALLER_DIR}`, `{APP_BIN_PATH}`, `{ARGS}`) y `commands.envs`.
- `craft global` mantiene `~/.craft/projects.yaml` (un esquema de lista versionado escrito atómicamente mediante archivo temporal + `os.Rename`) para que `craft task -g <project>` pueda ejecutar tareas desde cualquier directorio. El propio `.craft.yaml` del proyecto destino sigue siendo la única fuente de verdad; las tareas se ejecutan con `cmd.Dir` fijado a la raíz del proyecto destino y `CRAFT_CALLER_DIR` apuntando al directorio de trabajo del invocador.

### 4. Watcher de recarga en caliente (`watcher.go`)
- Utiliza `fsnotify` con descubrimiento recursivo de directorios (`filepath.WalkDir`) y vigilancia dinámica de subdirectorios recién creados.
- Aplica *debounce* a ráfagas rápidas de guardado del IDE (`delay_ms`, 500 ms por defecto), dispara los hooks `pre_build` / `post_build`, compila en un archivo temporal del sistema operativo y limpia el proceso hijo en ejecución y el binario temporal al recompilar o al recibir `SIGINT`/`SIGTERM`.

### 5. Minificador de recursos y scripts en línea (`minifier.go`, `tools.go`)
- **Minificador**: Comprime los recursos web configurados en `<dir>_min` usando `tdewolff/minify/v2` y transmite los archivos no minificables mediante `io.Copy` para mantener constante el uso de RAM.
- **Scripts en línea**: `craft run --script <file.go>` almacena en caché un módulo aislado por ruta normalizada y hash de contenido SHA-256 bajo `~/.craft/script-cache/`, ejecutando `go mod tidy` solo cuando cambia el contenido y expirando pasivamente las cachés con más de 24 horas de inactividad.

---

## Contrato de flujos de salida

Craft separa la salida de diagnóstico de la salida del programa para que los comandos se compongan de forma segura en tuberías y scripts:
- **El estado, las advertencias, los errores de Craft y los mensajes de `craft run` / `craft global` / `craft doctor`** se escriben en `stderr` (respetando la detección de TTY y `NO_COLOR`).
- **La salida de la aplicación y de las tareas** fluye directamente hacia `stdout` / `stderr` sin alteraciones.
