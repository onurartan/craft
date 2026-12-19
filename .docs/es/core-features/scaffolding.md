# Generación de proyectos e inicialización

Craft ofrece dos formas de configurar `.craft.yaml`: crear un proyecto nuevo a partir de plantillas integradas (`craft create`) o adoptar una base de código Go existente (`craft init`).

---

## Crear un proyecto nuevo (`craft create`)

Inicia el asistente interactivo:

```bash
craft create
```

Craft te solicitará:
1. **Tipo de proyecto**:
   - **Servidor API REST** — Plantilla inicial con Fiber o Gin con enrutamiento y configuración
   - **Herramienta CLI** — Plantilla inicial con Cobra con comando raíz y estructura de subcomandos
2. **Nombre del módulo / proyecto** (p. ej., `my-api`)
3. **Directorio de salida** (por defecto `./<project-name>`)

Craft renderiza las plantillas integradas, ejecuta `go mod init` y `go mod tidy`, y escribe un `.craft.yaml` configurado para el nuevo directorio. Pulsa `Ctrl+C` en cualquier paso para cancelar de forma limpia.

---

## Adoptar un proyecto existente (`craft init`)

Ejecuta `craft init` en la raíz de un proyecto Go existente:

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

Qué hace `craft init`:
1. Detecta el nombre del proyecto a partir de la línea `module` de `go.mod` (o recurre al nombre base del directorio actual).
2. Busca `main.go` en la raíz o `cmd/<name>/main.go` para definir `entry_point` (`.` o `./cmd/<name>`).
3. Detecta tu versión local de Go (eliminando cualquier sufijo `GOEXPERIMENT` como `-X:nodwarf5`) y configura `toolchain`.
4. Escribe `.craft.yaml` y un archivo `.version` predeterminado (`0.1.0`) si no existe.

### Reparar una configuración existente (`craft init fix`)

Si un `.craft.yaml` antiguo carece de sección `commands:`, añade un bloque inicial de forma segura sin sobrescribir la configuración ni los comentarios existentes:

```bash
craft init fix
```
