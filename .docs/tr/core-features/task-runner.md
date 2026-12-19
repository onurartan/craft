# Görev Çalıştırıcısı ve Global Görevler

Craft, `.craft.yaml` içindeki `commands:` altında yapılandırılan çapraz platformlu bir görev çalıştırıcısı içerir. Görevler, geçici Makefile ve kabuk betiklerinin yerini Linux, macOS ve Windows genelinde tutarlı bir söz dizimiyle alır — ve yerel olarak ya da `craft global` aracılığıyla herhangi bir dizinden çağrılabilir.

---

## 1. Görev Tanımlama

Görevleri `.craft.yaml` içindeki `commands:` altında tanımlayın. Craft dört görev biçimini destekler:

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

## 2. Görevleri Çalıştırma (`craft task` / `craft t`)

`craft task` veya kısa adı `craft t` komutunu kullanın:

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

### `craft run` ve Yerleşik Komutlardan Ayrım
- `craft task` **yalnızca** `commands:` altında tanımlı görevleri çalıştırır. Bilinmeyen görev adları anında sıfır dışı çıkış koduyla başarısız olur ve asla Go derlemesi tetiklemez.
- `craft run`, Go ikili dosyanızı derler ve çalıştırır. Yanlışlıkla `commands:` altındaki bir girdiyle eşleşen `craft run <task-name>` çağırırsanız, Craft bunu reddeder ve sizi `craft task <name>` (`craft t <name>`) komutuna yönlendirir. Aynı ada sahip bir argümanı doğrudan Go ikilinize iletmek için `--` ile ayırın (`craft run -- migrate`).
- Görev adından sonraki tüm bayraklar (ör. `--force`, `--port 8080`, `-v`) dokunulmadan göreve iletilir.

---

## 3. Görev Bileşimi (`$`)

Başka bir görevi (boşluk içeren iç içe görevler dahil) yeniden kullanmak için adımın başına `$` ekleyin. Döngüsel veya aşırı derin zincirler 4. derinlikte reddedilir.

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

## 4. Ortam Değişkenleri (`commands.envs`)

Paylaşılan görev ortam değişkenlerini `commands.envs` altında tanımlayın. Bunlar her görevin işletim sistemi ortamına enjekte edilir **ve** `{VAR_NAME}` makroları olarak sunulur:

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. Makrolar

Craft, komut dizesini ana kabuğa (Unix'te `sh -c`, Windows'ta `cmd /C`) iletmeden önce `{MACRO}` yer tutucularını genişletir. `commands.envs` içindeki kullanıcı değişkenleri yerleşik makrolara göre önceliklidir.

| Makro | Değer |
| :--- | :--- |
| `{OS}` | Ana makine `runtime.GOOS` (`linux`, `darwin`, `windows`) |
| `{ARCH}` | Ana makine `runtime.GOARCH` (`amd64`, `arm64`, vb.) |
| `{SRC_DIR}` | Proje `entry_point` değeri |
| `{OUT_DIR}` | Proje `output_dir` değeri |
| `{APP_NAME}` | Proje `name` değeri |
| `{WORKSPACE_ROOT}` | Hedef proje kök dizini (ileri eğik çizgilerle) |
| `{CALLER_DIR}` | Kullanıcının `craft task` komutunu çağırdığı dizin (`CRAFT_CALLER_DIR` olarak da dışa aktarılır) |
| `{TIMESTAMP}` | Geçerli zaman damgası (`YYYYMMDD_HHMM`) |
| `{GIT_COMMIT}` | Hedef proje kökünden kısa `HEAD` commit özeti (yalnızca kullanıldığında tembel olarak değerlendirilir) |
| `{ARGS}` | Görev adından sonra geçirilen argümanlar/bayraklar, olduğu gibi |

> [!NOTE]
> - Tek dizelik görevlerde `{ARGS}` belirtilmezse CLI argümanları otomatik olarak komutun sonuna eklenir.
> - Bileşik adım dizilerinde CLI argümanları yalnızca açıkça `{ARGS}` içeren adımlara geçirilir.
> - `{ARGS}` değerleri **asla** otomatik olarak mutlak yollara dönüştürülmez; bayraklar ve URL'ler bozulmadan korunur.

### `{APP_BIN_PATH}` Makrosu
Proje ikili yolunu işletim sistemleri genelinde temiz biçimde çözümler:
- `{APP_BIN_PATH}` — Önce geçerli hedefi derler, ardından ikili yolunu yerleştirir.
- `{APP_BIN_PATH:NOBUILD}` — Derleme tetiklemeden ikili yolunu yerleştirir.
- `{APP_BIN_PATH:linux/amd64}` veya `{APP_BIN_PATH:NOBUILD:windows/amd64}` — Belirli bir platform hedefini çözümler.

---

## 6. Global Görevler (`craft global` ve `craft task -g`)

Bir Craft projesini bir kez kaydederek görevlerini **herhangi bir dizinden** — `.craft.yaml` bulunmayan dizinlerden bile — çalıştırabilirsiniz. Hedef projenin kendi `.craft.yaml` dosyası her zaman tek doğruluk kaynağı olarak kalır; Craft görev tanımlarını asla önbelleğe almaz veya kopyalamaz.

### Projeleri Kaydetme ve Yönetme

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

Kayıt defteri meta verileri `~/.craft/projects.yaml` içinde saklanır (sürümlenmiş liste şeması, atomik yazım).

### Global Görevleri Çalıştırma

`-g` / `--project` (ve isteğe bağlı olarak `--path`) bayraklarını görev adından **önce** verin:

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### Çalıştırma Bağlamı Garantileri
`craft task -g <project> <task>` çalıştırıldığında:
1. **Çalışma dizini (`cmd.Dir`)** her zaman **hedef proje köküdür**; böylece göreli betikler, sanal ortamlar (`uv`) ve `.env` dosyaları güvenilir biçimde çözümlenir.
2. **`CRAFT_CALLER_DIR`** (ve `{CALLER_DIR}`), Craft'ı çağırdığınız dizine ayarlanır; böylece betikler gerektiğinde çağırana göreli dosyalara açıkça başvurabilir.
3. **Araç Zinciri ve Ortam Değişkenleri** kesinlikle çağıranın dizininden değil, **hedef projenin** `.craft.yaml` dosyasından alınır.
4. **Yinelenen proje adları**:
   - Etkileşimli bir terminalde (TTY), Craft her projenin yolunu ve `ok`/`missing` durumunu gösteren klavye destekli bir seçici açar (`↑`/`↓` veya `j`/`k`, seçmek için `Enter`, iptal için `Esc`/`Ctrl+C`).
   - TTY olmayan ortamlarda (pipe, CI, `< /dev/null`), Craft asla girdi bekleyerek takılmaz; tüm aday yolları yazdırır ve `--path` ipucuyla sıfır dışı çıkış kodu döndürür.

---

## 7. Derleme ve Çalıştırma Yaşam Döngüsü Kancaları (`scripts`)

`scripts:` bloğunu kullanarak görevleri `craft build`, `craft run`, `craft irun` ve `craft dev` akışlarına bağlayın:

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

**`craft build` sırasındaki yürütme sırası:**
1. `pre_build`
2. Varlık küçültme (`minify.enabled: true` ise)
3. Derleme (etkinse `auto_install` yeniden denemesiyle)
4. `post_build` (yalnızca tüm hedefler başarılı olduğunda çalışır)

`craft dev` modunda `pre_build` ve `post_build` her yeniden yükleme döngüsünde de çalışır.
