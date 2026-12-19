(function () {
  const STORAGE_KEY = 'craft-lang';

  const LANGUAGES = [
    { code: 'en', short: 'EN', name: 'English' },
    { code: 'tr', short: 'TR', name: 'Türkçe' },
    { code: 'zh', short: 'ZH', name: '简体中文' },
    { code: 'es', short: 'ES', name: 'Español' },
    { code: 'de', short: 'DE', name: 'Deutsch' },
    { code: 'ja', short: 'JA', name: '日本語' }
  ];

  const VALID_CODES = new Set(LANGUAGES.map((l) => l.code));

  function getLang() {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved && VALID_CODES.has(saved)) return saved;
    } catch (_) {}
    const match = document.cookie.match(/(?:^|;\s*)craft-lang=([a-z]{2})/);
    if (match && VALID_CODES.has(match[1])) return match[1];
    return 'en';
  }

  function setLang(code) {
    const next = VALID_CODES.has(code) ? code : 'en';
    try {
      localStorage.setItem(STORAGE_KEY, next);
    } catch (_) {}
    document.cookie = `${STORAGE_KEY}=${next}; path=/; max-age=31536000; SameSite=Lax`;
    document.documentElement.lang = next;
    return next;
  }

  const TRANSLATIONS = {
    en: {
      theme: { system: 'System', light: 'Light', dark: 'Dark', label: 'Theme' },
      lang: { label: 'Language' },
      home: {
        title: 'Craft — Go Build Tool & Task Runner',
        nav: {
          features: 'Features',
          workflows: 'Workflows',
          configuration: 'Configuration',
          docs: 'Docs',
          changelog: 'Changelog',
          readDocs: 'Read Docs'
        },
        hero: {
          badge: 'Craft v1.0.0 is now available',
          line1: 'The Modern Engine',
          line2: 'for Go Developers.',
          subtitle: 'A declarative build tool and task runner for Go. Manage pinned toolchains, cross-compilation, hot reload, and local or global tasks from a single <code>.craft.yaml</code>.',
          copy: 'Copy',
          copied: 'Copied'
        },
        quickStart: {
          title: 'Quick Start',
          desc: 'Adopt Craft in an existing Go module with <code>craft init</code>, or scaffold a fresh service in seconds.',
          step1: '# 1. Initialize .craft.yaml (or run `craft create`)',
          step2: '# 2. Build and run with native Go flag support',
          step3: '# 3. Start hot-reload development'
        },
        ecosystem: {
          heading: 'The Ecosystem',
          pkgTitle: 'Smart Package Manager',
          pkgDesc: 'Add, remove, install, and sync Go modules with registry aliases (<code>gh:</code>, <code>gl:</code>, <code>x:</code>, <code>in:</code>) and clear dependency summaries.',
          hotTitle: 'Hot-Reload Engine',
          hotDesc: 'Run <code>craft dev</code> to watch your source files and restart automatically on save, including newly created folders and custom hooks.',
          errTitle: 'Smart Error Parser',
          errDesc: 'Turns Go compiler errors into clear file-and-line diagnostics with helpful hints. Pass <code>--verbose</code> anytime for raw output.',
          scriptTitle: 'Inline Scripting',
          scriptDesc: 'Run standalone <code>.go</code> scripts with automatic dependency resolution and caching — no <code>go.mod</code> setup required.',
          tcTitle: 'Interactive Toolchain Manager',
          tcDesc: 'Pin exact Go versions per project with automatic downloads, checksum verification, and isolated builds across your team.',
          minTitle: 'Asset Minifier',
          minDesc: 'Compress HTML, CSS, JS, SVG, and JSON during builds with no Node.js required.'
        },
        workflows: {
          heading: 'Built for Everyday Go Workflows',
          subtitle: 'One-step build &amp; run, global project tasks, full native <code>go</code> flag support, and environment diagnostics out of the box.',
          tabRun: 'craft run',
          tabGlobal: 'Global Tasks (-g)',
          tabFlags: 'Native Go Flags',
          tabDoctor: 'craft doctor',
          runTitle: 'Build &amp; Run in One Step',
          runDesc: 'Compile and run your Go app with clean, quiet status output. Passing debug flags like <code>-race</code> keeps your release binary safe without extra setup.',
          globalTitle: 'Run Project Tasks from Anywhere',
          globalDesc: 'Register a project once with <code>craft global add</code> and invoke its tasks from any directory — no switching folders, no copying scripts.',
          globalComment1: '# Register once inside your project',
          globalComment2: '# Run from any folder',
          flagsTitle: 'Full Native Go Compatibility',
          flagsDesc: 'Use the Go flags you already know directly with Craft, or run any standard <code>go</code> subcommand through your pinned toolchain via <code>craft go</code>.',
          doctorTitle: 'Instant Environment Diagnostics',
          doctorDesc: 'Inspect your system Go, pinned toolchain, <code>go.mod</code>, and <code>go.work</code> in one command so version mismatches never catch you off guard.'
        },
        explorer: {
          heading: 'Inside <code>.craft.yaml</code>',
          subtitle: 'Click any section below to see what it controls in your Go workflow.',
          metadataTitle: 'Project &amp; Pinned Toolchain',
          metadataDesc: 'Set your binary name, entry point, output folder, and Go version in one place so every teammate builds identically.',
          toolchainDesc: 'Pin an exact Go version (e.g. <code>go1.25.0</code>). Craft downloads, verifies, and isolates it automatically.',
          autoInstallDesc: 'Automatically resolves missing Go modules on build failures so you stay focused on code.',
          versionTitle: 'Versioning &amp; Injection',
          versionDesc: 'Read your app version from a file, JSON/YAML key, or Go constant and inject it at build time automatically.',
          versionFileLabel: 'File or JSON/YAML (<code>file:</code>)',
          versionGoLabel: 'Go Constant (<code>in_go:</code>)',
          optTitle: 'Compiler Flags',
          optDesc: 'Simple toggles for common build flags, plus <code>build_flags</code> for any extra native <code>go build</code> arguments.',
          stripDesc: 'Produces smaller, reproducible binaries without host machine paths.',
          tagsDesc: 'Persist flags like <code>-buildvcs=false</code> or <code>-gcflags</code> in YAML and override anytime from the CLI.',
          platformsTitle: 'Cross-Compilation',
          platformsDesc: 'List your target <code>os/arch</code> pairs and Craft builds them in parallel — no manual <code>GOOS</code>/<code>GOARCH</code> loops.',
          platformsBox: 'Set <code>build_all: true</code> to build for Linux, Windows, and macOS (AMD64 &amp; ARM64) in one command, or override with <code>craft build -p linux/arm64</code>.',
          minifyTitle: 'Built-In Asset Minification',
          minifyDesc: 'Compress HTML, CSS, JS, SVG, and JSON into a <code>_min</code> folder during build — ready for <code>//go:embed</code> with no Node.js needed.',
          devTitle: 'Hot-Reload Watcher',
          devDesc: 'Watches your source files and restarts the app automatically on save, including newly created packages and custom hooks.',
          scriptsTitle: 'Lifecycle Hooks',
          scriptsDesc: 'Attach code generation, asset builds, or packaging steps directly to build and run events.',
          preBuildDesc: 'Runs before compilation.',
          postBuildDesc: 'Runs after a clean build.',
          preRunDesc: 'Runs before starting the app.',
          postRunDesc: 'Runs after the app exits.',
          commandsTitle: 'Task Runner &amp; Global Tasks',
          commandsDesc: 'Define project tasks once and run them locally with <code>craft task</code> (<code>craft t</code>) or from any folder with <code>craft t -g &lt;project&gt;</code>.',
          commandsLink: 'Read the Task Runner Guide →',
          profilesTitle: 'Build Profiles',
          profilesDesc: 'Switch between local, staging, and release settings with a single <code>-P</code> flag instead of maintaining separate scripts.'
        },
        cta: {
          heading: 'Predictable Go builds from one config file.',
          subtitle: 'Open source under the MIT license. Works on Linux, macOS, and Windows with zero external runtime dependencies.',
          readDocs: 'Read the Documentation',
          starGithub: 'Star on GitHub'
        },
        footer: {
          tagline: 'Go build tool &amp; task runner · MIT License',
          docs: 'Docs',
          changelog: 'Changelog'
        }
      },
      docs: {
        title: 'Craft Documentation',
        docsBadge: 'Docs',
        searchTrigger: 'Search docs...',
        backHome: 'Back to Home',
        deprecated: 'Deprecated',
        notFoundTitle: 'Documentation not found',
        notFoundDesc: 'Unable to load documentation files. Please verify the <code>.docs</code> directory is reachable.',
        syncError: 'Failed to sync repository.',
        groups: {
          overview: 'Overview',
          features: 'Features'
        },
        items: {
          'getting-started.md': 'Getting Started',
          'changelog.md': 'Changelog',
          'architecture.md': 'Architecture',
          'cli-reference.md': 'CLI Reference',
          'configuration': 'Configuration',
          'configuration/commands.md': 'Commands & Tasks',
          'core-features': 'Core Features',
          'core-features/toolchain.md': 'Toolchain Isolation',
          'core-features/hot-reload.md': 'Hot Reload',
          'core-features/asset-minification.md': 'Asset Minifier',
          'core-features/package-management.md': 'Package Management',
          'core-features/scaffolding.md': 'Scaffolding',
          'core-features/task-runner.md': 'Task Runner',
          'advanced': 'Advanced',
          'advanced/error-parser.md': 'Error Parser',
          'advanced/inline-scripting.md': 'Inline Scripting',
          'advanced/ui-system-design.md': 'UI System Design'
        },
        search: {
          placeholder: 'Search documentation...',
          askAI: 'Ask AI',
          aiActive: 'AI On',
          aiReady: 'AI Ready',
          aiLoading: 'Loading AI...',
          aiDownloading: 'Downloading semantic model...',
          aiInitializing: 'Initializing engine...',
          aiFetchingDocs: 'Loading docs...',
          aiIndexing: 'Indexing sections',
          aiLoadingCache: 'Loading cached index...',
          aiSearching: 'Searching...',
          aiError: 'AI search failed — showing instant matches.',
          aiBanner: '<strong>Local Semantic Search:</strong> Runs offline in your browser with hybrid keyword + vector ranking. Instant results show right away while embeddings load.',
          instantBadge: 'INSTANT',
          aiBadge: 'AI',
          emptyPrompt: 'Start typing to search across all documents.',
          noResults: 'No results found for',
          titleMatch: 'Matches document title',
          enterHint: 'Enter to open · ↑↓ navigate'
        }
      }
    },

    tr: {
      theme: { system: 'Sistem', light: 'Açık', dark: 'Koyu', label: 'Tema' },
      lang: { label: 'Dil' },
      home: {
        title: 'Craft — Go Derleme Aracı ve Görev Çalıştırıcı',
        nav: {
          features: 'Özellikler',
          workflows: 'İş Akışları',
          configuration: 'Yapılandırma',
          docs: 'Dokümanlar',
          changelog: 'Değişiklik Günlüğü',
          readDocs: 'Dokümanları Oku'
        },
        hero: {
          badge: 'Craft v1.0.0 yayında',
          line1: 'Go Geliştiricileri İçin',
          line2: 'Modern Motor.',
          subtitle: 'Go için bildirimsel bir derleme aracı ve görev çalıştırıcı. Sabitlenmiş toolchain sürümlerini, çapraz derlemeyi, hot reload akışını ve yerel ya da global görevleri tek bir <code>.craft.yaml</code> dosyasından yönetin.',
          copy: 'Kopyala',
          copied: 'Kopyalandı'
        },
        quickStart: {
          title: 'Hızlı Başlangıç',
          desc: 'Mevcut bir Go modülünde <code>craft init</code> ile Craft kullanmaya başlayın ya da saniyeler içinde yeni bir proje oluşturun.',
          step1: '# 1. .craft.yaml oluşturun (veya `craft create` çalıştırın)',
          step2: '# 2. Yerel Go flag desteğiyle derleyip çalıştırın',
          step3: '# 3. Hot-reload geliştirme modunu başlatın'
        },
        ecosystem: {
          heading: 'Ekosistem',
          pkgTitle: 'Akıllı Paket Yöneticisi',
          pkgDesc: 'Kayıt kısayolları (<code>gh:</code>, <code>gl:</code>, <code>x:</code>, <code>in:</code>) ve net bağımlılık özetleriyle Go modüllerini ekleyin, kaldırın, kurun ve senkronize edin.',
          hotTitle: 'Hot-Reload Motoru',
          hotDesc: '<code>craft dev</code> ile kaynak dosyalarınızı izleyin; yeni klasörler ve özel hook’lar dahil her kayıtta uygulamanız otomatik yeniden başlasın.',
          errTitle: 'Akıllı Hata Ayrıştırıcı',
          errDesc: 'Go derleyici hatalarını dosya, satır ve çözüm ipuçlarıyla okunaklı hale getirir. Ham çıktı için istediğiniz zaman <code>--verbose</code> kullanın.',
          scriptTitle: 'Satır İçi Go Script’leri',
          scriptDesc: '<code>go.mod</code> kurulumu gerekmeden tek başına duran <code>.go</code> script’lerini otomatik bağımlılık çözümü ve önbellekleme ile çalıştırın.',
          tcTitle: 'Etkileşimli Toolchain Yöneticisi',
          tcDesc: 'Her proje için kesin Go sürümünü sabitleyin; otomatik indirme, doğrulama ve izole derleme ile tüm ekipte aynı sonucu alın.',
          minTitle: 'Varlık Küçültücü (Minifier)',
          minDesc: 'Node.js gerekmeden derleme sırasında HTML, CSS, JS, SVG ve JSON dosyalarınızı sıkıştırın.'
        },
        workflows: {
          heading: 'Günlük Go İş Akışları İçin Tasarlandı',
          subtitle: 'Tek adımda derle &amp; çalıştır, her dizinden global görevler, eksiksiz yerel <code>go</code> flag desteği ve tek komutta ortam tanılama.',
          tabRun: 'craft run',
          tabGlobal: 'Global Görevler (-g)',
          tabFlags: 'Yerel Go Flag’leri',
          tabDoctor: 'craft doctor',
          runTitle: 'Tek Adımda Derle ve Çalıştır',
          runDesc: 'Go uygulamanızı sade ve temiz bir çıktıyla derleyip çalıştırın. <code>-race</code> gibi hata ayıklama flag’leri verirken mevcut release çıktınız korunur.',
          globalTitle: 'Proje Görevlerini Her Yerden Çalıştırın',
          globalDesc: 'Projenizi bir kez <code>craft global add</code> ile kaydedin; klasör değiştirmeden veya script kopyalamadan herhangi bir dizinden görevlerini çalıştırın.',
          globalComment1: '# Proje dizininde bir kez kaydedin',
          globalComment2: '# Herhangi bir klasörden çalıştırın',
          flagsTitle: 'Tam Yerel Go Uyumluluğu',
          flagsDesc: 'Bildiğiniz tüm <code>go</code> flag’lerini doğrudan Craft ile kullanın ya da <code>craft go</code> ile standart Go alt komutlarını sabitlenmiş sürümle çalıştırın.',
          doctorTitle: 'Anında Ortam Tanılama',
          doctorDesc: 'Sistem Go sürümünüzü, sabitlenmiş toolchain’i, <code>go.mod</code> ve <code>go.work</code> dosyalarını tek komutta görün; sürüm çakışmalarını önceden yakalayın.'
        },
        explorer: {
          heading: '<code>.craft.yaml</code> Yapısı',
          subtitle: 'Aşağıdaki bölümlere tıklayarak iş akışınızda neyi yönettiğini inceleyin.',
          metadataTitle: 'Proje ve Sabitlenmiş Toolchain',
          metadataDesc: 'Binary adını, giriş noktasını, çıktı klasörünü ve Go sürümünü tek yerde tanımlayın; ekipteki herkes birebir aynı derlemeyi alsın.',
          toolchainDesc: 'Kesin bir Go sürümü belirleyin (örn. <code>go1.25.0</code>). Craft sürümü otomatik indirir, doğrular ve izole eder.',
          autoInstallDesc: 'Eksik Go modüllerini derleme hatasında otomatik tamamlayarak akışınızı kesintiye uğratmaz.',
          versionTitle: 'Sürümleme ve Enjeksiyon',
          versionDesc: 'Uygulama sürümünüzü bir dosyadan, JSON/YAML anahtarından veya Go sabitinden okuyup derleme anında otomatik enjekte edin.',
          versionFileLabel: 'Dosya veya JSON/YAML (<code>file:</code>)',
          versionGoLabel: 'Go Sabiti (<code>in_go:</code>)',
          optTitle: 'Derleyici Bayrakları',
          optDesc: 'Sık kullanılan derleme seçenekleri için sade anahtarlar ve ek yerel <code>go build</code> argümanları için <code>build_flags</code>.',
          stripDesc: 'Makine yolları olmadan daha küçük ve tekrarlanabilir binary’ler üretir.',
          tagsDesc: '<code>-buildvcs=false</code> veya <code>-gcflags</code> gibi flag’leri YAML’da saklayın, istediğinizde CLI’dan geçersiz kılın.',
          platformsTitle: 'Çapraz Derleme',
          platformsDesc: 'Hedef <code>os/arch</code> çiftlerini listeleyin; Craft elle <code>GOOS</code>/<code>GOARCH</code> döngüsü yazmadan hepsini paralel derlesin.',
          platformsBox: 'Tek komutta Linux, Windows ve macOS (AMD64 &amp; ARM64) derlemek için <code>build_all: true</code> kullanın veya <code>craft build -p linux/arm64</code> ile geçersiz kılın.',
          minifyTitle: 'Yerleşik Varlık Küçültme',
          minifyDesc: 'Derleme sırasında HTML, CSS, JS, SVG ve JSON dosyalarını <code>_min</code> klasörüne sıkıştırın — Node.js olmadan <code>//go:embed</code> için hazır.',
          devTitle: 'Hot-Reload İzleyici',
          devDesc: 'Kaynak dosyalarınızı izler, yeni eklenen paketler ve özel hook’lar dahil her kayıtta uygulamayı otomatik yeniden başlatır.',
          scriptsTitle: 'Yaşam Döngüsü Hook’ları',
          scriptsDesc: 'Kod üretimi, varlık derleme veya paketleme adımlarını doğrudan derleme ve çalıştırma olaylarına bağlayın.',
          preBuildDesc: 'Derlemeden önce çalışır.',
          postBuildDesc: 'Başarılı derlemeden sonra çalışır.',
          preRunDesc: 'Uygulama başlamadan önce çalışır.',
          postRunDesc: 'Uygulama kapandıktan sonra çalışır.',
          commandsTitle: 'Görev Çalıştırıcı ve Global Görevler',
          commandsDesc: 'Proje görevlerini bir kez tanımlayın; yerelde <code>craft task</code> (<code>craft t</code>) ile, herhangi bir dizinden ise <code>craft t -g &lt;proje&gt;</code> ile çalıştırın.',
          commandsLink: 'Görev Çalıştırıcı Rehberini Oku →',
          profilesTitle: 'Derleme Profilleri',
          profilesDesc: 'Ayrı script’ler tutmak yerine tek bir <code>-P</code> bayrağıyla yerel, staging ve release ayarları arasında geçiş yapın.'
        },
        cta: {
          heading: 'Tek yapılandırma dosyasından öngörülebilir Go derlemeleri.',
          subtitle: 'MIT lisansı altında açık kaynak. Linux, macOS ve Windows üzerinde harici çalışma zamanı bağımlılığı olmadan çalışır.',
          readDocs: 'Dokümantasyonu Oku',
          starGithub: 'GitHub’da Yıldızla'
        },
        footer: {
          tagline: 'Go derleme aracı ve görev çalıştırıcı · MIT Lisansı',
          docs: 'Dokümanlar',
          changelog: 'Değişiklik Günlüğü'
        }
      },
      docs: {
        title: 'Craft Dokümantasyonu',
        docsBadge: 'Dokümanlar',
        searchTrigger: 'Dokümanlarda ara...',
        backHome: 'Ana Sayfaya Dön',
        deprecated: 'Kullanımdan Kaldırıldı',
        notFoundTitle: 'Dokümantasyon bulunamadı',
        notFoundDesc: 'Dokümantasyon dosyaları yüklenemedi. Lütfen <code>.docs</code> klasörünün erişilebilir olduğundan emin olun.',
        syncError: 'Depo senkronize edilemedi.',
        groups: {
          overview: 'Genel Bakış',
          features: 'Özellikler'
        },
        items: {
          'getting-started.md': 'Başlangıç',
          'changelog.md': 'Değişiklik Günlüğü',
          'architecture.md': 'Mimari',
          'cli-reference.md': 'CLI Referansı',
          'configuration': 'Yapılandırma',
          'configuration/commands.md': 'Komutlar ve Görevler',
          'core-features': 'Temel Özellikler',
          'core-features/toolchain.md': 'Toolchain İzolasyonu',
          'core-features/hot-reload.md': 'Hot Reload',
          'core-features/asset-minification.md': 'Varlık Küçültücü',
          'core-features/package-management.md': 'Paket Yönetimi',
          'core-features/scaffolding.md': 'Proje İskeleti',
          'core-features/task-runner.md': 'Görev Çalıştırıcı',
          'advanced': 'Gelişmiş',
          'advanced/error-parser.md': 'Hata Ayrıştırıcı',
          'advanced/inline-scripting.md': 'Satır İçi Script’ler',
          'advanced/ui-system-design.md': 'Arayüz Sistemi Tasarımı'
        },
        search: {
          placeholder: 'Dokümantasyonda ara...',
          askAI: 'AI ile Ara',
          aiActive: 'AI Açık',
          aiReady: 'AI Hazır',
          aiLoading: 'AI Yükleniyor...',
          aiDownloading: 'Anlamsal model indiriliyor...',
          aiInitializing: 'Motor hazırlanıyor...',
          aiFetchingDocs: 'Dokümanlar yükleniyor...',
          aiIndexing: 'Bölümler indeksleniyor',
          aiLoadingCache: 'Önbellekten yükleniyor...',
          aiSearching: 'Aranıyor...',
          aiError: 'AI araması başlatılamadı — anlık eşleşmeler gösteriliyor.',
          aiBanner: '<strong>Yerel Anlamsal Arama:</strong> Tarayıcınızda çevrimdışı olarak hibrit anahtar kelime + vektör sıralaması kullanır. Model yüklenirken anlık sonuçlar hemen gösterilir.',
          instantBadge: 'ANLIK',
          aiBadge: 'AI',
          emptyPrompt: 'Tüm dokümanlarda aramak için yazmaya başlayın.',
          noResults: 'Şunun için sonuç bulunamadı:',
          titleMatch: 'Doküman başlığıyla eşleşiyor',
          enterHint: 'Enter ile aç · ↑↓ gezin'
        }
      }
    },

    zh: {
      theme: { system: '跟随系统', light: '浅色', dark: '深色', label: '主题' },
      lang: { label: '语言' },
      home: {
        title: 'Craft — Go 构建工具与任务运行器',
        nav: {
          features: '特性',
          workflows: '工作流',
          configuration: '配置',
          docs: '文档',
          changelog: '更新日志',
          readDocs: '阅读文档'
        },
        hero: {
          badge: 'Craft v1.0.0 现已发布',
          line1: '面向 Go 开发者的',
          line2: '现代构建引擎。',
          subtitle: '面向 Go 的声明式构建工具与任务运行器。通过单个 <code>.craft.yaml</code> 管理固定工具链、交叉编译、热重载以及本地或全局任务。',
          copy: '复制',
          copied: '已复制'
        },
        quickStart: {
          title: '快速开始',
          desc: '在现有 Go 模块中运行 <code>craft init</code> 引入 Craft，或数秒内脚手架创建新服务。',
          step1: '# 1. 初始化 .craft.yaml（或运行 `craft create`）',
          step2: '# 2. 原生支持 Go 参数进行构建与运行',
          step3: '# 3. 启动热重载开发模式'
        },
        ecosystem: {
          heading: '核心生态',
          pkgTitle: '智能包管理',
          pkgDesc: '支持短别名（<code>gh:</code>、<code>gl:</code>、<code>x:</code>、<code>in:</code>）和清晰的依赖变更摘要，轻松添加、移除、安装与同步 Go 模块。',
          hotTitle: '热重载引擎',
          hotDesc: '运行 <code>craft dev</code> 监听源码文件变更，保存即自动重建并重启，同时覆盖新建目录与自定义钩子。',
          errTitle: '智能错误解析器',
          errDesc: '将 Go 编译器错误整理为清晰的文件行号诊断与修复提示；随时可通过 <code>--verbose</code> 查看原始输出。',
          scriptTitle: '内联 Go 脚本',
          scriptDesc: '直接运行独立的 <code>.go</code> 脚本，自动解析并缓存依赖，无需初始化 <code>go.mod</code>。',
          tcTitle: '交互式工具链管理',
          tcDesc: '按项目固定精确的 Go 版本，自动下载、校验哈希并隔离构建环境，确保团队构建一致。',
          minTitle: '静态资源压缩',
          minDesc: '无需 Node.js，在构建阶段自动压缩 HTML、CSS、JS、SVG 与 JSON 文件。'
        },
        workflows: {
          heading: '为日常 Go 开发工作流而生',
          subtitle: '一步构建运行、跨目录全局任务、完整的原生 <code>go</code> 参数透传与开箱即用的环境诊断。',
          tabRun: 'craft run',
          tabGlobal: '全局任务 (-g)',
          tabFlags: '原生 Go 参数',
          tabDoctor: 'craft doctor',
          runTitle: '一步完成构建与运行',
          runDesc: '以简洁安静的状态输出编译并运行 Go 应用。传入 <code>-race</code> 等调试参数时不会覆盖正式构建产物。',
          globalTitle: '随时随地运行项目任务',
          globalDesc: '在项目中执行一次 <code>craft global add</code> 注册后，即可在任意目录直接调用任务，无需切换路径或复制脚本。',
          globalComment1: '# 在项目根目录注册一次',
          globalComment2: '# 在任意目录直接运行',
          flagsTitle: '完整兼容原生 Go',
          flagsDesc: '直接在 Craft 中传递熟悉的 <code>go</code> 参数，或通过 <code>craft go</code> 使用项目固定工具链执行任意标准 Go 子命令。',
          doctorTitle: '即时环境诊断',
          doctorDesc: '一条命令检查系统 Go、项目固定工具链、<code>go.mod</code> 与 <code>go.work</code>，提前发现版本冲突。'
        },
        explorer: {
          heading: '深入 <code>.craft.yaml</code>',
          subtitle: '点击左侧任意配置区块，查看它在工作流中的作用。',
          metadataTitle: '项目与固定工具链',
          metadataDesc: '在一处声明二进制名称、入口路径、输出目录和 Go 版本，让每位成员获得一致的构建结果。',
          toolchainDesc: '固定精确 Go 版本（如 <code>go1.25.0</code>），Craft 自动下载、校验并隔离运行环境。',
          autoInstallDesc: '构建遇到缺失模块时自动补齐依赖，减少中断。',
          versionTitle: '版本号与编译注入',
          versionDesc: '自动从文件、JSON/YAML 键或 Go 常量读取版本号并在编译期注入二进制文件。',
          versionFileLabel: '文件或 JSON/YAML（<code>file:</code>）',
          versionGoLabel: 'Go 常量（<code>in_go:</code>）',
          optTitle: '编译器标志',
          optDesc: '常用构建选项提供简洁开关，<code>build_flags</code> 支持任意额外的原生 <code>go build</code> 参数。',
          stripDesc: '移除调试符号与本机路径，生成更小、可复现的二进制文件。',
          tagsDesc: '在 YAML 中持久化 <code>-buildvcs=false</code> 或 <code>-gcflags</code> 等标志，并可随时通过命令行覆盖。',
          platformsTitle: '交叉编译',
          platformsDesc: '列出目标 <code>os/arch</code> 组合即可并行编译，告别手写 <code>GOOS</code>/<code>GOARCH</code> 循环。',
          platformsBox: '设置 <code>build_all: true</code> 一键构建 Linux、Windows 与 macOS（AMD64 &amp; ARM64），或使用 <code>craft build -p linux/arm64</code> 覆盖。',
          minifyTitle: '内置资源压缩',
          minifyDesc: '构建时自动将 HTML、CSS、JS、SVG 与 JSON 压缩到 <code>_min</code> 目录，可直接配合 <code>//go:embed</code> 使用。',
          devTitle: '热重载监听器',
          devDesc: '持续监听源码并在保存后自动重启应用，支持新增目录与生命周期钩子。',
          scriptsTitle: '生命周期钩子',
          scriptsDesc: '将代码生成、资源打包或发布步骤直接挂载到构建和运行生命周期上。',
          preBuildDesc: '编译前执行。',
          postBuildDesc: '构建成功后执行。',
          preRunDesc: '应用启动前执行。',
          postRunDesc: '应用退出后执行。',
          commandsTitle: '任务运行器与全局任务',
          commandsDesc: '一次定义项目任务，本地使用 <code>craft task</code>（<code>craft t</code>）运行，跨目录使用 <code>craft t -g &lt;project&gt;</code> 调用。',
          commandsLink: '阅读任务运行器指南 →',
          profilesTitle: '构建配置集 (Profiles)',
          profilesDesc: '只需一个 <code>-P</code> 参数即可在本地、预发与发布配置间切换，无需维护多套脚本。'
        },
        cta: {
          heading: '一份配置文件，带来可预期的 Go 构建体验。',
          subtitle: '基于 MIT 协议开源。支持 Linux、macOS 与 Windows，零外部运行时依赖。',
          readDocs: '阅读文档',
          starGithub: '在 GitHub 点星'
        },
        footer: {
          tagline: 'Go 构建工具与任务运行器 · MIT 协议',
          docs: '文档',
          changelog: '更新日志'
        }
      },
      docs: {
        title: 'Craft 文档',
        docsBadge: '文档',
        searchTrigger: '搜索文档...',
        backHome: '返回首页',
        deprecated: '已弃用',
        notFoundTitle: '未找到文档',
        notFoundDesc: '无法加载文档文件，请确认 <code>.docs</code> 目录可正常访问。',
        syncError: '同步文档失败。',
        groups: {
          overview: '概览',
          features: '功能'
        },
        items: {
          'getting-started.md': '快速开始',
          'changelog.md': '更新日志',
          'architecture.md': '架构设计',
          'cli-reference.md': 'CLI 参考',
          'configuration': '配置说明',
          'configuration/commands.md': '命令与任务',
          'core-features': '核心特性',
          'core-features/toolchain.md': '工具链隔离',
          'core-features/hot-reload.md': '热重载',
          'core-features/asset-minification.md': '资源压缩',
          'core-features/package-management.md': '包管理',
          'core-features/scaffolding.md': '项目脚手架',
          'core-features/task-runner.md': '任务运行器',
          'advanced': '进阶主题',
          'advanced/error-parser.md': '错误解析器',
          'advanced/inline-scripting.md': '内联脚本',
          'advanced/ui-system-design.md': '终端界面设计'
        },
        search: {
          placeholder: '搜索文档内容...',
          askAI: 'AI 语义搜索',
          aiActive: 'AI 已开启',
          aiReady: 'AI 就绪',
          aiLoading: '正在加载 AI...',
          aiDownloading: '正在下载语义模型...',
          aiInitializing: '正在初始化引擎...',
          aiFetchingDocs: '正在加载文档...',
          aiIndexing: '正在索引章节',
          aiLoadingCache: '正在读取缓存索引...',
          aiSearching: '正在检索...',
          aiError: 'AI 初始化失败 — 已切换为即时匹配。',
          aiBanner: '<strong>本地语义搜索：</strong>在浏览器内离线运行，结合关键词与向量混合排序。模型加载期间会先立即展示即时结果。',
          instantBadge: '即时',
          aiBadge: 'AI',
          emptyPrompt: '输入关键词以检索所有文档。',
          noResults: '未找到相关结果：',
          titleMatch: '匹配文档标题',
          enterHint: 'Enter 打开 · ↑↓ 选择'
        }
      }
    },

    es: {
      theme: { system: 'Sistema', light: 'Claro', dark: 'Oscuro', label: 'Tema' },
      lang: { label: 'Idioma' },
      home: {
        title: 'Craft — Herramienta de compilación y tareas para Go',
        nav: {
          features: 'Funciones',
          workflows: 'Flujos',
          configuration: 'Configuración',
          docs: 'Docs',
          changelog: 'Cambios',
          readDocs: 'Leer Docs'
        },
        hero: {
          badge: 'Craft v1.0.0 ya está disponible',
          line1: 'El Motor Moderno',
          line2: 'para Desarrolladores Go.',
          subtitle: 'Herramienta declarativa de compilación y ejecutor de tareas para Go. Gestiona toolchains fijados, compilación cruzada, recarga en caliente y tareas locales o globales desde un único <code>.craft.yaml</code>.',
          copy: 'Copiar',
          copied: 'Copiado'
        },
        quickStart: {
          title: 'Inicio Rápido',
          desc: 'Integra Craft en un módulo Go existente con <code>craft init</code> o crea un nuevo servicio en segundos.',
          step1: '# 1. Inicializa .craft.yaml (o ejecuta `craft create`)',
          step2: '# 2. Compila y ejecuta con flags nativos de Go',
          step3: '# 3. Inicia el modo desarrollo con recarga en caliente'
        },
        ecosystem: {
          heading: 'El Ecosistema',
          pkgTitle: 'Gestor de Paquetes Inteligente',
          pkgDesc: 'Añade, elimina, instala y sincroniza módulos Go con alias (<code>gh:</code>, <code>gl:</code>, <code>x:</code>, <code>in:</code>) y resúmenes claros de dependencias.',
          hotTitle: 'Motor de Recarga en Caliente',
          hotDesc: 'Ejecuta <code>craft dev</code> para observar tus archivos fuente y reiniciar automáticamente al guardar, incluyendo nuevas carpetas y hooks.',
          errTitle: 'Analizador de Errores',
          errDesc: 'Convierte los errores del compilador Go en diagnósticos claros con archivo, línea y sugerencias. Usa <code>--verbose</code> cuando quieras la salida completa.',
          scriptTitle: 'Scripts Inline en Go',
          scriptDesc: 'Ejecuta archivos <code>.go</code> independientes con resolución automática de dependencias y caché, sin configurar <code>go.mod</code>.',
          tcTitle: 'Gestor Interactivo de Toolchain',
          tcDesc: 'Fija versiones exactas de Go por proyecto con descarga automática, verificación de checksum y compilaciones aisladas para todo el equipo.',
          minTitle: 'Minificador de Recursos',
          minDesc: 'Comprime HTML, CSS, JS, SVG y JSON durante la compilación sin necesidad de Node.js.'
        },
        workflows: {
          heading: 'Diseñado para el Flujo Diario en Go',
          subtitle: 'Compila y ejecuta en un paso, ejecuta tareas globales desde cualquier carpeta, usa flags nativos de <code>go</code> y diagnostica tu entorno al instante.',
          tabRun: 'craft run',
          tabGlobal: 'Tareas Globales (-g)',
          tabFlags: 'Flags Nativos de Go',
          tabDoctor: 'craft doctor',
          runTitle: 'Compila y Ejecuta en un Paso',
          runDesc: 'Compila y lanza tu aplicación Go con una salida limpia. Al pasar flags de depuración como <code>-race</code>, tu binario de producción queda protegido.',
          globalTitle: 'Ejecuta Tareas desde Cualquier Carpeta',
          globalDesc: 'Registra un proyecto una vez con <code>craft global add</code> e invoca sus tareas desde cualquier directorio, sin cambiar de carpeta ni duplicar scripts.',
          globalComment1: '# Registra una vez dentro del proyecto',
          globalComment2: '# Ejecuta desde cualquier carpeta',
          flagsTitle: 'Compatibilidad Total con Go',
          flagsDesc: 'Usa directamente los flags de <code>go</code> que ya conoces o ejecuta cualquier subcomando estándar con tu toolchain fijado mediante <code>craft go</code>.',
          doctorTitle: 'Diagnóstico Instantáneo del Entorno',
          doctorDesc: 'Inspecciona tu Go del sistema, el toolchain fijado, <code>go.mod</code> y <code>go.work</code> en un solo comando para evitar conflictos de versiones.'
        },
        explorer: {
          heading: 'Dentro de <code>.craft.yaml</code>',
          subtitle: 'Haz clic en cualquier sección para ver qué controla en tu flujo de trabajo.',
          metadataTitle: 'Proyecto y Toolchain Fijado',
          metadataDesc: 'Define el nombre del binario, punto de entrada, carpeta de salida y versión de Go en un solo lugar para que todo el equipo compile igual.',
          toolchainDesc: 'Fija una versión exacta de Go (ej. <code>go1.25.0</code>). Craft la descarga, verifica y aísla automáticamente.',
          autoInstallDesc: 'Resuelve módulos Go faltantes automáticamente ante errores de compilación.',
          versionTitle: 'Versionado e Inyección',
          versionDesc: 'Lee la versión desde un archivo, clave JSON/YAML o constante Go e inyéctala automáticamente al compilar.',
          versionFileLabel: 'Archivo o JSON/YAML (<code>file:</code>)',
          versionGoLabel: 'Constante Go (<code>in_go:</code>)',
          optTitle: 'Flags del Compilador',
          optDesc: 'Opciones simples para los flags habituales y <code>build_flags</code> para cualquier argumento nativo de <code>go build</code>.',
          stripDesc: 'Genera binarios más pequeños y reproducibles sin rutas locales de la máquina.',
          tagsDesc: 'Guarda flags como <code>-buildvcs=false</code> o <code>-gcflags</code> en YAML y sobrescríbelos desde la CLI.',
          platformsTitle: 'Compilación Cruzada',
          platformsDesc: 'Enumera tus pares <code>os/arch</code> y Craft compila en paralelo sin bucles manuales de <code>GOOS</code>/<code>GOARCH</code>.',
          platformsBox: 'Usa <code>build_all: true</code> para compilar para Linux, Windows y macOS (AMD64 y ARM64) en un comando, o elige un objetivo con <code>craft build -p linux/arm64</code>.',
          minifyTitle: 'Minificación Integrada',
          minifyDesc: 'Comprime HTML, CSS, JS, SVG y JSON en una carpeta <code>_min</code> durante la compilación, listo para <code>//go:embed</code> sin Node.js.',
          devTitle: 'Observador de Recarga en Caliente',
          devDesc: 'Vigila tus archivos fuente y reinicia automáticamente al guardar, incluyendo nuevos paquetes y hooks.',
          scriptsTitle: 'Hooks de Ciclo de Vida',
          scriptsDesc: 'Conecta generación de código, recursos o empaquetado directamente a los eventos de compilación y ejecución.',
          preBuildDesc: 'Se ejecuta antes de compilar.',
          postBuildDesc: 'Se ejecuta tras una compilación exitosa.',
          preRunDesc: 'Se ejecuta antes de iniciar la app.',
          postRunDesc: 'Se ejecuta al finalizar la app.',
          commandsTitle: 'Ejecutor de Tareas y Tareas Globales',
          commandsDesc: 'Define tareas una vez y ejecútalas localmente con <code>craft task</code> (<code>craft t</code>) o desde cualquier carpeta con <code>craft t -g &lt;proyecto&gt;</code>.',
          commandsLink: 'Leer la Guía de Tareas →',
          profilesTitle: 'Perfiles de Compilación',
          profilesDesc: 'Alterna entre configuraciones locales, staging y release con un solo flag <code>-P</code>.'
        },
        cta: {
          heading: 'Compilaciones Go predecibles desde un solo archivo.',
          subtitle: 'Código abierto bajo licencia MIT. Funciona en Linux, macOS y Windows sin dependencias externas.',
          readDocs: 'Leer la Documentación',
          starGithub: 'Ver en GitHub'
        },
        footer: {
          tagline: 'Herramienta de compilación y tareas para Go · Licencia MIT',
          docs: 'Docs',
          changelog: 'Cambios'
        }
      },
      docs: {
        title: 'Documentación de Craft',
        docsBadge: 'Docs',
        searchTrigger: 'Buscar en docs...',
        backHome: 'Volver al Inicio',
        deprecated: 'Obsoleto',
        notFoundTitle: 'Documentación no encontrada',
        notFoundDesc: 'No se pudieron cargar los archivos de documentación. Verifica que la carpeta <code>.docs</code> sea accesible.',
        syncError: 'Error al sincronizar el repositorio.',
        groups: {
          overview: 'Resumen',
          features: 'Funciones'
        },
        items: {
          'getting-started.md': 'Primeros Pasos',
          'changelog.md': 'Registro de Cambios',
          'architecture.md': 'Arquitectura',
          'cli-reference.md': 'Referencia CLI',
          'configuration': 'Configuración',
          'configuration/commands.md': 'Comandos y Tareas',
          'core-features': 'Funciones Clave',
          'core-features/toolchain.md': 'Aislamiento de Toolchain',
          'core-features/hot-reload.md': 'Recarga en Caliente',
          'core-features/asset-minification.md': 'Minificador de Recursos',
          'core-features/package-management.md': 'Gestión de Paquetes',
          'core-features/scaffolding.md': 'Plantillas de Proyecto',
          'core-features/task-runner.md': 'Ejecutor de Tareas',
          'advanced': 'Avanzado',
          'advanced/error-parser.md': 'Analizador de Errores',
          'advanced/inline-scripting.md': 'Scripts Inline',
          'advanced/ui-system-design.md': 'Diseño del Sistema UI'
        },
        search: {
          placeholder: 'Buscar en la documentación...',
          askAI: 'Buscar con IA',
          aiActive: 'IA Activa',
          aiReady: 'IA Lista',
          aiLoading: 'Cargando IA...',
          aiDownloading: 'Descargando modelo semántico...',
          aiInitializing: 'Inicializando motor...',
          aiFetchingDocs: 'Cargando documentos...',
          aiIndexing: 'Indexando secciones',
          aiLoadingCache: 'Cargando índice en caché...',
          aiSearching: 'Buscando...',
          aiError: 'Error en búsqueda IA — mostrando coincidencias rápidas.',
          aiBanner: '<strong>Búsqueda Semántica Local:</strong> Funciona sin conexión en tu navegador combinando palabras clave y vectores. Los resultados rápidos aparecen al instante mientras se carga el modelo.',
          instantBadge: 'RÁPIDO',
          aiBadge: 'IA',
          emptyPrompt: 'Empieza a escribir para buscar en toda la documentación.',
          noResults: 'No se encontraron resultados para',
          titleMatch: 'Coincide con el título',
          enterHint: 'Enter para abrir · ↑↓ navegar'
        }
      }
    },

    de: {
      theme: { system: 'System', light: 'Hell', dark: 'Dunkel', label: 'Design' },
      lang: { label: 'Sprache' },
      home: {
        title: 'Craft — Go Build-Tool & Task-Runner',
        nav: {
          features: 'Funktionen',
          workflows: 'Workflows',
          configuration: 'Konfiguration',
          docs: 'Doku',
          changelog: 'Changelog',
          readDocs: 'Doku lesen'
        },
        hero: {
          badge: 'Craft v1.0.0 ist jetzt verfügbar',
          line1: 'Die moderne Engine',
          line2: 'für Go-Entwickler.',
          subtitle: 'Ein deklaratives Build-Tool und ein Task-Runner für Go. Verwalte gepinnte Toolchains, Cross-Compilation, Hot Reload sowie lokale und globale Tasks in einer einzigen <code>.craft.yaml</code>.',
          copy: 'Kopieren',
          copied: 'Kopiert'
        },
        quickStart: {
          title: 'Schnellstart',
          desc: 'Starte in einem bestehenden Go-Modul mit <code>craft init</code> oder erstelle in Sekunden ein neues Projekt.',
          step1: '# 1. .craft.yaml initialisieren (oder `craft create` ausführen)',
          step2: '# 2. Mit nativen Go-Flags bauen und ausführen',
          step3: '# 3. Hot-Reload-Entwicklung starten'
        },
        ecosystem: {
          heading: 'Das Ökosystem',
          pkgTitle: 'Smarter Paketmanager',
          pkgDesc: 'Go-Module mit Kurzaliasen (<code>gh:</code>, <code>gl:</code>, <code>x:</code>, <code>in:</code>) und klaren Abhängigkeitsübersichten hinzufügen, entfernen, installieren und synchronisieren.',
          hotTitle: 'Hot-Reload-Engine',
          hotDesc: 'Mit <code>craft dev</code> werden Quelldateien überwacht und beim Speichern automatisch neu gestartet – inklusive neuer Ordner und Hooks.',
          errTitle: 'Smarter Fehlerparser',
          errDesc: 'Verwandelt Go-Compilerfehler in klare Datei- und Zeilendiagnosen mit hilfreichen Hinweisen. Mit <code>--verbose</code> gibt es jederzeit die Rohausgabe.',
          scriptTitle: 'Inline-Go-Skripte',
          scriptDesc: 'Führe eigenständige <code>.go</code>-Skripte mit automatischer Abhängigkeitsauflösung und Caching aus – ganz ohne <code>go.mod</code>.',
          tcTitle: 'Interaktiver Toolchain-Manager',
          tcDesc: 'Pinne exakte Go-Versionen pro Projekt mit automatischem Download, Prüfsummenkontrolle und isolierten Builds im gesamten Team.',
          minTitle: 'Asset-Minifier',
          minDesc: 'Komprimiere HTML, CSS, JS, SVG und JSON direkt beim Build – ganz ohne Node.js.'
        },
        workflows: {
          heading: 'Gemacht für den Go-Alltag',
          subtitle: 'Build &amp; Run in einem Schritt, globale Projekt-Tasks, volle native <code>go</code>-Flag-Unterstützung und direkte Umgebungsdiagnose.',
          tabRun: 'craft run',
          tabGlobal: 'Globale Tasks (-g)',
          tabFlags: 'Native Go-Flags',
          tabDoctor: 'craft doctor',
          runTitle: 'Bauen &amp; Starten in einem Schritt',
          runDesc: 'Kompiliere und starte deine Go-App mit ruhiger, klarer Statusausgabe. Debug-Flags wie <code>-race</code> überschreiben deine Release-Binaries nicht.',
          globalTitle: 'Projekt-Tasks von überall ausführen',
          globalDesc: 'Registriere ein Projekt einmalig mit <code>craft global add</code> und führe seine Tasks aus jedem Verzeichnis aus – ohne Ordnerwechsel.',
          globalComment1: '# Einmal im Projekt registrieren',
          globalComment2: '# Aus beliebigem Ordner starten',
          flagsTitle: 'Volle native Go-Kompatibilität',
          flagsDesc: 'Nutze vertraute <code>go</code>-Flags direkt mit Craft oder führe beliebige Standard-Go-Befehle über <code>craft go</code> mit der gepinnten Toolchain aus.',
          doctorTitle: 'Sofortige Umgebungsdiagnose',
          doctorDesc: 'Prüfe System-Go, gepinnte Toolchain, <code>go.mod</code> und <code>go.work</code> in einem Befehl, bevor Versionskonflikte auftreten.'
        },
        explorer: {
          heading: 'Aufbau der <code>.craft.yaml</code>',
          subtitle: 'Klicke auf einen Abschnitt, um zu sehen, was er in deinem Workflow steuert.',
          metadataTitle: 'Projekt &amp; gepinnte Toolchain',
          metadataDesc: 'Lege Binary-Name, Einstiegspunkt, Ausgabeordner und Go-Version zentral fest, damit jedes Teammitglied identisch baut.',
          toolchainDesc: 'Pinne eine exakte Go-Version (z. B. <code>go1.25.0</code>). Craft lädt, prüft und isoliert sie automatisch.',
          autoInstallDesc: 'Löst fehlende Go-Module bei Build-Fehlern automatisch nach.',
          versionTitle: 'Versionierung &amp; Injektion',
          versionDesc: 'Lies die App-Version aus einer Datei, einem JSON/YAML-Schlüssel oder einer Go-Konstante und injiziere sie automatisch beim Build.',
          versionFileLabel: 'Datei oder JSON/YAML (<code>file:</code>)',
          versionGoLabel: 'Go-Konstante (<code>in_go:</code>)',
          optTitle: 'Compiler-Flags',
          optDesc: 'Einfache Schalter für gängige Build-Optionen sowie <code>build_flags</code> für beliebige native <code>go build</code>-Argumente.',
          stripDesc: 'Erzeugt kleinere, reproduzierbare Binaries ohne lokale Maschinenpfade.',
          tagsDesc: 'Speichere Flags wie <code>-buildvcs=false</code> oder <code>-gcflags</code> im YAML und überschreibe sie jederzeit per CLI.',
          platformsTitle: 'Cross-Compilation',
          platformsDesc: 'Liste Ziel-<code>os/arch</code>-Paare auf und Craft baut sie parallel – ohne manuelle <code>GOOS</code>/<code>GOARCH</code>-Schleifen.',
          platformsBox: 'Mit <code>build_all: true</code> baust du Linux, Windows und macOS (AMD64 &amp; ARM64) in einem Schritt oder steuerst gezielt mit <code>craft build -p linux/arm64</code>.',
          minifyTitle: 'Integrierte Asset-Minifizierung',
          minifyDesc: 'Komprimiert HTML, CSS, JS, SVG und JSON beim Build in einen <code>_min</code>-Ordner – direkt bereit für <code>//go:embed</code> ohne Node.js.',
          devTitle: 'Hot-Reload-Watcher',
          devDesc: 'Überwacht Quelldateien und startet die App beim Speichern automatisch neu – inkl. neuer Pakete und Hooks.',
          scriptsTitle: 'Lifecycle-Hooks',
          scriptsDesc: 'Binde Codegenerierung, Asset-Builds oder Paketierung direkt an Build- und Run-Ereignisse.',
          preBuildDesc: 'Läuft vor dem Kompilieren.',
          postBuildDesc: 'Läuft nach erfolgreichem Build.',
          preRunDesc: 'Läuft vor dem App-Start.',
          postRunDesc: 'Läuft nach Beendigung der App.',
          commandsTitle: 'Task-Runner &amp; globale Tasks',
          commandsDesc: 'Definiere Tasks einmalig und führe sie lokal mit <code>craft task</code> (<code>craft t</code>) oder global mit <code>craft t -g &lt;projekt&gt;</code> aus.',
          commandsLink: 'Zum Task-Runner-Leitfaden →',
          profilesTitle: 'Build-Profile',
          profilesDesc: 'Wechsle per <code>-P</code>-Flag zwischen Local-, Staging- und Release-Einstellungen statt mehrere Skripte zu pflegen.'
        },
        cta: {
          heading: 'Vorhersagbare Go-Builds aus einer Konfigurationsdatei.',
          subtitle: 'Open Source unter MIT-Lizenz. Läuft auf Linux, macOS und Windows ohne externe Laufzeitabhängigkeiten.',
          readDocs: 'Dokumentation lesen',
          starGithub: 'Auf GitHub ansehen'
        },
        footer: {
          tagline: 'Go Build-Tool &amp; Task-Runner · MIT-Lizenz',
          docs: 'Doku',
          changelog: 'Changelog'
        }
      },
      docs: {
        title: 'Craft Dokumentation',
        docsBadge: 'Doku',
        searchTrigger: 'Doku durchsuchen...',
        backHome: 'Zur Startseite',
        deprecated: 'Veraltet',
        notFoundTitle: 'Dokumentation nicht gefunden',
        notFoundDesc: 'Die Dokumentationsdateien konnten nicht geladen werden. Bitte prüfe die Erreichbarkeit von <code>.docs</code>.',
        syncError: 'Synchronisierung fehlgeschlagen.',
        groups: {
          overview: 'Übersicht',
          features: 'Funktionen'
        },
        items: {
          'getting-started.md': 'Erste Schritte',
          'changelog.md': 'Changelog',
          'architecture.md': 'Architektur',
          'cli-reference.md': 'CLI-Referenz',
          'configuration': 'Konfiguration',
          'configuration/commands.md': 'Befehle & Tasks',
          'core-features': 'Kernfunktionen',
          'core-features/toolchain.md': 'Toolchain-Isolation',
          'core-features/hot-reload.md': 'Hot Reload',
          'core-features/asset-minification.md': 'Asset-Minifier',
          'core-features/package-management.md': 'Paketverwaltung',
          'core-features/scaffolding.md': 'Projektgerüst',
          'core-features/task-runner.md': 'Task-Runner',
          'advanced': 'Erweitert',
          'advanced/error-parser.md': 'Fehlerparser',
          'advanced/inline-scripting.md': 'Inline-Skripting',
          'advanced/ui-system-design.md': 'UI-Systemdesign'
        },
        search: {
          placeholder: 'Dokumentation durchsuchen...',
          askAI: 'KI-Suche',
          aiActive: 'KI Aktiv',
          aiReady: 'KI Bereit',
          aiLoading: 'KI wird geladen...',
          aiDownloading: 'Semantikmodell wird geladen...',
          aiInitializing: 'Engine wird initialisiert...',
          aiFetchingDocs: 'Dokumente werden geladen...',
          aiIndexing: 'Abschnitte werden indiziert',
          aiLoadingCache: 'Cache-Index wird geladen...',
          aiSearching: 'Suche läuft...',
          aiError: 'KI-Suche fehlgeschlagen — Soforttreffer werden angezeigt.',
          aiBanner: '<strong>Lokale Semantiksuche:</strong> Läuft offline im Browser mit Hybrid-Ranking aus Schlüsselwörtern und Vektoren. Soforttreffer erscheinen direkt während des Ladens.',
          instantBadge: 'SOFORT',
          aiBadge: 'KI',
          emptyPrompt: 'Tippe zum Durchsuchen aller Dokumente.',
          noResults: 'Keine Ergebnisse gefunden für',
          titleMatch: 'Passt zum Dokumenttitel',
          enterHint: 'Enter zum Öffnen · ↑↓ navigieren'
        }
      }
    },

    ja: {
      theme: { system: 'システム', light: 'ライト', dark: 'ダーク', label: 'テーマ' },
      lang: { label: '言語' },
      home: {
        title: 'Craft — Go ビルドツール & タスクランナー',
        nav: {
          features: '機能',
          workflows: 'ワークフロー',
          configuration: '設定',
          docs: 'ドキュメント',
          changelog: '変更履歴',
          readDocs: 'ドキュメントを見る'
        },
        hero: {
          badge: 'Craft v1.0.0 リリース',
          line1: 'Go 開発者のための',
          line2: 'モダンビルドエンジン。',
          subtitle: 'Go 向けの宣言的ビルドツール兼タスクランナー。固定ツールチェーン、クロスコンパイル、ホットリロード、ローカル／グローバルタスクを 1 つの <code>.craft.yaml</code> で管理できます。',
          copy: 'コピー',
          copied: 'コピー済み'
        },
        quickStart: {
          title: 'クイックスタート',
          desc: '既存の Go モジュールなら <code>craft init</code> で導入、新規サービスも数秒で雛形を作成できます。',
          step1: '# 1. .craft.yaml を初期化（または `craft create` を実行）',
          step2: '# 2. ネイティブ Go フラグ付きでビルド＆実行',
          step3: '# 3. ホットリロード開発モードを開始'
        },
        ecosystem: {
          heading: 'エコシステム',
          pkgTitle: 'スマートパッケージ管理',
          pkgDesc: 'レジストリエイリアス（<code>gh:</code>, <code>gl:</code>, <code>x:</code>, <code>in:</code>）と明快な差分サマリーで Go モジュールの追加・削除・同期を行えます。',
          hotTitle: 'ホットリロードエンジン',
          hotDesc: '<code>craft dev</code> でソースの変更を監視し、保存時に自動再起動。新規ディレクトリやカスタムフックにも対応します。',
          errTitle: 'スマートエラーパーサー',
          errDesc: 'Go コンパイラのエラーをファイル・行番号とヒント付きで見やすく整理。生の出力が必要なときは <code>--verbose</code> を渡すだけです。',
          scriptTitle: 'インライン Go スクリプト',
          scriptDesc: '<code>go.mod</code> の準備なしで単体の <code>.go</code> スクリプトを実行。依存関係の解決とキャッシュも自動化されます。',
          tcTitle: '対話型ツールチェーン管理',
          tcDesc: 'プロジェクトごとに厳密な Go バージョンを固定。自動ダウンロード、チェックサム検証、隔離ビルドでチーム全体の再現性を保ちます。',
          minTitle: 'アセットミニファイ',
          minDesc: 'Node.js 不要でビルド時に HTML・CSS・JS・SVG・JSON を自動圧縮します。'
        },
        workflows: {
          heading: '日々の Go 開発ワークフローに最適化',
          subtitle: '1 ステップでのビルド＆実行、どこからでも使えるグローバルタスク、ネイティブ <code>go</code> フラグ対応、環境診断を標準搭載。',
          tabRun: 'craft run',
          tabGlobal: 'グローバルタスク (-g)',
          tabFlags: 'ネイティブ Go フラグ',
          tabDoctor: 'craft doctor',
          runTitle: '1 ステップでビルド＆実行',
          runDesc: '簡潔でノイズの少ないステータス出力で Go アプリをビルド＆実行します。<code>-race</code> などのデバッグフラグ指定時もリリース用バイナリを上書きしません。',
          globalTitle: 'どのフォルダからでもタスクを実行',
          globalDesc: 'プロジェクトで一度 <code>craft global add</code> を実行すれば、ディレクトリ移動やスクリプトの複製なしで任意の場所からタスクを呼び出せます。',
          globalComment1: '# プロジェクト内で一度だけ登録',
          globalComment2: '# 任意のフォルダから実行',
          flagsTitle: 'ネイティブ Go との完全互換',
          flagsDesc: '使い慣れた <code>go</code> フラグをそのまま Craft に渡せるほか、<code>craft go</code> で固定ツールチェーン経由の標準コマンドを実行できます。',
          doctorTitle: '即座の環境診断',
          doctorDesc: 'システム Go、固定ツールチェーン、<code>go.mod</code>、<code>go.work</code> を 1 コマンドで確認し、バージョン不整合を未然に防ぎます。'
        },
        explorer: {
          heading: '<code>.craft.yaml</code> の中身',
          subtitle: '各セクションをクリックすると、ワークフローで制御できる内容を確認できます。',
          metadataTitle: 'プロジェクトと固定ツールチェーン',
          metadataDesc: 'バイナリ名、エントリーポイント、出力先、Go バージョンを 1 か所にまとめ、チーム全員で同じビルドを再現します。',
          toolchainDesc: '厳密な Go バージョン（例: <code>go1.25.0</code>）を固定。ダウンロード・検証・隔離を自動で行います。',
          autoInstallDesc: 'ビルド時に不足モジュールを検出すると自動で補完します。',
          versionTitle: 'バージョン管理と埋め込み',
          versionDesc: 'ファイル、JSON/YAML キー、または Go 定数からバージョンを読み取り、ビルド時に自動注入します。',
          versionFileLabel: 'ファイルまたは JSON/YAML（<code>file:</code>）',
          versionGoLabel: 'Go 定数（<code>in_go:</code>）',
          optTitle: 'コンパイラフラグ',
          optDesc: '定番オプションの簡易トグルに加え、<code>build_flags</code> で任意の <code>go build</code> 引数を指定できます。',
          stripDesc: 'ホストパスを除いた軽量かつ再現性の高いバイナリを生成します。',
          tagsDesc: '<code>-buildvcs=false</code> や <code>-gcflags</code> を YAML に保持し、CLI からいつでも上書き可能です。',
          platformsTitle: 'クロスコンパイル',
          platformsDesc: '対象の <code>os/arch</code> を並べるだけで並列ビルド。手動の <code>GOOS</code>/<code>GOARCH</code> ループは不要です。',
          platformsBox: '<code>build_all: true</code> で Linux・Windows・macOS（AMD64 &amp; ARM64）を一括ビルド、または <code>craft build -p linux/arm64</code> で個別指定できます。',
          minifyTitle: '組み込みアセット圧縮',
          minifyDesc: 'ビルド時に HTML・CSS・JS・SVG・JSON を <code>_min</code> へ圧縮。Node.js なしでそのまま <code>//go:embed</code> に使えます。',
          devTitle: 'ホットリロード監視',
          devDesc: '保存を検知してアプリを自動再起動。新規パッケージ追加やカスタムフックにも対応します。',
          scriptsTitle: 'ライフサイクルフック',
          scriptsDesc: 'コード生成やアセット処理、パッケージングをビルド・実行イベントに直接組み込めます。',
          preBuildDesc: 'コンパイル前に実行。',
          postBuildDesc: 'ビルド成功後に実行。',
          preRunDesc: 'アプリ起動前に実行。',
          postRunDesc: 'アプリ終了後に実行。',
          commandsTitle: 'タスクランナー & グローバルタスク',
          commandsDesc: 'プロジェクトタスクを一度定義すれば、ローカルは <code>craft task</code>（<code>craft t</code>）、他ディレクトリからは <code>craft t -g &lt;project&gt;</code> で実行できます。',
          commandsLink: 'タスクランナーガイドを読む →',
          profilesTitle: 'ビルドプロファイル',
          profilesDesc: '別々のスクリプトを用意する代わりに、<code>-P</code> フラグ 1 つで local・staging・release 設定を切り替えられます。'
        },
        cta: {
          heading: '1 つの設定ファイルで、予測可能な Go ビルドを。',
          subtitle: 'MIT ライセンスのオープンソース。Linux・macOS・Windows で外部ランタイム依存なしに動作します。',
          readDocs: 'ドキュメントを読む',
          starGithub: 'GitHub で見る'
        },
        footer: {
          tagline: 'Go ビルドツール & タスクランナー · MIT ライセンス',
          docs: 'ドキュメント',
          changelog: '変更履歴'
        }
      },
      docs: {
        title: 'Craft ドキュメント',
        docsBadge: 'ドキュメント',
        searchTrigger: 'ドキュメントを検索...',
        backHome: 'ホームへ戻る',
        deprecated: '非推奨',
        notFoundTitle: 'ドキュメントが見つかりません',
        notFoundDesc: 'ドキュメントを読み込めませんでした。<code>.docs</code> ディレクトリにアクセスできるか確認してください。',
        syncError: 'リポジトリの同期に失敗しました。',
        groups: {
          overview: '概要',
          features: '機能'
        },
        items: {
          'getting-started.md': 'はじめに',
          'changelog.md': '変更履歴',
          'architecture.md': 'アーキテクチャ',
          'cli-reference.md': 'CLI リファレンス',
          'configuration': '設定',
          'configuration/commands.md': 'コマンドとタスク',
          'core-features': '主要機能',
          'core-features/toolchain.md': 'ツールチェーン隔離',
          'core-features/hot-reload.md': 'ホットリロード',
          'core-features/asset-minification.md': 'アセット圧縮',
          'core-features/package-management.md': 'パッケージ管理',
          'core-features/scaffolding.md': 'スキャフォールド',
          'core-features/task-runner.md': 'タスクランナー',
          'advanced': '応用',
          'advanced/error-parser.md': 'エラーパーサー',
          'advanced/inline-scripting.md': 'インラインスクリプト',
          'advanced/ui-system-design.md': 'UI システム設計'
        },
        search: {
          placeholder: 'ドキュメントを検索...',
          askAI: 'AI 検索',
          aiActive: 'AI 有効',
          aiReady: 'AI 準備完了',
          aiLoading: 'AI を読み込み中...',
          aiDownloading: 'セマンティックモデルをダウンロード中...',
          aiInitializing: 'エンジンを初期化中...',
          aiFetchingDocs: 'ドキュメントを読み込み中...',
          aiIndexing: 'セクションを索引中',
          aiLoadingCache: 'キャッシュ索引を読み込み中...',
          aiSearching: '検索中...',
          aiError: 'AI 検索に失敗しました — 即時検索結果を表示しています。',
          aiBanner: '<strong>ローカルセマンティック検索：</strong>ブラウザ内でオフライン動作し、キーワード＋ベクトルのハイブリッド順位付けを行います。読み込み中も即時結果を先に表示します。',
          instantBadge: '即時',
          aiBadge: 'AI',
          emptyPrompt: 'キーワードを入力して全ドキュメントを検索します。',
          noResults: '一致する結果がありません:',
          titleMatch: 'ドキュメントタイトルに一致',
          enterHint: 'Enter で開く · ↑↓ で移動'
        }
      }
    }
  };

  function resolve(obj, path) {
    let cur = obj;
    const parts = path.split('.');
    for (let i = 0; i < parts.length; i++) {
      if (!cur || typeof cur !== 'object') return undefined;
      const rest = parts.slice(i).join('.');
      if (Object.prototype.hasOwnProperty.call(cur, rest)) return cur[rest];
      cur = cur[parts[i]];
    }
    return cur;
  }

  function t(lang, key) {
    const table = TRANSLATIONS[lang] || TRANSLATIONS.en;
    const val = resolve(table, key);
    if (val !== undefined) return val;
    const fallback = resolve(TRANSLATIONS.en, key);
    return fallback !== undefined ? fallback : key;
  }

  window.CRAFT_I18N = {
    STORAGE_KEY,
    LANGUAGES,
    getLang,
    setLang,
    t
  };
})();
