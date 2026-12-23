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
	"wizard.level.light.name":    "Ligera",
	"wizard.level.light.desc":    "Cachés de apps, papelera, miniaturas — lo que toda Mac acumula",
	"wizard.level.standard.name": "Estándar",
	"wizard.level.standard.desc": "Ligera + Docker, Xcode, snapshots de Time Machine, logs",
	"wizard.level.deep.name":     "Profunda",
	"wizard.level.deep.desc":     "Estándar + huérfanos, Downloads, backups de iPhone (pregunta por ítem)",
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
}
