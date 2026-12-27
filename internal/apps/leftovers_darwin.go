//go:build darwin

package apps

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/sistematlan/mistah/internal/cleaner"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/item"
)

var bundleIDRe = regexp.MustCompile(`<key>\s*CFBundleIdentifier\s*</key>\s*<string>\s*([^<\s]+)\s*</string>`)

func resolveBundleID(appPath string) string {
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if data, err := os.ReadFile(plistPath); err == nil {
		if m := bundleIDRe.FindSubmatch(data); len(m) == 2 {
			return strings.TrimSpace(string(m[1]))
		}
	}
	if out, err := exec.Command("plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", plistPath).Output(); err == nil {
		id := strings.TrimSpace(string(out))
		if id != "" && !strings.Contains(id, " ") {
			return id
		}
	}
	return ""
}

func findAssociatedPlatform(a App) AssociatedData {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return AssociatedData{}
	}

	bundleID := resolveBundleID(a.Path)
	offLimits := cleaner.DefaultOffLimits(home)

	type probe struct {
		label string
		path  string
		risk  item.Risk
	}

	var probes []probe
	addProbe := func(label, rel string, risk item.Risk) {
		if rel == "" {
			return
		}
		p := filepath.Join(home, "Library", rel)
		for _, blocked := range offLimits {
			if p == blocked || strings.HasPrefix(p, blocked+string(os.PathSeparator)) {
				return
			}
		}
		probes = append(probes, probe{label: label, path: p, risk: risk})
	}

	if a.Name != "" {
		addProbe(a.Name+" (Caches)", filepath.Join("Caches", a.Name), item.RiskSafe)
		addProbe(a.Name+" (Logs)", filepath.Join("Logs", a.Name), item.RiskSafe)
		addProbe(a.Name+" (Application Support)", filepath.Join("Application Support", a.Name), item.RiskAskBefore)
	}
	if bundleID != "" {
		addProbe(a.Name+" ("+bundleID+" cache)", filepath.Join("Caches", bundleID), item.RiskSafe)
		addProbe(a.Name+" (Saved State)", filepath.Join("Saved Application State", bundleID+".savedState"), item.RiskSafe)
		addProbe(a.Name+" (Application Support)", filepath.Join("Application Support", bundleID), item.RiskAskBefore)
		addProbe(a.Name+" (Container)", filepath.Join("Containers", bundleID), item.RiskAskBefore)
		addProbe(a.Name+" (Preferences)", filepath.Join("Preferences", bundleID+".plist"), item.RiskAskBefore)
	}

	seen := map[string]bool{}
	var items []item.Item
	for _, pr := range probes {
		cleanP := filepath.Clean(pr.path)
		if seen[cleanP] {
			continue
		}
		fi, err := os.Lstat(cleanP)
		if err != nil {
			continue
		}
		seen[cleanP] = true

		var sz int64
		if fi.IsDir() {
			sz, _ = disk.DirSize(cleanP)
		} else {
			sz = fi.Size()
		}
		if sz <= 0 {
			continue
		}

		items = append(items, item.Item{
			Name:     pr.label,
			Tool:     "app-data",
			Path:     cleanP,
			Bytes:    sz,
			Category: item.CategorySystem,
			Risk:     pr.risk,
			Detail:   cleanP,
		})
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Bytes > items[j].Bytes })
	return AssociatedData{BundleID: bundleID, Items: items}
}
