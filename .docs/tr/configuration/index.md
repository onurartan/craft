# Yapılandırma Rehberi (`.craft.yaml`)

`.craft.yaml`, bir Craft projesinin tek yapılandırma dosyasıdır. Her alanın makul bir varsayılan değeri vardır; bu nedenle yalnızca projenizin ihtiyaçlarından farklı olanları tanımlamanız yeterlidir.

---

## Tam Şema Örneği

```yaml
# Metadata & Layout
name: "my-api"
toolchain: "go1.25.0"
version: "file:.version"
version_pkg: "main.Version"
entry_point: "./cmd/api"
output_dir: "bin"

# Target Platforms
build_all: false
exact_name: true
platforms:
  - "current"

# Build Flags & Optimization
auto_install: true
strip_debug: true
trimpath: true
cgo_enabled: false
race: false
tags: ["prod"]
build_flags:
  - "-buildvcs=false"

# Build Profiles (craft build -P <name>)
profiles:
  release:
    output_dir: "dist/release"
    build_all: true
    exact_name: false
    tags: ["release"]
    build_flags:
      - "-buildvcs=false"

# Hot-Reload Watcher (craft dev)
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "testdata"]
    exclude_files: [".craft.yaml", ".version"]

# Asset Minification
minify:
  enabled: false
  extensions: [".html", ".css", ".js", ".json", ".svg"]
  dirs: ["public"]

# Lifecycle Hooks
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Build complete for {APP_NAME}'"
  pre_run:
    - "echo 'Starting {APP_NAME}...'"

# Task Runner (craft task <name> / craft t <name>)
commands:
  envs:
    DB_HOST: "localhost:5432"
  lint: "golangci-lint run ./..."
  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --host {DB_HOST} {ARGS}"
  ci:
    - "$lint"
    - "craft check"
```

---

## Alan Referansı

### 1. Meta Veri, Araç Zinciri ve Yollar

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | Çıktı ikilisinin temel adı. Derlemeler için gereklidir. |
| `toolchain` | `string` | `""` | Açık yama sürümüyle sabitlenmiş Go sürümü (ör. `go1.25.0` veya `1.25.0`). Boş bırakıldığında sistem Go kullanılır. |
| `entry_point` | `string` | `"."` | `main` paket yolu (`"."` veya `"./cmd/api"`). `./` öneki olmayan göreli dizinler otomatik olarak normalleştirilir. |
| `output_dir` | `string` | `"bin"` | Derlenen çıktıların yazılacağı hedef dizin. |
| `auto_install` | `bool` | `true` | Eksik modüller veya `go.sum` girdileri nedeniyle derleme başarısız olduğunda bir kez `go mod tidy` çalıştırır ve yeniden dener. |

---

### 2. Sürümleme ve LDFLAGS Enjeksiyonu

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | Statik dize, `file:<path>`, `file:<path>\|<key.path>` veya `in_go:<pkg>.<Var>`. |
| `version_pkg` | `string` | `""` | `-ldflags -X` enjeksiyonu için Go sembol yolu (ör. `main.Version`). Ayrıca `<version_pkg>_Date` değişkenini de enjekte eder. |

**Desteklenen `version` çıkarıcıları:**
- **Statik dize:** `"1.0.0"`
- **Ham metin dosyası:** `"file:.version"` (dosya içeriğini okur ve baş/son boşluklarını kırpar)
- **JSON / YAML anahtarı:** `"file:package.json|version"` veya `"file:meta.yaml|app.release.version"`
- **Go AST incelemesi:** `"in_go:./pkg/version.AppVersion"` (derleme yapmadan bir `const` veya `var` dize sabitini okur)

---

