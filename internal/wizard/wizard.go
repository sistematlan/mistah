package wizard

import (
	"os"
	"runtime"

	"github.com/sistematlan/mistah/internal/inventory"
	"github.com/sistematlan/mistah/internal/item"
)

// Level enumerates the wizard presets.
type Level int

const (
	LevelLight Level = iota
	LevelStandard
	LevelDeep
)

// String returns a stable identifier used for i18n keys and logs.
func (l Level) String() string {
	switch l {
	case LevelLight:
		return "light"
	case LevelStandard:
		return "standard"
	case LevelDeep:
		return "deep"
	default:
		return "unknown"
	}
}

type Inventory = inventory.Inventory

var Scan = inventory.Scan

// PlanFor returns the items that the given level would attempt to remove.
func PlanFor(level Level, inv Inventory) []item.Item {
	safe, review := PlanForSplit(level, inv)
	if len(review) == 0 {
		return safe
	}
	out := make([]item.Item, 0, len(safe)+len(review))
	out = append(out, safe...)
	out = append(out, review...)
	return out
}

func isStandardSystemTool(tool string) bool {
	return tool == "tm-snapshots" || tool == "logs" || tool == "crash-reports" || tool == "temp"
}

func filterLightSystem(items []item.Item) []item.Item {
	out := make([]item.Item, 0, len(items))
	for _, it := range items {
		if isStandardSystemTool(it.Tool) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// PlanForSplit partitions items for a level into:
//
//	safe   — strictly RiskSafe items deletable after the level confirmation.
//	review — RiskAskBefore / RiskDangerous items that ALWAYS go through
//	         per-item confirmation, regardless of which bucket emitted them.
//
// Level membership:
//
//	Light:    Everyday System items (app/browser caches, Trash, QuickLook,
//	          Mail; excluding TM snapshots/logs/crash-reports) + safe path-based
//	          dev caches (excluding Xcode DerivedData/DeviceSupport/Docker).
//	Standard: Full System (adds TM snapshots, logs, crash reports, temp)
//	          + full Caches (adds Docker image/build prune, Xcode caches, and
//	          routes RiskAskBefore items like JetBrains old versions or Xcode
//	          Archives to per-item review).
//	Deep:     Standard + Orphans + Downloads + Device + DevAdvanced (including
//	          stale project build artifacts like node_modules in inactive repos).
func PlanForSplit(level Level, inv Inventory) (safe []item.Item, review []item.Item) {
	switch level {
	case LevelLight:
		s, r := splitByRisk(filterLightSystem(inv.System))
		s = append(s, filterLightCaches(inv.Caches)...)
		return dedupe(s), dedupe(r)

	case LevelStandard:
		s, r := splitByRisk(inv.System)
		cs, cr := splitByRisk(inv.Caches)
		s = append(s, cs...)
		r = append(r, cr...)
		return dedupe(s), dedupe(r)

	case LevelDeep:
		var allSafe, allReview []item.Item
		for _, bucket := range [][]item.Item{
			inv.System,
			inv.Caches,
			inv.Orphans,
			inv.Downloads,
			inv.Device,
			inv.DevAdvanced,
		} {
			bs, br := splitByRisk(bucket)
			allSafe = append(allSafe, bs...)
			allReview = append(allReview, br...)
		}
		return dedupe(allSafe), dedupe(allReview)

	default:
		return nil, nil
	}
}

func splitByRisk(items []item.Item) (safe []item.Item, review []item.Item) {
	for _, it := range items {
		if it.Risk == item.RiskSafe {
			safe = append(safe, it)
		} else {
			review = append(review, it)
		}
	}
	return safe, review
}

func dedupe(items []item.Item) []item.Item {
	seen := make(map[string]bool, len(items))
	out := make([]item.Item, 0, len(items))
	for _, it := range items {
		if it.Path == "" {
			out = append(out, it)
			continue
		}
		if seen[it.Path] {
			continue
		}
		seen[it.Path] = true
		out = append(out, it)
	}
	return out
}

// filterLightCaches keeps only RiskSafe path-based package/tool caches,
// deferring Docker prune and heavy Xcode build trees to Standard.
func filterLightCaches(items []item.Item) []item.Item {
	out := make([]item.Item, 0, len(items))
	for _, it := range items {
		if it.Risk != item.RiskSafe || it.Path == "" {
			continue
		}
		if it.Tool == "xcode" || it.Tool == "docker" {
			continue
		}
		out = append(out, it)
	}
	return out
}

type LevelTotals struct {
	Light    int64
	Standard int64
	Deep     int64
}

func ComputeTotals(inv Inventory) LevelTotals {
	return LevelTotals{
		Light:    item.TotalBytes(PlanFor(LevelLight, inv)),
		Standard: item.TotalBytes(PlanFor(LevelStandard, inv)),
		Deep:     item.TotalBytes(PlanFor(LevelDeep, inv)),
	}
}

// LevelDescKey returns the OS-appropriate i18n description key for a preset level
// so Windows and Linux users see native platform terminology instead of macOS-only terms.
func LevelDescKey(l Level) string {
	base := "wizard.level." + l.String() + ".desc"
	switch runtime.GOOS {
	case "windows":
		return base + ".windows"
	case "linux":
		return base + ".linux"
	default:
		return base
	}
}

func DetectDevPresence() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	for _, m := range devPresenceMarkers(home) {
		if _, err := os.Stat(m); err == nil {
			return true
		}
	}
	return false
}
