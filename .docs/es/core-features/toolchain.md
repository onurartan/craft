# Aislamiento del toolchain

Craft administra toolchains de Go por proyecto bajo `~/.craft/toolchains`, garantizando que cada desarrollador y cada runner de CI compile con la versión exacta de Go declarada en `.craft.yaml`, sin alterar las instalaciones globales de Go del sistema.

---

## 1. Fijar una versión de Go

Añade una versión con parche completo en `.craft.yaml` (tanto `go1.25.0` como `1.25.0` se normalizan a `go1.25.0`):

```yaml
toolchain: "go1.25.0"
```

O fíjala desde la CLI:

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> Las versiones que solo especifican versión menor, como `1.25` o `go1.25`, se rechazan intencionadamente para evitar que las compilaciones deriven en silencio entre versiones de parche. Especifica siempre una versión con parche explícito (p. ej., `go1.25.0`) o un prelanzamiento válido (p. ej., `go1.25rc1`).

---

## 2. Administración de toolchains (`craft toolchain`)

| Comando | Descripción |
| :--- | :--- |
| `craft toolchain` | Muestra la regla activa del proyecto, el motor de Go resuelto y comandos rápidos |
| `craft toolchain install <ver>` | Descarga, verifica SHA-256, valida `go version` e instala `<ver>` |
| `craft toolchain install --remote` | Menú interactivo para elegir e instalar una versión desde `go.dev` |
| `craft toolchain install <ver> --no-cache` | Omite `~/.craft/cache/archives` y descarga desde cero |
| `craft toolchain use <ver>` | Fija `<ver>` en `.craft.yaml` (lo instala automáticamente si falta) |
| `craft toolchain list` | Lista los toolchains instalados con espacio en disco y marcador de activo |
| `craft toolchain list --remote` | Explora las versiones disponibles en `go.dev` |
| `craft toolchain list --select-mode` | Cambia de forma interactiva entre toolchains locales instalados |
| `craft toolchain remove <ver>` | Elimina un directorio de toolchain instalado de `~/.craft/toolchains` |
| `craft toolchain clean [ver]` | Elimina archivo(s) comprimido(s) en caché de `~/.craft/cache/archives` |

---

## 3. Garantías de aislamiento y seguridad

### Entorno estricto de subprocesos
Cada comando `go` y cada tarea ejecutada por Craft pasa por un único constructor de entorno (`ResolveToolchain` / `BuildToolchainEnvForDir`):
- Invoca `<toolchainDir>/bin/go` directamente en lugar de depender del `PATH` del host.
- Fuerza **`GOTOOLCHAIN=local`**, anulando `go env -w` o `$GOROOT/go.env` para que Go nunca descargue ni cambie de versión en segundo plano sin control de Craft.
- Sobrescribe **`GOROOT`** al directorio del toolchain aislado y antepone **`<toolchainDir>/bin`** a `PATH` (para que procesos hijos como `go generate` y tareas de shell también resuelvan el `go` fijado).
- Advierte en `stderr` si `GOPATH` resuelve al mismo directorio que `GOROOT`.
- En tareas globales (`craft task -g <project>`), resuelve el toolchain estrictamente desde el `.craft.yaml` del **proyecto destino**.

### Sumas de comprobación, bloqueo e instalación atómica
1. **Bloqueos de archivo por versión**: Las descargas concurrentes de la misma versión (entre goroutines o procesos independientes de Craft) se serializan sobre `~/.craft/toolchains/.locks/<version>.lock` (`flock` en Unix, `LockFileEx` en Windows) con *double-check locking*.
2. **Verificación oficial SHA-256**: Craft obtiene el digest oficial `sha256` desde `go.dev/dl/?mode=json&include=all` y valida cada archivo descargado o en caché antes de extraerlo. Cualquier discrepancia aborta de inmediato y elimina los archivos temporales.
3. **Extracción endurecida de archivos**: Elimina la carpeta raíz `go/`, preserva los permisos de ejecución de Unix (`+x`) y rechaza recorridos `..`, rutas absolutas, prefijos de unidad de Windows, enlaces duros (*hardlinks*) fuera del destino y enlaces simbólicos directos o encadenados que escapen del directorio.
4. **Comprobación aislada de `go version`**: Antes de finalizar, Craft ejecuta `<staged>/bin/go version` dentro de un **directorio temporal vacío** con `GOTOOLCHAIN=local` para que ningún `go.mod` del workspace altere la salida.
5. **Promoción atómica**: La extracción se realiza en el mismo sistema de archivos bajo `~/.craft/toolchains/.tmp-*`, escribe un marcador de finalización `.craft-toolchain-ok` y promueve el directorio mediante `os.Rename` atómico. Los directorios interrumpidos o sin marcador nunca se consideran instalados.

---

## 4. Comprobaciones de compatibilidad de `go.work` y `go.mod`

Antes de lanzar Go con un toolchain fijado, Craft valida las restricciones de versión en orden:
1. **`go.work`**: Salvo que `GOWORK=off`, comprueba el archivo indicado por un `GOWORK` absoluto o el `go.work` más cercano ascendiendo desde `entry_point`.
2. **`go.mod`**: Asciende desde el directorio activo de `entry_point` para localizar el `go.mod` más cercano (detectando submódulos anidados en `cmd/` o `services/`).

Si alguno de los dos archivos declara una versión `go` estrictamente superior al `toolchain` fijado en `.craft.yaml`, Craft finaliza con código distinto de cero y un diagnóstico claro en lugar de cambiar silenciosamente de toolchain:

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. Solución de problemas

Ejecuta `craft doctor` para inspeccionar la matriz completa de versiones (`System Go`, `Craft Toolchain`, `go.mod`, `go.work`, `GOTOOLCHAIN`, `GOROOT`, `GOPATH` y posibles advertencias de discrepancia):

```bash
craft doctor
```

Para trazado a bajo nivel del toolchain de Go, ejecuta cualquier comando con:

```bash
GODEBUG=toolchaintrace=1 craft build
```