### 3. Hedef Platformlar

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64` ve `darwin/arm64` için eşzamanlı derleme yapar. |
| `platforms` | `[]string` | `["current"]` | Açık `os/arch` hedef listesi (`"current"`, ana makinenin `GOOS/GOARCH` değerine çözümlenir). `build_all: true` iken yok sayılır. |
| `exact_name` | `bool` | `false` | Çok hedefli derlemelerde bile `-<os>-<arch>` soneklerini kaldırır (Windows'ta `.exe` yine de eklenir). |

---

### 4. Derleyici Bayrakları ve Optimizasyon

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | Sembol tablolarını ve DWARF hata ayıklama bilgilerini soymak için `-ldflags` içine `-s -w` ekler. |
| `trimpath` | `bool` | `true` | İkili dosyalardan ana makine dosya sistemi yollarını kaldırmak için `-trimpath` geçer. |
| `cgo_enabled` | `bool` | `false` | `true` olduğunda `CGO_ENABLED=1`, `false` olduğunda `0` ayarlar. `-race`, `-msan` veya `-asan` etkinse otomatik olarak `1` zorlanır. |
| `race` | `bool` | `false` | `-race` bayrağını geçer (otomatik olarak CGO'yu etkinleştirir). |
| `tags` | `[]string` | `[]` | `-tags` içine birleştirilen Go derleme etiketleri. |
| `build_flags` | `[]string` | `[]` | Ek yerel `go build` bayrakları (ör. `["-buildvcs=false", "-gcflags=-N -l"]`). Craft varsayılanlarıyla temiz biçimde birleştirilir. |

---

### 5. Derleme Profilleri (`profiles`)

Profiller, `craft build -P <name>` veya `craft run -P <name>` ile seçildiğinde temel alanları geçersiz kılar.

| Profil Alanı | Tür | Davranış |
| :--- | :--- | :--- |
| `name` | `string` | Boş değilse ikili dosya adını geçersiz kılar. |
| `output_dir` | `string` | Boş değilse çıktı dizinini geçersiz kılar. |
| `build_all` | `bool` | `true` olduğunda tam matris derlemesini etkinleştirir. |
| `platforms` | `[]string` | Boş değilse `platforms` listesini geçersiz kılar. |
| `exact_name` | `bool` | `true` olduğunda `exact_name` ayarını etkinleştirir. |
| `tags` | `[]string` | Profil etiketlerini temel `tags` listesine ekler. |
| `build_flags` | `[]string` | Profil bayraklarını temel `build_flags` listesine ekler. |

---

### 6. Geliştirme İzleyicisi (`dev.watch`)

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | Dosya değişikliklerinden sonra yeniden derlemeden önce milisaniye cinsinden debounce penceresi. |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | Yeniden derlemeyi tetikleyen dosya uzantıları (baştaki nokta isteğe bağlıdır). |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | İzleyici tarafından atlanan dizin adları veya göreli yollar. |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | İzleyici tarafından yok sayılan dosya adları veya sonekler. |

---

### 7. Varlık Küçültücü (`minify`)

| Alan | Tür | Varsayılan | Açıklama |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | Derleme öncesinde küçültmeyi etkinleştirir. |
| `dirs` | `[]string` | `[]` | `<dir>_min` dizinine yansıtılacak kaynak dizinler. |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | Sıkıştırılan dosya türleri; `dirs` içindeki diğer tüm dosyalar `io.Copy` ile olduğu gibi aktarılır. |

---

### 8. Yaşam Döngüsü Kancaları (`scripts`) ve Özel Görevler (`commands`)

- **`scripts`**: `pre_build`, `post_build`, `pre_run` ve `post_run` kancalarını destekler. Her biri geçerli herhangi bir görev biçimini (dize, adım dizisi, işletim sistemi haritası, `$` referansı) kabul eder.
- **`commands`**: `craft task <name>` / `craft t <name>` (ve global olarak `craft task -g <project> <name>`) ile çalıştırılan kullanıcı tanımlı görevler. Tam söz dizimi, makrolar ve global görevler için [Görev Çalıştırıcısı Rehberi](#core-features/task-runner) belgesine bakın.

---

## İlgili Rehberler

- [CLI Referansı](#cli-reference) — Bayrak geçersiz kılmaları ve komut kullanımı.
- [Görev Çalıştırıcısı Rehberi](#core-features/task-runner) — Görevler, makrolar, kancalar ve `craft global`.
- [Araç Zinciri İzolasyonu](#core-features/toolchain) — Go sürümlerini sabitleme ve doğrulama.
