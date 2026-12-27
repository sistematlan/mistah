//go:build !darwin

package apps

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/item"
)

func findAssociatedPlatform(a App) AssociatedData {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || a.Name == "" {
		return AssociatedData{}
	}

	slug := strings.ToLower(strings.ReplaceAll(a.Name, " ", "-"))
	type probe struct {
		label string
		path  string
		risk  item.Risk
	}
	var probes []probe

	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			probes = append(probes,
				probe{a.Name + " (Local Cache)", filepath.Join(local, a.Name, "Cache"), item.RiskSafe},
				probe{a.Name + " (Local Data)", filepath.Join(local, a.Name), item.RiskAskBefore},
			)
		}
		if roaming := os.Getenv("APPDATA"); roaming != "" {
			probes = append(probes,
				probe{a.Name + " (Roaming Data)", filepath.Join(roaming, a.Name), item.RiskAskBefore},
			)
		}
	} else {
		probes = append(probes,
			probe{a.Name + " (~/.cache)", filepath.Join(home, ".cache", slug), item.RiskSafe},
			probe{a.Name + " (~/.config)", filepath.Join(home, ".config", slug), item.RiskAskBefore},
			probe{a.Name + " (~/.local/share)", filepath.Join(home, ".local", "share", slug), item.RiskAskBefore},
		)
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
	return AssociatedData{Items: items}
}
