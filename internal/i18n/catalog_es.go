package i18n

// spanish catalog. Should mirror english keys, but missing entries
// fall back gracefully to English via the lookup logic in T().
var spanish = map[string]string{
	// ---- Risk labels ----
	"risk.safe":      "seguro (caché regenerable)",
	"risk.ask":       "preguntar antes (puede contener datos del usuario)",
	"risk.dangerous": "peligroso (irreversible)",

	// ---- Caches: npm ----
	"caches.npm.name":            "Caché de npm",
	"caches.npm.detail.advanced": "paquetes descargados",
	"caches.npm.detail.simple":   "Paquetes de Node.js descargados",

	"caches.npm-npx.name":            "Caché de npx",
	"caches.npm-npx.detail.advanced": "ejecuciones one-shot de npx",
	"caches.npm-npx.detail.simple":   "Herramientas temporales ejecutadas con npx",

	"caches.npm-logs.name":            "Logs de npm",
	"caches.npm-logs.detail.advanced": "logs viejos de instalación",
	"caches.npm-logs.detail.simple":   "Logs viejos de instalaciones de npm",

	// ---- Caches: pnpm ----
	"caches.pnpm.name":            "Almacén de pnpm",
	"caches.pnpm.detail.advanced": "almacén global content-addressable",
	"caches.pnpm.detail.simple":   "Caché compartido de paquetes pnpm",

	// ---- Caches: yarn ----
	"caches.yarn.name":            "Caché de yarn",
	"caches.yarn.detail.advanced": "paquetes descargados",
	"caches.yarn.detail.simple":   "Paquetes de Yarn descargados",

	"caches.yarn-berry.name":            "Caché de Yarn Berry",
	"caches.yarn-berry.detail.advanced": "paquetes descargados (Yarn 2+)",
	"caches.yarn-berry.detail.simple":   "Paquetes descargados de Yarn 2+",

	// ---- Caches: bun / deno / gradle / cocoapods ----
	"caches.bun.name":            "Caché de Bun",
	"caches.bun.detail.advanced": "paquetes descargados de Bun",
	"caches.bun.detail.simple":   "Paquetes descargados por Bun",

	"caches.deno.name":            "Caché de Deno",
	"caches.deno.detail.advanced": "módulos cacheados y artefactos compilados",
	"caches.deno.detail.simple":   "Módulos descargados de Deno",

	"caches.gradle.name":            "Caché de Gradle",
	"caches.gradle.detail.advanced": "JARs descargados y caché de compilación",
	"caches.gradle.detail.simple":   "Paquetes cacheados de Java/Android (Gradle)",

	"caches.cocoapods.name":            "Caché de CocoaPods",
	"caches.cocoapods.detail.advanced": "specs y paquetes descargados de iOS/macOS",
	"caches.cocoapods.detail.simple":   "Librerías cacheadas de CocoaPods",

	// ---- Caches: headless browsers & nuget ----
	"caches.playwright.name":            "Navegadores de Playwright",
	"caches.playwright.detail.advanced": "binarios headless (reinstalables con npx playwright install)",
	"caches.playwright.detail.simple":   "Navegadores de prueba descargados por Playwright",

	"caches.puppeteer.name":            "Navegadores de Puppeteer",
	"caches.puppeteer.detail.advanced": "binarios Chromium headless",
	"caches.puppeteer.detail.simple":   "Navegadores Chromium descargados por Puppeteer",

	"caches.cypress.name":            "Caché de Cypress",
	"caches.cypress.detail.advanced": "binarios cacheados del runner Cypress",
	"caches.cypress.detail.simple":   "Versiones descargadas de Cypress",

	"caches.nuget-packages.name":            "Paquetes NuGet",
	"caches.nuget-packages.detail.advanced": "paquetes NuGet restaurados; se redescargan en el siguiente restore",
	"caches.nuget-packages.detail.simple":   "Paquetes .NET descargados por NuGet",

	"caches.nuget-http.name":            "Caché HTTP de NuGet",
	"caches.nuget-http.detail.advanced": "caché de respuestas HTTP de NuGet",
	"caches.nuget-http.detail.simple":   "Caché temporal de descargas NuGet",

	// ---- Caches: brew ----
	"caches.brew.name":            "Caché de Homebrew",
	"caches.brew.detail.advanced": "bottles y fuentes descargadas",
	"caches.brew.detail.simple":   "Archivos viejos de instalación de Homebrew",

	// ---- Caches: jetbrains ----
	"caches.jetbrains.name":            "Caché de JetBrains",
	"caches.jetbrains.detail.advanced": "índices y logs",
	"caches.jetbrains.detail.simple":   "Índices y cachés de IDEs JetBrains (PhpStorm, IntelliJ…)",

	"caches.jetbrains-old.detail.simple":   "Versión antigua de %s — la actual es %s",
	"caches.jetbrains-old.detail.advanced": "versión antigua de %s (última: %s)",

	// ---- Caches: go ----
	"caches.go.name":            "Caché de compilación Go",
	"caches.go.detail.advanced": "caché de compilación",
	"caches.go.detail.simple":   "Caché de compilación de Go",

	// ---- Caches: pip / uv / composer / node-gyp ----
	"caches.pip.name":            "Caché de pip",
	"caches.pip.detail.advanced": "wheels y caché HTTP",
	"caches.pip.detail.simple":   "Caché de paquetes de Python",

	"caches.uv.name":            "Caché de uv",
	"caches.uv.detail.advanced": "caché de paquetes Python",
	"caches.uv.detail.simple":   "Caché del gestor de paquetes uv",

	"caches.composer.name":            "Caché de Composer",
	"caches.composer.detail.advanced": "paquetes PHP",
	"caches.composer.detail.simple":   "Caché de paquetes PHP",

	"caches.node-gyp.name":            "Caché de node-gyp",
	"caches.node-gyp.detail.advanced": "headers nativos para compilar",
	"caches.node-gyp.detail.simple":   "Archivos para compilar módulos nativos de Node.js",

	// (Chrome and Firefox keys moved to internal/appcache/browsers.go in PR 4.)

	// ---- Caches: cargo ----
	"caches.cargo-cache.name":            "Caché de Cargo (registry)",
	"caches.cargo-cache.detail.advanced": "crates descargados",
	"caches.cargo-cache.detail.simple":   "Paquetes de Rust descargados",

	"caches.cargo-src.name":            "Fuentes de Cargo (registry)",
	"caches.cargo-src.detail.advanced": "fuentes de crates extraídas",
	"caches.cargo-src.detail.simple":   "Fuentes extraídas de paquetes Rust",

	"caches.cargo-git.name":            "Cargo git checkouts",
	"caches.cargo-git.detail.advanced": "dependencias por git",
	"caches.cargo-git.detail.simple":   "Dependencias de Rust desde Git",

	// ---- Caches: xcode ----
	"caches.xcode-derived.name":            "Xcode DerivedData",
	"caches.xcode-derived.detail.advanced": "artefactos de build",
	"caches.xcode-derived.detail.simple":   "Archivos de compilación de Xcode (se regeneran al compilar)",

	"caches.xcode-archives.name":            "Archivos Xcode",
	"caches.xcode-archives.detail.advanced": "bundles .xcarchive de release y dSYMs — revisa antes de borrar",
	"caches.xcode-archives.detail.simple":   "Archivos de versiones publicadas en Xcode (pregunta antes de borrar)",

	"caches.xcode-ios-support.name":            "iOS DeviceSupport",
	"caches.xcode-ios-support.detail.advanced": "símbolos para versiones de iOS antiguas",
	"caches.xcode-ios-support.detail.simple":   "Símbolos para versiones antiguas de iOS",

	"caches.xcode-simulator.name":            "Cachés de simuladores",
	"caches.xcode-simulator.detail.advanced": "cachés de los simuladores",
	"caches.xcode-simulator.detail.simple":   "Caché de los simuladores de iOS",

	// ---- Caches: docker ----
	"caches.docker.name":            "Docker recuperable",
	"caches.docker.detail.advanced": "imágenes huérfanas y caché de build (preserva contenedores parados y volúmenes)",
	"caches.docker.detail.simple":   "Imágenes Docker sin usar y caché de compilación (conserva contenedores parados y bases de datos)",

	// ---- Orphans ----
	"orphans.docker-leftover.name":            "Restos de Docker Desktop",
	"orphans.docker-leftover.detail.advanced": "Docker.app fue desinstalada pero sus datos siguen ocupando espacio",
	"orphans.docker-leftover.detail.simple":   "Datos de Docker que quedaron tras desinstalar la app",

	"orphans.whatsapp-media.name":            "Media de WhatsApp",
	"orphans.whatsapp-media.detail.advanced": "fotos/videos/audio descargados (los chats no se ven afectados)",
	"orphans.whatsapp-media.detail.simple":   "Fotos, videos y audios descargados por WhatsApp (los chats se conservan)",

	// ---- Downloads subcategories ----
	"downloads.installer.detail.simple":           "Instalador; %s ya está instalada",
	"downloads.installer.detail.advanced":         "instalador; %s ya instalada",
	"downloads.archive-extracted.detail.simple":   "Archivo comprimido ya extraído en ./%[1]s/",
	"downloads.archive-extracted.detail.advanced": "archivo %[2]s ya extraído en ./%[1]s/",
	"downloads.project-folder.detail.simple":      "Carpeta de proyecto con node_modules (probablemente abandonada)",
	"downloads.project-folder.detail.advanced":    "carpeta de proyecto con node_modules/target/dist (probablemente abandonada)",
	"downloads.db-dump.detail.simple":             "Backup viejo de base de datos (>30 días)",
	"downloads.db-dump.detail.advanced":           "dump de base de datos (>30 días)",
	"downloads.old-video.detail.simple":           "Video viejo (>90 días)",
	"downloads.old-video.detail.advanced":         "video (>90 días)",
	"downloads.old-archive.detail.simple":         "Archivo comprimido viejo (>90 días)",
	"downloads.old-archive.detail.advanced":       "archivo comprimido (>90 días)",
	"downloads.large-other.detail.simple":         "Archivo grande — revisa antes de borrar",
	"downloads.large-other.detail.advanced":       "archivo grande sin clasificar — revisa antes de borrar",
	"downloads.sub.installer-with-app":            "Instaladores (app ya instalada)",
	"downloads.sub.archive-extracted":             "Comprimidos (ya extraídos)",
	"downloads.sub.project-folder":                "Carpetas de proyecto en Descargas",
	"downloads.sub.db-dump":                       "Dumps antiguos de base de datos (>30d)",
	"downloads.sub.old-video":                     "Videos antiguos (>90d)",
	"downloads.sub.old-archive":                   "Comprimidos antiguos (>90d)",
	"downloads.sub.large-other":                   "Otros archivos grandes (>100 MB)",

	// ---- System (Trash, Mail, QuickLook) ----
	"system.trash.name":            "Papelera",
	"system.trash.detail.simple":   "%d archivos en la papelera (el más viejo, hace %d días)",
	"system.trash.detail.advanced": "%d items, el más viejo de hace %d días; vaciar es definitivo",

	"system.mail-downloads.name":            "Adjuntos de Mail",
	"system.mail-downloads.detail.simple":   "Archivos descargados desde correos; Mail los vuelve a bajar al abrirlos",
	"system.mail-downloads.detail.advanced": "adjuntos descargados de Mail; se redescargan on demand",

	"system.quicklook.name":            "Miniaturas de QuickLook",
	"system.quicklook.detail.simple":   "Vistas previas de Finder; macOS las regenera al usarlas",
	"system.quicklook.detail.advanced": "caché de thumbnails de QuickLook; macOS la repuebla on demand",

	"system.temp.name":            "Archivos temporales",
	"system.temp.detail.simple":   "%d archivos temporales antiguos (>%d días); el sistema los recrea si los ocupa",
	"system.temp.detail.advanced": "%d archivos temporales con antigüedad > %d días",

	"system.thumbcache.name":            "Miniaturas de carpetas",
	"system.thumbcache.detail.simple":   "Vistas previas del explorador de archivos; se regeneran solas al navegar",
	"system.thumbcache.detail.advanced": "base de datos de thumbnails de Explorer / freedesktop",

	"system.shader-cache.name":            "Caché gráfico (%s)",
	"system.shader-cache.detail.simple":   "Archivos gráficos compilados de %s; juegos y apps los recrean solos",
	"system.shader-cache.detail.advanced": "caché de shaders compilados de GPU %s (regenerable)",

	"system.wer.name":            "Reportes y volcados de fallos antiguos",
	"system.wer.detail.simple":   "Diagnósticos viejos de cierres inesperados; seguro de borrar",
	"system.wer.detail.advanced": "volcados CrashDumps y archivos de Windows Error Reporting",

	"system.flatpak-cache.detail.simple":   "Caché temporal de la app Flatpak %s; se regenera al usarla",
	"system.flatpak-cache.detail.advanced": "XDG_CACHE_HOME de Flatpak en ~/.var/app/%s/cache",

	"system.logs.detail.simple":   "Logs antiguos de %s; la app los regenera al usarse",
	"system.logs.detail.advanced": "logs de %s en ~/Library/Logs (regenerable)",

	"system.crash-reports.detail.simple":   "%d reportes de fallos antiguos (más de %d días)",
	"system.crash-reports.detail.advanced": "%d crash reports con mtime > %d días",

	"system.snapshots.detail.simple":   "%d snapshots locales de Time Machine; macOS los recreará si los necesita",
	"system.snapshots.detail.advanced": "%d local snapshots de TM; tmutil deletelocalsnapshots por cada uno",

	"system.imessage.detail.simple":   "%d adjuntos de iMessage de más de %d meses; los chats no se borran",
	"system.imessage.detail.advanced": "%d archivos en Messages/Attachments con mtime > %d meses (chat.db intacto)",

	// ---- Device (.ipsw firmware caches) ----
	"device.ipsw.name":            "Actualización de iOS",
	"device.ipsw.detail.simple":   "Instalador de iOS para %s (versión %s); Apple lo vuelve a ofrecer",
	"device.ipsw.detail.advanced": "firmware .ipsw para %s %s; Apple re-sirve on demand",

	"device.ios-backup.detail.simple":   "Backup de %s; último respaldo hace %d días",
	"device.ios-backup.detail.advanced": "MobileSync backup de %s, mtime hace %d días; revisa antes de borrar",

	// ---- Dev (Xcode simulators viejos y artefactos de proyectos inactivos) ----
	"dev.xcode-simulator.detail.simple":   "Simulador %s en runtime %s (ya no disponible)",
	"dev.xcode-simulator.detail.advanced": "CoreSimulator device %s, runtime %s no disponible",

	"dev.project-artifact.detail.simple":   "Proyecto sin cambios (%d días); se regenera con %s",
	"dev.project-artifact.detail.advanced": "inactivo %dd; regenerable con %s",

	// ---- App caches (Spotify, Slack, Discord, Zoom, Teams, etc.) ----
	// Single key with %s = app name. Avoids 60 keys for 30 apps × 2 langs.
	"appcache.detail.simple":   "Caché de %s; la app la regenera al usarse",
	"appcache.detail.advanced": "caché de %s (regenerable on demand)",

	// Browser-specific phrasing — "navegar" reads better than "usarse".
	"appcache.browser.detail.simple":   "Caché de %s; el navegador la regenera al navegar",
	"appcache.browser.detail.advanced": "caché HTTP/asset de %s (regenerable al navegar)",

	// ---- Categories ----
	"category.cache.simple":      "Archivos temporales de herramientas de desarrollo",
	"category.cache.advanced":    "Cachés de desarrollo",
	"category.orphan.simple":     "Datos sobrantes de apps desinstaladas",
	"category.orphan.advanced":   "Datos huérfanos",
	"category.download.simple":   "Archivos en tu carpeta de Descargas",
	"category.download.advanced": "Descargas",
	"category.system.simple":     "Espacio que macOS y sus apps acumulan con el uso",
	"category.system.advanced":   "Sistema (Papelera, Mail, QuickLook, snapshots)",
	"category.device.simple":     "Datos de tu iPhone, iPad u otros dispositivos sincronizados",
	"category.device.advanced":   "Dispositivos sincronizados",

	// ---- Common UI strings ----
	"ui.size":                  "tamaño",
	"ui.tool":                  "herramienta",
	"ui.detail":                "detalle",
	"ui.note":                  "nota",
	"ui.path":                  "ruta",
	"ui.risk":                  "riesgo",
	"ui.age":                   "edad",
	"ui.file":                  "archivo",
	"ui.today":                 "hoy",
	"ui.days-ago":              "hace %d días",
	"ui.never-used":            "nunca",
	"ui.empty":                 "—",
	"ui.total":                 "Total",
	"ui.recoverable":           "recuperables",
	"ui.requires-confirmation": "requiere confirmación",
	"ui.nothing":               "Nada que limpiar. Disco en orden.",
	"ui.dry-run-mode":          "Modo: dry-run (no se borrará nada)",

	// ---- Cleaner prompts ----
	"cleaner.prompt":           "[s/N/v=ver/q=salir] ",
	"cleaner.prompt.dangerous": "ESCRIBE el nombre exacto (%q) o vacío para cancelar:\n  > ",
	"cleaner.removing":         "borrando %s ... ",
	"cleaner.ok":               "ok",
	"cleaner.failed":           "FALLÓ: %v",
	"cleaner.dry-prefix":       "[dry-run] se borraría: ",
	"cleaner.summary":          "Resumen: %d eliminados, %d omitidos, %d fallidos",
	"cleaner.freed":            "Espacio liberado: %s (de %s planificados)",
	"cleaner.plan":             "Plan: %d ítems, %s recuperables",
	"cleaner.user-quit":        "el usuario salió",
	"cleaner.user-declined":    "el usuario declinó",

	// ---- Wizard ----
	"wizard.tagline":             "Limpia tu equipo, al estilo open-source.",
	"wizard.scanning":            "Escaneando tu disco...",
	"wizard.menu.header":         "¿Qué tipo de limpieza quieres hacer?",
	"wizard.menu.prompt":         "Opción [1-4]: ",
	"wizard.menu.cancel":         "Cancelar — no borrar nada",
	"wizard.menu.dev-detected":   "Detectamos herramientas de desarrollo — también incluimos tus cachés de dev.",
	"wizard.cancelled":           "Cancelado. No se borró nada.",
	"wizard.thanks":              "Listo. Gracias por usar mistah.",
	"wizard.coffee":              "☕ ¿Te recuperó buen espacio? Invítanos un café: https://buymeacoffee.com/sistematlan",
	"wizard.level.light.name":           "Ligera",
	"wizard.level.light.desc":           "Cachés de apps y navegadores, papelera y miniaturas",
	"wizard.level.light.desc.windows":   "Cachés de apps y navegadores, Papelera de reciclaje",
	"wizard.level.light.desc.linux":     "Cachés de apps y navegadores (~/.cache) y papelera",
	"wizard.level.standard.name":        "Estándar",
	"wizard.level.standard.desc":        "Ligera + «Datos del sistema» (Time Machine), logs y dev",
	"wizard.level.standard.desc.windows": "Ligera + temporales de Windows, logs y cachés pesadas",
	"wizard.level.standard.desc.linux":  "Ligera + archivos temporales, logs antiguos y cachés dev",
	"wizard.level.deep.name":            "Profunda",
	"wizard.level.deep.desc":            "Estándar + respaldos iPhone, Descargas y sobras (revisa c/u)",
	"wizard.level.deep.desc.windows":    "Estándar + carpeta Descargas, respaldos y restos de apps",
	"wizard.level.deep.desc.linux":      "Estándar + carpeta Descargas y restos de apps borradas",
	"wizard.confirm.level":       "Nivel",
	"wizard.confirm.items":       "ítems",
	"wizard.confirm.prompt":      "¿Continuar? [s/N] ",
	"wizard.review.header":       "Ahora revisemos uno por uno los archivos que pueden ser tuyos.",
	"wizard.review.subtitle":     "Pueden contener datos tuyos: confirma cada uno con s/N (v=ver contenido, q=salir).",

	// ---- Projects, Apps & Scan CLI ----
	"projects.yes":             "sí",
	"projects.no":              "no",
	"projects.col.name":        "Proyecto",
	"projects.col.git":         "Git",
	"projects.col.last-commit": "Último commit",
	"projects.col.remote":      "Remote",
	"projects.col.size":        "Total",
	"projects.col.artifacts":   "Artefactos",
	"projects.summary":         "Total en %d proyectos: %s (artefactos regenerables build/deps: %s)",
	"projects.not-found":       "La carpeta %s no existe. Usa --path <dir> para analizar tus proyectos.",
	"apps.col.name":            "Aplicación",
	"apps.col.size":            "Tamaño",
	"apps.col.last-used":       "Último uso",
	"scan.disk.header":         "Disco",
	"scan.disk.line":           "  Total: %s  Usado: %s  Libre: %s (%.0f%%)",
	"scan.apps.line":           "Apps instaladas: %d  (sin uso >90d: %d)",
	"scan.group.dev-advanced":  "Artefactos dev inactivos y simuladores",
	"scan.total.line":          "Recuperable estimado: %s",
	"scan.hint.line":           "Ejecuta `mistah clean --dry-run` para previsualizar qué se borraría.",

	// ---- Cleaner descriptions & previews ----
	"cleaner.preview.contents":     "Contenido de %s:",
	"cleaner.preview.cannot-read":  "(no se pudo leer %s: %v)",
	"cleaner.preview.more":         "  ... y %d más",
	"cleaner.preview.none":         "(sin vista previa disponible para %T)",
	"cleaner.describe.old-files":   "borrar archivos >%d días en %s",
	"cleaner.describe.trash":       "vaciar papelera (%s)",
	"cleaner.describe.recycle-bin": "vaciar papelera de reciclaje en todas las unidades",
	"cleaner.preview.recycle-err":  "(no se pudo consultar la papelera: %v)",
	"cleaner.preview.recycle-info": "Papelera de reciclaje: %d elementos, %d bytes",

	// ---- CLI Commands & Flags (--help) ----
	"cli.usage":                  "Uso:",
	"cli.aliases":                "Alias:",
	"cli.examples":               "Ejemplos:",
	"cli.commands":               "Comandos disponibles:",
	"cli.additional-commands":    "Comandos adicionales:",
	"cli.flags":                  "Opciones:",
	"cli.global-flags":           "Opciones globales:",
	"cli.command-placeholder":    "[comando]",
	"cli.more-info":              "Usa \"%s [comando] --help\" para más información sobre un comando.",
	"cli.root.short":             "Limpia tu equipo al estilo open-source",
	"cli.root.long":              "mistah — analiza disco, apps, cachés de desarrollo y proyectos. Libera espacio con confirmación explícita y cero telemetría.",
	"cli.version.short":          "Muestra la versión, commit y fecha de compilación",
	"cli.help.short":             "Muestra ayuda sobre cualquier comando",
	"cli.completion.short":       "Genera el script de autocompletado para tu terminal",
	"cli.scan.short":             "Escaneo completo: disco, apps y espacio recuperable por categoría",
	"cli.caches.short":           "Detecta cachés de herramientas de desarrollo y gestores de paquetes",
	"cli.orphans.short":          "Detecta datos huérfanos de apps desinstaladas y media acumulada",
	"cli.downloads.short":        "Analiza ~/Downloads buscando instaladores duplicados, archivos extraídos y dumps antiguos",
	"cli.projects.short":         "Analiza repositorios de código y artefactos regenerables (node_modules, vendor…)",
	"cli.apps.short":             "Lista aplicaciones instaladas con tamaño y fecha de último uso",
	"cli.clean.short":            "Limpieza interactiva con confirmación ítem por ítem",
	"cli.clean.long":             "Recorre los cachés detectados y categorías opcionales, preguntando s/N/v(er)/q(salir) por cada ítem.\nUsa --dry-run para previsualizar sin borrar nada.",
	"cli.clean.examples":         "  mistah clean --dry-run                # ver qué se borraría (solo cachés dev)\n  mistah clean --dry-run --json         # reporte estructurado JSON sin borrar\n  mistah clean                          # interactivo, solo cachés dev\n  mistah clean --include-projects       # también node_modules/artefactos de proyectos inactivos (>45d)\n  mistah clean --include-system         # también papelera, cachés de apps, snapshots, logs\n  mistah clean --all                    # todas las categorías (equivale al nivel Profundo del wizard)\n  mistah clean --yes                    # sin confirmaciones (CI)",
	"cli.flag.help":              "ayuda para %s",
	"cli.flag.version":           "versión de mistah",
	"cli.flag.lang":              "Idioma (es | en). Por defecto autodetecta desde tu sistema operativo o $LANG.",
	"cli.flag.advanced":          "Muestra detalles técnicos y rutas completas (modo desarrollador).",
	"cli.flag.json":              "Emite salida estructurada en JSON (scripting / CI).",
	"cli.flag.projects.path":     "Directorio raíz de proyectos a escanear",
	"cli.flag.clean.dry-run":     "Previsualiza qué se borraría sin eliminar nada",
	"cli.flag.clean.yes":         "Confirma todos los ítems automáticamente (no interactivo / CI)",
	"cli.flag.clean.system":      "Incluye cachés de sistema y apps (papelera, navegadores, snapshots de Time Machine, logs)",
	"cli.flag.clean.projects":    "Incluye node_modules y artefactos de proyectos inactivos (>45 días)",
	"cli.flag.clean.device":      "Incluye datos de dispositivos (backups de iPhone/iPad, firmware iOS)",
	"cli.flag.clean.orphans":     "Incluye datos huérfanos de apps desinstaladas y media",
	"cli.flag.clean.downloads":   "Incluye candidatos inteligentes de ~/Downloads",
	"cli.flag.clean.all":         "Incluye todas las categorías (equivale al nivel Profundo del wizard)",
	"cli.flag.classic":           "Usa el asistente clásico en texto plano en lugar de pantalla completa.",

	// ---- Full-Screen Retro TUI (Turbo Vision + Pixel Broom) ----
	"tui.tab.quick":              "1:Limpieza Rápida",
	"tui.tab.explorer":           "2:Explorador",
	"tui.tab.apps":               "3:Apps y Sobras",
	"tui.theme.label":            "T:Tema",
	"tui.lang.label":             "L:Idioma",
	"tui.win.stage":              "Escoba en Vivo",
	"tui.win.disk":               "Mapa de Disco",
	"tui.win.levels":             "Elige Nivel de Limpieza",
	"tui.win.explorer":           "Elementos Recuperables",
	"tui.win.detail":             "Inspector",
	"tui.win.apps":               "Aplicaciones Instaladas",
	"tui.win.leftovers":          "Cachés y Datos Asociados",
	"tui.disk.used":              "Usado",
	"tui.disk.reclaim":           "Recuperable",
	"tui.disk.free":              "Libre",
	"tui.scanning":               "Escaneando disco, cachés y apps...",
	"tui.sweeping":               "Barriendo elementos seleccionados...",
	"tui.status.ready":           "Listo — %s recuperables en %d elementos",
	"tui.status.selected":        "%d marcados (%s)",
	"tui.keys.quick":             "↑↓ Nivel  Enter Barrer  1-3 Vistas  I Ícono  T Tema  L Idioma  Q Salir",
	"tui.keys.explorer":          "↑↓ Mover  Espacio Marcar  A Seguros  V Ver  Enter Barrer  T Tema  Q Salir",
	"tui.keys.apps":              "↑↓ App  Enter Inspeccionar/Limpiar Datos  1-3 Vistas  T Tema  Q Salir",
	"tui.keys.modal":             "Enter/S Confirmar  Esc/N Cancelar",
	"tui.modal.confirm.title":    "Confirmar Limpieza",
	"tui.modal.confirm.body":     "¿Barrer %d elemento(s) seleccionado(s) (%s)?",
	"tui.modal.confirm.safe":     "Solo cachés regenerables seguros (tus sesiones y datos quedan intactos).",
	"tui.modal.confirm.ask":      "Incluye %d elemento(s) para revisión — verifica antes de confirmar.",
	"tui.modal.done.title":       "Limpieza Completada",
	"tui.modal.preview.title":    "Vista Previa",
	"tui.modal.apps.title":       "Limpiar Datos de App",
	"tui.modal.apps.empty":       "No se detectaron cachés ni sobras de usuario para %s.",
	"tui.modal.apps.body":        "Se hallaron %d carpeta(s) (%s) de %s. ¿Limpiar solo cachés seguros [C] o todos sus datos [A]?",
	"tui.modal.apps.keys":        "C Solo Cachés Seguros  A Todos sus Datos  Esc Cancelar",
	"tui.apps.bundle":            "Paquete de app",
	"tui.apps.last-used":         "Último uso",
	"tui.apps.hint":              "Presiona Enter para buscar cachés y sobras de esta app.",
	"tui.badge.safe":             "SEGURO",
	"tui.badge.ask":              "REVISAR",
	"tui.badge.danger":           "PELIGRO",
	"tui.update.label":           "U:Actualizar",
	"tui.modal.update.title":     "Actualizar mistah",
	"tui.modal.update.checking":  "Consultando última versión en GitHub Releases...",
	"tui.modal.update.updating":  "Actualizando vía %s...",

	// ---- Self-updater (mistah update) ----
	"cli.update.short":           "Busca actualizaciones y actualiza mistah vía Homebrew, Scoop o binario verificado",
	"cli.flag.update.check":      "Solo verifica si existe una versión nueva sin instalarla",
	"cli.flag.update.yes":        "Instala la actualización disponible sin pedir confirmación",
	"update.checking":            "Consultando la última versión en GitHub...",
	"update.up-to-date":          "mistah %s ya está en la última versión.",
	"update.available":           "Nueva versión disponible: %s → %s (método: %s)",
	"update.confirm":             "¿Actualizar ahora? [s/N] ",
	"update.Cancelled":           "Actualización cancelada.",
	"update.running":             "Actualizando mistah a %s vía %s...",
	"update.success":             "¡mistah se actualizó correctamente a %s!",
	"update.err.perm":            "Permiso denegado en %s. Ejecuta: sudo mistah update",
	"update.err.check":           "No se pudo verificar actualizaciones: %v",
	"update.err.apply":           "Falló la actualización: %v",
	"update.method.homebrew":     "Homebrew (brew upgrade --cask mistah)",
	"update.method.scoop":        "Scoop (scoop update mistah)",
	"update.method.standalone":   "binario oficial de GitHub Releases (SHA-256)",

	// ---- Launcher shortcut & app icon (mistah shortcut / [I]) ----
	"cli.shortcut.short":         "Instala o elimina el ícono de acceso directo de Mistah en tu sistema",
	"cli.flag.shortcut.remove":   "Elimina el ícono de Mistah instalado previamente",
	"cli.flag.shortcut.desktop":  "Agrega también un acceso directo en el Escritorio",
	"tui.shortcut.label":         "I:Ícono",
	"tui.modal.shortcut.title":   "Ícono de Acceso Directo",
	"tui.modal.shortcut.busy":    "Instalando ícono de Mistah en tu sistema...",
	"shortcut.installed":         "Ícono de Mistah instalado en: %s",
	"shortcut.desktop-added":     "Acceso directo en Escritorio: %s",
	"shortcut.removed":           "Ícono de Mistah eliminado: %s",
	"shortcut.not-found":         "No había ningún ícono de Mistah instalado.",
	"shortcut.err":               "No se pudo configurar el ícono de acceso directo: %v",
	"shortcut.hint.darwin":       "Ya puedes abrir Mistah desde Spotlight, Launchpad o ~/Applications/Mistah.app.",
	"shortcut.hint.windows":      "Ya puedes abrir Mistah desde el Menú Inicio de Windows (Mistah).",
	"shortcut.hint.linux":        "Ya puedes abrir Mistah desde el menú de aplicaciones de tu escritorio.",
}
