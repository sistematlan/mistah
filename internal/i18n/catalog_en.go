package i18n

// english is the source-of-truth catalog. Every key MUST exist here.
// Other languages may be incomplete and fall back to these strings.
//
// Convention for keys:
//
//	<area>.<entity>.<field>[.simple|.advanced]
//
// Examples:
//
//	caches.npm.name             — short label shown in tables
//	caches.npm.detail.simple    — phrasing for non-developers
//	caches.npm.detail.advanced  — phrasing with technical terms
//	risk.safe                   — risk badge label
//	cmd.scan.header             — section header in `mistah scan`
//
// Strings may include fmt directives; callers pass args through T(key, args...).
var english = map[string]string{
	// ---- Risk labels ----
	"risk.safe":      "safe (regenerable cache)",
	"risk.ask":       "ask before (may contain user data)",
	"risk.dangerous": "dangerous (irreversible)",

	// ---- Caches: npm ----
	"caches.npm.name":            "npm cache",
	"caches.npm.detail.advanced": "downloaded packages",
	"caches.npm.detail.simple":   "Downloaded Node.js packages",

	"caches.npm-npx.name":            "npm npx cache",
	"caches.npm-npx.detail.advanced": "one-shot npx executions",
	"caches.npm-npx.detail.simple":   "Temporary tools run with npx",

	"caches.npm-logs.name":            "npm logs",
	"caches.npm-logs.detail.advanced": "old install logs",
	"caches.npm-logs.detail.simple":   "Old npm install logs",

	// ---- Caches: pnpm ----
	"caches.pnpm.name":            "pnpm store",
	"caches.pnpm.detail.advanced": "global content-addressable store",
	"caches.pnpm.detail.simple":   "Shared cache of pnpm packages",

	// ---- Caches: yarn ----
	"caches.yarn.name":            "yarn cache",
	"caches.yarn.detail.advanced": "downloaded packages",
	"caches.yarn.detail.simple":   "Downloaded Yarn packages",

	"caches.yarn-berry.name":            "yarn berry cache",
	"caches.yarn-berry.detail.advanced": "downloaded packages (Yarn 2+)",
	"caches.yarn-berry.detail.simple":   "Downloaded Yarn 2+ packages",

	// ---- Caches: bun / deno / gradle / cocoapods ----
	"caches.bun.name":            "Bun install cache",
	"caches.bun.detail.advanced": "downloaded Bun packages",
	"caches.bun.detail.simple":   "Downloaded Bun packages",

	"caches.deno.name":            "Deno cache",
	"caches.deno.detail.advanced": "cached modules & compilation artifacts",
	"caches.deno.detail.simple":   "Cached Deno modules",

	"caches.gradle.name":            "Gradle cache",
	"caches.gradle.detail.advanced": "downloaded JARs & build cache",
	"caches.gradle.detail.simple":   "Cached Java/Android Gradle packages",

	"caches.cocoapods.name":            "CocoaPods cache",
	"caches.cocoapods.detail.advanced": "downloaded iOS/macOS pod specs & tarballs",
	"caches.cocoapods.detail.simple":   "Cached CocoaPods libraries",

	// ---- Caches: headless browsers & nuget ----
	"caches.playwright.name":            "Playwright browsers",
	"caches.playwright.detail.advanced": "headless browser binaries (reinstall via npx playwright install)",
	"caches.playwright.detail.simple":   "Downloaded test browsers for Playwright",

	"caches.puppeteer.name":            "Puppeteer browsers",
	"caches.puppeteer.detail.advanced": "headless Chromium binaries",
	"caches.puppeteer.detail.simple":   "Downloaded Chromium binaries for Puppeteer",

	"caches.cypress.name":            "Cypress binary cache",
	"caches.cypress.detail.advanced": "cached Cypress runner binaries",
	"caches.cypress.detail.simple":   "Downloaded Cypress test runner versions",

	"caches.nuget-packages.name":            "NuGet packages",
	"caches.nuget-packages.detail.advanced": "restored NuGet packages; re-downloaded on next restore",
	"caches.nuget-packages.detail.simple":   "Downloaded .NET NuGet packages",

	"caches.nuget-http.name":            "NuGet HTTP cache",
	"caches.nuget-http.detail.advanced": "NuGet HTTP response cache",
	"caches.nuget-http.detail.simple":   "Temporary .NET NuGet download cache",

	// ---- Caches: brew ----
	"caches.brew.name":            "Homebrew cache",
	"caches.brew.detail.advanced": "downloaded bottles & sources",
	"caches.brew.detail.simple":   "Old Homebrew installation files",

	// ---- Caches: jetbrains ----
	"caches.jetbrains.name":            "JetBrains cache",
	"caches.jetbrains.detail.advanced": "indexes and logs",
	"caches.jetbrains.detail.simple":   "Indexes and caches of JetBrains IDEs (PhpStorm, IntelliJ…)",

	"caches.jetbrains-old.detail.simple":   "Old version of %s — current is %s",
	"caches.jetbrains-old.detail.advanced": "%s old version (latest: %s)",

	// ---- Caches: go ----
	"caches.go.name":            "Go build cache",
	"caches.go.detail.advanced": "compilation cache",
	"caches.go.detail.simple":   "Go compilation cache",

	// ---- Caches: pip / uv / composer / node-gyp ----
	"caches.pip.name":            "pip cache",
	"caches.pip.detail.advanced": "wheels & http cache",
	"caches.pip.detail.simple":   "Cache of Python packages",

	"caches.uv.name":            "uv cache",
	"caches.uv.detail.advanced": "Python package cache",
	"caches.uv.detail.simple":   "Cache of the uv Python package manager",

	"caches.composer.name":            "Composer cache",
	"caches.composer.detail.advanced": "PHP packages",
	"caches.composer.detail.simple":   "Cache of PHP packages",

	"caches.node-gyp.name":            "node-gyp cache",
	"caches.node-gyp.detail.advanced": "native build headers",
	"caches.node-gyp.detail.simple":   "Files used to compile native Node.js modules",

	// (Chrome and Firefox keys moved to internal/appcache/browsers.go in PR 4.)

	// ---- Caches: cargo ----
	"caches.cargo-cache.name":            "Cargo registry cache",
	"caches.cargo-cache.detail.advanced": "downloaded crates",
	"caches.cargo-cache.detail.simple":   "Downloaded Rust packages",

	"caches.cargo-src.name":            "Cargo registry sources",
	"caches.cargo-src.detail.advanced": "extracted crate sources",
	"caches.cargo-src.detail.simple":   "Extracted Rust package sources",

	"caches.cargo-git.name":            "Cargo git checkouts",
	"caches.cargo-git.detail.advanced": "git dependencies",
	"caches.cargo-git.detail.simple":   "Rust dependencies from Git",

	// ---- Caches: xcode ----
	"caches.xcode-derived.name":            "Xcode DerivedData",
	"caches.xcode-derived.detail.advanced": "build artifacts",
	"caches.xcode-derived.detail.simple":   "Xcode build files (regenerate when you compile)",

	"caches.xcode-archives.name":            "Xcode Archives",
	"caches.xcode-archives.detail.advanced": "release .xcarchive bundles & dSYMs — review before deleting",
	"caches.xcode-archives.detail.simple":   "Release app archives (ask before deleting)",

	"caches.xcode-ios-support.name":            "iOS DeviceSupport",
	"caches.xcode-ios-support.detail.advanced": "symbol files for old iOS versions",
	"caches.xcode-ios-support.detail.simple":   "Symbols for old iOS versions",

	"caches.xcode-simulator.name":            "CoreSimulator caches",
	"caches.xcode-simulator.detail.advanced": "simulator caches",
	"caches.xcode-simulator.detail.simple":   "Cache of iOS simulators",

	// ---- Caches: docker ----
	"caches.docker.name":            "Docker reclaimable",
	"caches.docker.detail.advanced": "dangling images & build cache (stopped containers & volumes preserved)",
	"caches.docker.detail.simple":   "Unused Docker images and build cache (stopped containers and databases are kept)",

	// ---- Orphans ----
	"orphans.docker-leftover.name":            "Docker Desktop leftover",
	"orphans.docker-leftover.detail.advanced": "Docker.app is uninstalled but its container data remains",
	"orphans.docker-leftover.detail.simple":   "Docker data left behind after uninstalling the app",

	"orphans.whatsapp-media.name":            "WhatsApp media",
	"orphans.whatsapp-media.detail.advanced": "downloaded photos/videos/audio (chats not affected)",
	"orphans.whatsapp-media.detail.simple":   "Photos, videos and audio downloaded by WhatsApp (chats are kept)",

	// ---- Downloads subcategories ----
	"downloads.installer.detail.simple":           "Installer; %s is already installed",
	"downloads.installer.detail.advanced":         "installer; %s already installed",
	"downloads.archive-extracted.detail.simple":   "Compressed file already extracted in ./%[1]s/",
	"downloads.archive-extracted.detail.advanced": "%[2]s archive already extracted in ./%[1]s/",
	"downloads.project-folder.detail.simple":      "Project folder with node_modules (probably abandoned)",
	"downloads.project-folder.detail.advanced":    "project folder with node_modules/target/dist (likely abandoned)",
	"downloads.db-dump.detail.simple":             "Old database dump (>30 days)",
	"downloads.db-dump.detail.advanced":           "database dump (>30 days)",
	"downloads.old-video.detail.simple":           "Old video (>90 days)",
	"downloads.old-video.detail.advanced":         "video (>90 days)",
	"downloads.old-archive.detail.simple":         "Old compressed file (>90 days)",
	"downloads.old-archive.detail.advanced":       "compressed archive (>90 days)",
	"downloads.large-other.detail.simple":         "Large file — review before deleting",
	"downloads.large-other.detail.advanced":       "unclassified large file — review before deleting",
	"downloads.sub.installer-with-app":            "Installers (app already installed)",
	"downloads.sub.archive-extracted":             "Archives (already extracted)",
	"downloads.sub.project-folder":                "Project folders in Downloads",
	"downloads.sub.db-dump":                       "Stale database dumps (>30d)",
	"downloads.sub.old-video":                     "Old videos (>90d)",
	"downloads.sub.old-archive":                   "Old archives (>90d)",
	"downloads.sub.large-other":                   "Other large files (>100 MB)",

	// ---- System (Trash, Mail, QuickLook) ----
	"system.trash.name":            "Trash",
	"system.trash.detail.simple":   "%d files in the Trash (oldest %d days ago)",
	"system.trash.detail.advanced": "%d items, oldest %d days; emptying is permanent",

	"system.mail-downloads.name":            "Mail attachments",
	"system.mail-downloads.detail.simple":   "Files downloaded from emails; Mail re-fetches them when needed",
	"system.mail-downloads.detail.advanced": "Mail attachment downloads cache; re-fetched on demand",

	"system.quicklook.name":            "QuickLook thumbnails",
	"system.quicklook.detail.simple":   "Finder previews; macOS regenerates them on use",
	"system.quicklook.detail.advanced": "QuickLook thumbnail cache; macOS repopulates on demand",

	"system.temp.name":            "Temporary system files",
	"system.temp.detail.simple":   "%d old temporary files (>%d days); apps recreate them when needed",
	"system.temp.detail.advanced": "%d scratch files in temp dir older than %d days",

	"system.thumbcache.name":            "File manager thumbnails",
	"system.thumbcache.detail.simple":   "Folder preview thumbnails; recreated automatically as you browse",
	"system.thumbcache.detail.advanced": "Explorer / freedesktop thumbnail cache database",

	"system.shader-cache.name":            "%s shader cache",
	"system.shader-cache.detail.simple":   "Compiled graphics shaders for %s; games and apps rebuild them automatically",
	"system.shader-cache.detail.advanced": "%s compiled GPU shader cache (regenerable)",

	"system.wer.name":            "Old crash dumps & error reports",
	"system.wer.detail.simple":   "Old app crash diagnostics; safe to remove",
	"system.wer.detail.advanced": "Windows Error Reporting archives & user crash dumps",

	"system.flatpak-cache.detail.simple":   "Temporary cache for Flatpak app %s; rebuilt on use",
	"system.flatpak-cache.detail.advanced": "Flatpak XDG_CACHE_HOME under ~/.var/app/%s/cache",

	"system.logs.detail.simple":   "Old %s logs; the app rewrites them as you use it",
	"system.logs.detail.advanced": "%s logs under ~/Library/Logs (regenerable)",

	"system.crash-reports.detail.simple":   "%d old crash reports (older than %d days)",
	"system.crash-reports.detail.advanced": "%d crash reports with mtime > %d days",

	"system.snapshots.detail.simple":   "%d Time Machine local snapshots; macOS rebuilds them if needed",
	"system.snapshots.detail.advanced": "%d TM local snapshots; tmutil deletelocalsnapshots per snapshot",

	"system.imessage.detail.simple":   "%d iMessage attachments older than %d months; chats are kept",
	"system.imessage.detail.advanced": "%d files in Messages/Attachments with mtime > %d months (chat.db untouched)",

	// ---- Device (.ipsw firmware caches) ----
	"device.ipsw.name":            "iOS update",
	"device.ipsw.detail.simple":   "iOS installer for %s (version %s); Apple re-serves on demand",
	"device.ipsw.detail.advanced": ".ipsw firmware for %s %s; Apple re-serves on demand",

	"device.ios-backup.detail.simple":   "Backup of %s; last backed up %d days ago",
	"device.ios-backup.detail.advanced": "MobileSync backup of %s, mtime %d days ago; review before deleting",

	// ---- Dev (old Xcode simulators & stale project artifacts) ----
	"dev.xcode-simulator.detail.simple":   "Simulator %s on runtime %s (no longer available)",
	"dev.xcode-simulator.detail.advanced": "CoreSimulator device %s, runtime %s unavailable",

	"dev.project-artifact.detail.simple":   "Inactive project (%d days); rebuildable via %s",
	"dev.project-artifact.detail.advanced": "inactive %dd; regenerable via %s",

	// ---- App caches (Spotify, Slack, Discord, Zoom, Teams, etc.) ----
	// Single key with %s = app name. Avoids 60 keys for 30 apps × 2 langs.
	"appcache.detail.simple":   "Cache for %s; the app rebuilds it on use",
	"appcache.detail.advanced": "%s cache (regenerable on demand)",

	// Browser-specific phrasing — "browsing" reads better than "use".
	"appcache.browser.detail.simple":   "%s cache; the browser rebuilds it as you browse",
	"appcache.browser.detail.advanced": "%s HTTP/asset cache (regenerable on browse)",

	// ---- Categories (subcommand groupings) ----
	"category.cache.simple":      "Temporary files of dev tools",
	"category.cache.advanced":    "Developer caches",
	"category.orphan.simple":     "Leftover data from uninstalled apps",
	"category.orphan.advanced":   "Orphan data",
	"category.download.simple":   "Files in your Downloads folder",
	"category.download.advanced": "Downloads",
	"category.system.simple":     "Space macOS and its apps build up over time",
	"category.system.advanced":   "System (Trash, Mail, QuickLook, snapshots)",
	"category.device.simple":     "Data from your iPhone, iPad and synced devices",
	"category.device.advanced":   "Synced devices",

	// ---- Common UI strings ----
	"ui.size":                  "size",
	"ui.tool":                  "tool",
	"ui.detail":                "detail",
	"ui.note":                  "note",
	"ui.path":                  "path",
	"ui.risk":                  "risk",
	"ui.age":                   "age",
	"ui.file":                  "file",
	"ui.today":                 "today",
	"ui.days-ago":              "%d days ago",
	"ui.never-used":            "never",
	"ui.empty":                 "—",
	"ui.total":                 "Total",
	"ui.recoverable":           "recoverable",
	"ui.requires-confirmation": "requires confirmation",
	"ui.nothing":               "Nothing to clean. Disk is in order.",
	"ui.dry-run-mode":          "Mode: dry-run (nothing will be deleted)",

	// ---- Cleaner prompts ----
	"cleaner.prompt":           "[y/N/v=view/q=quit] ",
	"cleaner.prompt.dangerous": "TYPE the exact name (%q) or empty to cancel:\n  > ",
	"cleaner.removing":         "removing %s ... ",
	"cleaner.ok":               "ok",
	"cleaner.failed":           "FAILED: %v",
	"cleaner.dry-prefix":       "[dry-run] would remove: ",
	"cleaner.summary":          "Summary: %d removed, %d skipped, %d failed",
	"cleaner.freed":            "Space freed: %s (of %s planned)",
	"cleaner.plan":             "Plan: %d items, %s recoverable",
	"cleaner.user-quit":        "user quit",
	"cleaner.user-declined":    "user declined",

	// ---- Wizard ----
	"wizard.tagline":             "Clean up your computer, the open-source way.",
	"wizard.scanning":            "Scanning your disk...",
	"wizard.menu.header":         "What kind of cleanup would you like?",
	"wizard.menu.prompt":         "Choice [1-4]: ",
	"wizard.menu.cancel":         "Cancel — don't delete anything",
	"wizard.menu.dev-detected":   "Detected dev tools — your developer caches are included too.",
	"wizard.cancelled":           "Cancelled. Nothing was deleted.",
	"wizard.thanks":              "Done. Thanks for using mistah.",
	"wizard.coffee":              "☕ Saved you some space? Buy us a coffee: https://buymeacoffee.com/sistematlan",
	"wizard.level.light.name":           "Light",
	"wizard.level.light.desc":           "App & browser caches, Trash, and thumbnails",
	"wizard.level.light.desc.windows":   "App & browser caches, Recycle Bin, and thumbnails",
	"wizard.level.light.desc.linux":     "App & browser caches (~/.cache), Trash, and thumbnails",
	"wizard.level.standard.name":        "Standard",
	"wizard.level.standard.desc":        "Light + macOS System Data snapshots, logs & dev caches",
	"wizard.level.standard.desc.windows": "Light + Windows temp files, crash dumps, logs & dev caches",
	"wizard.level.standard.desc.linux":  "Light + temp files, old logs, Docker & dev caches",
	"wizard.level.deep.name":            "Deep",
	"wizard.level.deep.desc":            "Standard + iPhone backups, Downloads & leftovers (asks each)",
	"wizard.level.deep.desc.windows":    "Standard + Downloads folder, backups & leftover app data",
	"wizard.level.deep.desc.linux":      "Standard + Downloads folder & leftover uninstalled app data",
	"wizard.confirm.level":       "Level",
	"wizard.confirm.items":       "items",
	"wizard.confirm.prompt":      "Proceed? [y/N] ",
	"wizard.review.header":       "Now let's review the files that might be yours, one by one.",
	"wizard.review.subtitle":     "These may hold your data: confirm each one with y/N (v=view contents, q=quit).",

	// ---- Projects, Apps & Scan CLI ----
	"projects.yes":             "yes",
	"projects.no":              "no",
	"projects.col.name":        "Project",
	"projects.col.git":         "Git",
	"projects.col.last-commit": "Last commit",
	"projects.col.remote":      "Remote",
	"projects.col.size":        "Total",
	"projects.col.artifacts":   "Artifacts",
	"projects.summary":         "Total across %d projects: %s (regenerable build/deps artifacts: %s)",
	"projects.not-found":       "Workspace folder %s does not exist. Pass --path <dir> to scan your projects.",
	"apps.col.name":            "Application",
	"apps.col.size":            "Size",
	"apps.col.last-used":       "Last used",
	"scan.disk.header":         "Disk",
	"scan.disk.line":           "  Total: %s  Used: %s  Free: %s (%.0f%%)",
	"scan.apps.line":           "Installed apps: %d  (unused >90d: %d)",
	"scan.group.dev-advanced":  "Stale dev artifacts & simulators",
	"scan.total.line":          "Estimated reclaimable: %s",
	"scan.hint.line":           "Run `mistah clean --dry-run` to preview what would be removed.",

	// ---- Cleaner descriptions & previews ----
	"cleaner.preview.contents":     "Contents of %s:",
	"cleaner.preview.cannot-read":  "(cannot read %s: %v)",
	"cleaner.preview.more":         "  ... and %d more",
	"cleaner.preview.none":         "(no preview available for %T)",
	"cleaner.describe.old-files":   "delete files older than %d days in %s",
	"cleaner.describe.trash":       "empty Trash (%s)",
	"cleaner.describe.recycle-bin": "empty Recycle Bin across all drives",
	"cleaner.preview.recycle-err":  "(could not query Recycle Bin: %v)",
	"cleaner.preview.recycle-info": "Recycle Bin: %d items, %d bytes",

	// ---- CLI Commands & Flags (--help) ----
	"cli.usage":                  "Usage:",
	"cli.aliases":                "Aliases:",
	"cli.examples":               "Examples:",
	"cli.commands":               "Available Commands:",
	"cli.additional-commands":    "Additional Commands:",
	"cli.flags":                  "Flags:",
	"cli.global-flags":           "Global Flags:",
	"cli.command-placeholder":    "[command]",
	"cli.more-info":              "Use \"%s [command] --help\" for more information about a command.",
	"cli.root.short":             "Clean your machine, the open-source way",
	"cli.root.long":              "mistah — scan disk, apps, developer caches, and projects. Reclaim space with explicit confirmation and zero telemetry.",
	"cli.version.short":          "Print version, git commit, and build date",
	"cli.help.short":             "Help about any command",
	"cli.completion.short":       "Generate the autocompletion script for the specified shell",
	"cli.scan.short":             "Full scan: disk usage, apps, and reclaimable space by category",
	"cli.caches.short":           "Detect developer tool and package manager caches",
	"cli.orphans.short":          "Detect orphaned app data and oversized media caches",
	"cli.downloads.short":        "Analyze ~/Downloads for duplicate installers, archives, and stale dumps",
	"cli.projects.short":         "Analyze source code repositories and regenerable build artifacts",
	"cli.apps.short":             "List installed applications with size and last-used date",
	"cli.clean.short":            "Interactive cleanup with item-by-item confirmation",
	"cli.clean.long":             "Walk detected caches and optional categories, prompting y/N/v(iew)/q(uit) per item.\nUse --dry-run to preview without deleting anything.",
	"cli.clean.examples":         "  mistah clean --dry-run                # preview developer caches only\n  mistah clean --dry-run --json         # structured JSON report without deleting\n  mistah clean                          # interactive, developer caches only\n  mistah clean --include-projects       # also node_modules/artifacts in inactive projects (>45d)\n  mistah clean --include-system         # also Trash, app caches, snapshots, logs\n  mistah clean --all                    # every category (equivalent to wizard Deep)\n  mistah clean --yes                    # non-interactive confirmation (CI)",
	"cli.flag.help":              "help for %s",
	"cli.flag.version":           "version for mistah",
	"cli.flag.lang":              "Language (es | en). Auto-detects from OS / $LANG by default.",
	"cli.flag.advanced":          "Show technical details and full filesystem paths (developer mode).",
	"cli.flag.json":              "Emit structured JSON output (scripting / CI).",
	"cli.flag.projects.path":     "Root workspace directory to scan",
	"cli.flag.clean.dry-run":     "Preview what would be removed without deleting anything",
	"cli.flag.clean.yes":         "Confirm all items automatically (non-interactive / CI)",
	"cli.flag.clean.system":      "Include system & app caches (Trash, browsers, Time Machine snapshots, logs)",
	"cli.flag.clean.projects":    "Include node_modules & build artifacts in inactive projects (>45 days)",
	"cli.flag.clean.device":      "Include synced device data (iPhone/iPad backups, iOS firmware)",
	"cli.flag.clean.orphans":     "Include orphaned data from uninstalled apps & media",
	"cli.flag.clean.downloads":   "Include smart candidates from ~/Downloads",
	"cli.flag.clean.all":         "Include every category (equivalent to wizard Deep level)",
	"cli.flag.classic":           "Use classic line-by-line text wizard instead of full-screen TUI.",

	// ---- Full-Screen Retro TUI (Turbo Vision + Pixel Broom) ----
	"tui.tab.quick":              "1:Quick Sweep",
	"tui.tab.explorer":           "2:Explorer",
	"tui.tab.apps":               "3:Apps & Leftovers",
	"tui.theme.label":            "T:Theme",
	"tui.lang.label":             "L:Lang",
	"tui.win.stage":              "Live Broom",
	"tui.win.disk":               "Disk Map",
	"tui.win.levels":             "Select Cleanup Depth",
	"tui.win.explorer":           "Reclaimable Items",
	"tui.win.detail":             "Inspector",
	"tui.win.apps":               "Installed Applications",
	"tui.win.leftovers":          "App Caches & Associated Data",
	"tui.disk.used":              "Used",
	"tui.disk.reclaim":           "Reclaimable",
	"tui.disk.free":              "Free",
	"tui.scanning":               "Scanning disk, caches & apps...",
	"tui.sweeping":               "Sweeping selected items...",
	"tui.status.ready":           "Ready — %s reclaimable across %d items",
	"tui.status.selected":        "%d selected (%s)",
	"tui.keys.quick":             "↑↓ Level  Enter Sweep  1-3 Tabs  I Icon  T Theme  L Lang  Q Quit",
	"tui.keys.explorer":          "↑↓ Move  Space Mark  A All-Safe  V Preview  Enter Sweep  T Theme  Q Quit",
	"tui.keys.apps":              "↑↓ App  Enter Inspect/Clean App Data  1-3 Tabs  T Theme  Q Quit",
	"tui.keys.modal":             "Enter/Y Confirm  Esc/N Cancel",
	"tui.modal.confirm.title":    "Confirm Cleanup",
	"tui.modal.confirm.body":     "Ready to sweep %d selected item(s) (%s)?",
	"tui.modal.confirm.safe":     "Only safe regenerable caches selected (logins & data untouched).",
	"tui.modal.confirm.ask":      "Includes %d review item(s) — verify selection before confirming.",
	"tui.modal.done.title":       "Cleanup Complete",
	"tui.modal.preview.title":    "Item Preview",
	"tui.modal.apps.title":       "App Data Cleanup",
	"tui.modal.apps.empty":       "No safe caches or user leftovers detected for %s.",
	"tui.modal.apps.body":        "Found %d cache/support folder(s) (%s) for %s. Clean safe caches only [C] or all user data [A]?",
	"tui.modal.apps.keys":        "C Safe Caches Only  A All App Data  Esc Cancel",
	"tui.apps.bundle":            "App bundle",
	"tui.apps.last-used":         "Last opened",
	"tui.apps.hint":              "Press Enter to scan ~/Library caches & leftovers for this app.",
	"tui.badge.safe":             "SAFE",
	"tui.badge.ask":              "REVIEW",
	"tui.badge.danger":           "DANGER",
	"tui.update.label":           "U:Update",
	"tui.modal.update.title":     "Software Update",
	"tui.modal.update.checking":  "Checking GitHub Releases for updates...",
	"tui.modal.update.updating":  "Installing update via %s...",

	// ---- Self-updater (mistah update) ----
	"cli.update.short":           "Check for updates and upgrade mistah via Homebrew, Scoop, or verified binary",
	"cli.flag.update.check":      "Only check if a newer version is available without installing",
	"cli.flag.update.yes":        "Install available update without asking for confirmation",
	"update.checking":            "Checking latest release on GitHub...",
	"update.up-to-date":          "mistah %s is already up to date.",
	"update.available":           "New version available: %s → %s (method: %s)",
	"update.confirm":             "Upgrade now? [y/N] ",
	"update.Cancelled":           "Update cancelled.",
	"update.running":             "Updating mistah to %s via %s...",
	"update.success":             "Successfully updated mistah to %s!",
	"update.err.perm":            "Permission denied updating %s. Re-run with: sudo mistah update",
	"update.err.check":           "Could not check updates: %v",
	"update.err.apply":           "Update failed: %v",
	"update.method.homebrew":     "Homebrew (brew upgrade --cask mistah)",
	"update.method.scoop":        "Scoop (scoop update mistah)",
	"update.method.standalone":   "verified GitHub Release binary (SHA-256)",

	// ---- Launcher shortcut & app icon (mistah shortcut / [I]) ----
	"cli.shortcut.short":         "Install or remove the Mistah launcher icon on your system",
	"cli.flag.shortcut.remove":   "Remove a previously installed Mistah launcher shortcut",
	"cli.flag.shortcut.desktop":  "Also place a shortcut on your Desktop",
	"tui.shortcut.label":         "I:Icon",
	"tui.modal.shortcut.title":   "App Launcher Icon",
	"tui.modal.shortcut.busy":    "Installing Mistah launcher icon...",
	"shortcut.installed":         "Installed Mistah launcher icon at: %s",
	"shortcut.desktop-added":     "Desktop shortcut created at: %s",
	"shortcut.removed":           "Removed Mistah launcher shortcut: %s",
	"shortcut.not-found":         "No Mistah launcher shortcut was installed.",
	"shortcut.err":               "Could not update launcher shortcut: %v",
	"shortcut.hint.darwin":       "Open Mistah anytime from Spotlight, Launchpad, or ~/Applications/Mistah.app.",
	"shortcut.hint.windows":      "Open Mistah anytime from the Windows Start Menu (Mistah).",
	"shortcut.hint.linux":        "Open Mistah anytime from your Desktop Environment application launcher.",
}
