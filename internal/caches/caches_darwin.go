//go:build darwin

package caches

import (
	"path/filepath"

	"github.com/sistematlan/mistah/internal/item"
)

// platformPathCaches returns path-based dev caches for macOS.
// Entries default to RiskSafe unless explicitly marked RiskAskBefore.
func platformPathCaches(home string) []pathCache {
	return []pathCache{
		{"npm", "npm cache", "npm", ".npm/_cacache", "downloaded packages", item.RiskSafe},
		{"npm-npx", "npm npx cache", "npm", ".npm/_npx", "one-shot npx executions", item.RiskSafe},
		{"npm-logs", "npm logs", "npm", ".npm/_logs", "old install logs", item.RiskSafe},
		{"pnpm", "pnpm store", "pnpm", "Library/pnpm/store", "global content-addressable store", item.RiskSafe},
		{"yarn", "yarn cache", "yarn", ".yarn/cache", "downloaded packages", item.RiskSafe},
		{"bun", "Bun install cache", "bun", ".bun/install/cache", "downloaded Bun packages", item.RiskSafe},
		{"deno", "Deno cache", "deno", "Library/Caches/deno", "cached modules & compilation artifacts", item.RiskSafe},
		{"brew", "Homebrew cache", "brew", "Library/Caches/Homebrew", "downloaded bottles & sources", item.RiskSafe},
		{"jetbrains", "JetBrains cache", "jetbrains", "Library/Caches/JetBrains", "indexes & logs", item.RiskSafe},
		{"go", "Go build cache", "go", "Library/Caches/go-build", "compilation cache", item.RiskSafe},
		{"pip", "pip cache", "pip", "Library/Caches/pip", "wheels & http cache", item.RiskSafe},
		{"uv", "uv cache", "uv", ".cache/uv", "Python package cache", item.RiskSafe},
		{"composer", "Composer cache", "composer", "Library/Caches/composer", "PHP packages", item.RiskSafe},
		{"gradle", "Gradle cache", "gradle", ".gradle/caches", "downloaded JARs & build cache", item.RiskSafe},
		{"cocoapods", "CocoaPods cache", "cocoapods", "Library/Caches/CocoaPods", "downloaded iOS/macOS pod specs & tarballs", item.RiskSafe},
		{"node-gyp", "node-gyp cache", "node-gyp", "Library/Caches/node-gyp", "native build headers", item.RiskSafe},
		{"playwright", "Playwright browsers", "playwright", "Library/Caches/ms-playwright", "headless browser binaries (reinstall via npx playwright install)", item.RiskSafe},
		{"puppeteer", "Puppeteer browsers", "puppeteer", ".cache/puppeteer", "headless Chromium binaries", item.RiskSafe},
		{"cypress", "Cypress binary cache", "cypress", "Library/Caches/Cypress", "cached Cypress runner binaries", item.RiskSafe},
		{"xcode-derived", "Xcode DerivedData", "xcode", "Library/Developer/Xcode/DerivedData", "build artifacts", item.RiskSafe},
		// Xcode Archives hold release .xcarchive bundles + production dSYMs; NEVER auto-delete without confirmation!
		{"xcode-archives", "Xcode Archives", "xcode", "Library/Developer/Xcode/Archives", "release .xcarchive bundles & dSYMs — review before deleting", item.RiskAskBefore},
		{"xcode-ios-support", "iOS DeviceSupport", "xcode", "Library/Developer/Xcode/iOS DeviceSupport", "symbol files for old iOS versions", item.RiskSafe},
		{"xcode-simulator", "CoreSimulator caches", "xcode", "Library/Developer/CoreSimulator/Caches", "simulator caches", item.RiskSafe},
	}
}

func jetBrainsRoot(home string) string {
	return filepath.Join(home, "Library", "Application Support", "JetBrains")
}
