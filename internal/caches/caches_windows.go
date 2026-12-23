//go:build windows

package caches

import (
	"path/filepath"

	"github.com/sistematlan/mistah/internal/item"
)

func platformPathCaches(home string) []pathCache {
	return []pathCache{
		{"npm", "npm cache", "npm", "AppData/Local/npm-cache/_cacache", "downloaded packages", item.RiskSafe},
		{"npm-npx", "npm npx cache", "npm", "AppData/Local/npm-cache/_npx", "one-shot npx executions", item.RiskSafe},
		{"npm-logs", "npm logs", "npm", "AppData/Local/npm-cache/_logs", "old install logs", item.RiskSafe},
		{"pnpm", "pnpm store", "pnpm", "AppData/Local/pnpm/store", "global content-addressable store", item.RiskSafe},
		{"yarn", "yarn cache", "yarn", "AppData/Local/Yarn/Cache", "downloaded packages", item.RiskSafe},
		{"yarn-berry", "yarn berry cache", "yarn", "AppData/Local/Yarn/Berry/cache", "downloaded packages (Yarn 2+)", item.RiskSafe},
		{"bun", "Bun install cache", "bun", ".bun/install/cache", "downloaded Bun packages", item.RiskSafe},
		{"deno", "Deno cache", "deno", "AppData/Local/deno", "cached modules & compilation artifacts", item.RiskSafe},
		{"go", "Go build cache", "go", "AppData/Local/go-build", "compilation cache", item.RiskSafe},
		{"pip", "pip cache", "pip", "AppData/Local/pip/Cache", "wheels & http cache", item.RiskSafe},
		{"uv", "uv cache", "uv", "AppData/Local/uv/cache", "Python package cache", item.RiskSafe},
		{"composer", "Composer cache", "composer", "AppData/Local/Composer", "PHP packages", item.RiskSafe},
		{"gradle", "Gradle cache", "gradle", ".gradle/caches", "downloaded JARs & build cache", item.RiskSafe},
		{"node-gyp", "node-gyp cache", "node-gyp", "AppData/Local/node-gyp/Cache", "native build headers", item.RiskSafe},
		{"playwright", "Playwright browsers", "playwright", "AppData/Local/ms-playwright", "headless browser binaries", item.RiskSafe},
		{"puppeteer", "Puppeteer browsers", "puppeteer", ".cache/puppeteer", "headless Chromium binaries", item.RiskSafe},
		{"cypress", "Cypress binary cache", "cypress", "AppData/Local/Cypress/Cache", "cached Cypress runner binaries", item.RiskSafe},
		{"nuget-packages", "NuGet packages", "nuget", ".nuget/packages", "restored NuGet packages; re-downloaded on next restore", item.RiskSafe},
		{"nuget-http", "NuGet http cache", "nuget", "AppData/Local/NuGet/v3-cache", "NuGet HTTP response cache", item.RiskSafe},
	}
}

func jetBrainsRoot(home string) string {
	return filepath.Join(home, "AppData", "Local", "JetBrains")
}
