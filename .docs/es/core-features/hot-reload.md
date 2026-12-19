# Desarrollo con recarga en caliente (`craft dev`)

`craft dev` observa los archivos de tu proyecto, recompila cuando detecta cambios y reinicia tu binario automáticamente.

```bash
craft dev
craft dev -race -- --port 8080
```

Cualquier flag nativo de `go build` (como `-race`, `-buildvcs=false`, `-tags=dev`) puede colocarse antes de `--`, y los argumentos de la aplicación pueden pasarse después de `--`.

---

## Cómo funciona

1. **Vigilancia recursiva y subdirectorios dinámicos**: Escanea el workspace con `filepath.WalkDir` y registra los directorios vigilados en `fsnotify`. Cuando creas un nuevo directorio de paquete mientras `craft dev` está en marcha, Craft comienza a observarlo automáticamente sin necesidad de reiniciar.
2. **Debounce de eventos**: Espera `delay_ms` (por defecto `500` ms) tras el último cambio relevante de archivo antes de recompilar, evitando compilaciones redundantes durante guardados simultáneos del IDE.
3. **Hooks de ciclo de vida**: Ejecuta `scripts.pre_build` antes de compilar y `scripts.post_build` tras una compilación exitosa en cada ciclo de recarga.
4. **Binarios temporales**: Compila en el directorio temporal de tu sistema operativo (`craft-dev-<name>-<timestamp>`) para mantener limpio el workspace, y elimina el binario anterior en cada recompilación y al recibir `SIGINT`/`SIGTERM`.
5. **Reintento de auto-instalación**: Cuando `auto_install: true` y una recarga falla por un módulo recién importado que falta, Craft ejecuta `go mod tidy` una vez y reintenta la compilación automáticamente.

---

## Configuración

Personaliza el comportamiento del observador en `.craft.yaml`:

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs` coincide tanto con nombres base de directorios (p. ej., `node_modules`) como con rutas relativas (p. ej., `web/dist`).
- `exclude_files` coincide con nombres de archivo exactos o sufijos de archivo (p. ej., `_test.go`).

---

## Solución de problemas

### Límite de watchers `inotify` en Linux
En Linux, los repositorios grandes pueden superar el límite predeterminado de `fs.inotify.max_user_watches` (a menudo `8192`). Comprueba tu límite actual con `craft doctor` y auméntalo si es necesario:

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### Limpieza de binarios temporales huérfanos
Si una sesión se terminó de forma abrupta con `SIGKILL`, limpia los binarios temporales sobrantes con:

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
