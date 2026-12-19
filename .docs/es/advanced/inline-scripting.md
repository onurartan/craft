# Scripts Go en línea

Ejecuta archivos `.go` independientes directamente con importaciones externas, sin necesidad de un `go.mod` local ni de configurar un proyecto:

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

Todos los argumentos posteriores al nombre del archivo del script se pasan directamente al programa Go.

---

## Cómo funcionan el almacenamiento en caché y la ejecución

Craft aísla cada script en un directorio de caché determinista para que las ejecuciones repetidas omitan la resolución de dependencias y arranquen de inmediato:

1. Calcula un **ID de caché** a partir del hash SHA-256 de la ruta absoluta normalizada del script, ubicando el módulo aislado bajo `~/.craft/script-cache/<cache-id>/`.
2. Calcula un **hash de contenido** (SHA-256 del contenido del archivo del script) y lo compara con `.craft-content-hash`:
   - **Acierto de caché (archivo sin cambios):** Omite `go mod tidy` y ejecuta `go run <script.go> [args...]` de inmediato.
   - **Fallo de caché (primera ejecución o archivo modificado):** Copia el script al directorio de caché, inicializa `go.mod` (`craft-inline`) si no existe, ejecuta `go mod tidy` para resolver y descargar los paquetes importados, actualiza `.craft-content-hash` y ejecuta el script.
3. Actualiza la fecha de modificación del directorio de caché y ejecuta una recolección de basura pasiva en segundo plano que elimina las cachés de scripts inactivas con más de **24 horas** de antigüedad.

Si el directorio de trabajo actual cuenta con un `.craft.yaml` con `toolchain` configurado, el script se ejecuta utilizando ese toolchain de Go fijado (`GOTOOLCHAIN=local`).

---

## Script de ejemplo

```go
package main

import (
	"fmt"
	"os"

	"github.com/pterm/pterm"
)

func main() {
	pterm.Success.Printf("Arguments: %v\n", os.Args[1:])
	fmt.Println("Executed from isolated cached module.")
}
```

Ejecútalo con:

```bash
craft run --script example/script.go --hello world
```

En la primera ejecución, Craft descarga `github.com/pterm/pterm` en la caché aislada del script y ejecuta el archivo. En ejecuciones posteriores sin modificaciones, se ejecuta directamente desde la caché.
