//go:build linux

package caches

import (
	"path/filepath"

	"github.com/sistematlan/mistah/internal/item"
)

func platformPathCaches(home string) []pathCache {
	return []pathCache{
		{"npm", "npm cache", "npm", ".npm/_cacache", "downloaded packages", item.RiskSafe},
		{"npm-npx", "npm npx cache", "npm", ".npm/_npx", "one-shot npx executions", item.RiskSafe},
		{"npm-logs", "npm logs", "npm", ".npm/_logs", "old install logs", item.RiskSafe},
		{"pnpm", "pnpm store", "pnpm", ".local/share/pnpm/store", "global content-addressable store", item.RiskSafe},
		{"yarn", "yarn cache", "yarn", ".cache/yarn", "downloaded packages", item.RiskSafe},
		{"yarn-berry", "yarn berry cache", "yarn", ".yarn/berry/cache", "downloaded packages (Yarn 2+)", item.RiskSafe},
		{"bun", "Bun install cache", "bun", ".bun/install/cache", "downloaded Bun packages", item.RiskSafe},
		{"deno", "Deno cache", "deno", ".cache/deno", "cached modules & compilation artifacts", item.RiskSafe},
		{"go", "Go build cache", "go", ".cache/go-build", "compilation cache", item.RiskSafe},
		{"pip", "pip cache", "pip", ".cache/pip", "wheels & http cache", item.RiskSafe},
		{"uv", "uv cache", "uv", ".cache/uv", "Python package cache", item.RiskSafe},
		{"composer", "Composer cache", "composer", ".cache/composer", "PHP packages", item.RiskSafe},
		{"gradle", "Gradle cache", "gradle", ".gradle/caches", "downloaded JARs & build cache", item.RiskSafe},
		{"node-gyp", "node-gyp cache", "node-gyp", ".cache/node-gyp", "native build headers", item.RiskSafe},
		{"playwright", "Playwright browsers", "playwright", ".cache/ms-playwright", "headless browser binaries (reinstall via npx playwright install)", item.RiskSafe},
		{"puppeteer", "Puppeteer browsers", "puppeteer", ".cache/puppeteer", "headless Chromium binaries", item.RiskSafe},
		{"cypress", "Cypress binary cache", "cypress", ".cache/Cypress", "cached Cypress runner binaries", item.RiskSafe},
	}
}

func jetBrainsRoot(home string) string {
	return filepath.Join(home, ".cache", "JetBrains")
}
