package cmd

import (
	"fmt"
	"sort"

	"github.com/sistematlan/mistah/internal/apps"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/inventory"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Escaneo completo: disco, apps y todo lo recuperable por categoría",
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := disk.Usage("/")
		if err != nil {
			return err
		}

		appList, err := apps.List()
		if err != nil {
			return err
		}
		unused := 0
		for _, a := range appList {
			if a.DaysSinceUse < 0 || a.DaysSinceUse > 90 {
				unused++
			}
		}

		inv, err := inventory.Scan()
		if err != nil {
			return err
		}

		simple := SimpleMode()
		if JSONMode() {
			return writeJSON(cmd, map[string]any{
				"disk": map[string]any{
					"total_bytes": info.Total,
					"used_bytes":  info.Used,
					"free_bytes":  info.Free,
					"used_pct":    info.UsedPct,
					"total_human": info.TotalStr,
					"used_human":  info.UsedStr,
					"free_human":  info.FreeStr,
				},
				"apps": map[string]int{
					"installed":      len(appList),
					"unused_90_days": unused,
				},
				"recoverable_bytes": inv.TotalBytes(),
				"recoverable_human": disk.FormatBytes(inv.TotalBytes()),
				"categories": map[string]any{
					"system":       toJSONItems(inv.System, simple),
					"device":       toJSONItems(inv.Device, simple),
					"caches":       toJSONItems(inv.Caches, simple),
					"orphans":      toJSONItems(inv.Orphans, simple),
					"downloads":    toJSONItems(inv.Downloads, simple),
					"dev_advanced": toJSONItems(inv.DevAdvanced, simple),
				},
			})
		}

		catKey := func(area string) string {
			if simple {
				return i18n.T("category." + area + ".simple")
			}
			return i18n.T("category." + area + ".advanced")
		}

		out := cmd.OutOrStdout()
		fmt.Fprintln(out, "=== mistah scan ===")
		fmt.Fprintln(out)
		fmt.Fprintln(out, i18n.T("scan.disk.header"))
		fmt.Fprintln(out, i18n.T("scan.disk.line", info.TotalStr, info.UsedStr, info.FreeStr, info.UsedPct))
		fmt.Fprintln(out)
		fmt.Fprintln(out, i18n.T("scan.apps.line", len(appList), unused))
		fmt.Fprintln(out)

		groups := []struct {
			title string
			items []item.Item
		}{
			{catKey("system"), inv.System},
			{catKey("device"), inv.Device},
			{catKey("cache"), inv.Caches},
			{catKey("orphan"), inv.Orphans},
			{catKey("download"), inv.Downloads},
			{i18n.T("scan.group.dev-advanced"), inv.DevAdvanced},
		}

		for _, g := range groups {
			printGroup(cmd, g.title, g.items)
		}

		fmt.Fprintln(out, i18n.T("scan.total.line", disk.FormatBytes(inv.TotalBytes())))
		fmt.Fprintln(out, i18n.T("scan.hint.line"))
		return nil
	},
}

func printGroup(cmd *cobra.Command, title string, items []item.Item) {
	if len(items) == 0 {
		return
	}
	out := cmd.OutOrStdout()
	sort.Slice(items, func(i, j int) bool { return items[i].Bytes > items[j].Bytes })
	fmt.Fprintf(out, "%s: %s %s\n", title, disk.FormatBytes(item.TotalBytes(items)), i18n.T("ui.recoverable"))
	for _, it := range topN(items, 8) {
		fmt.Fprintf(out, "  %-34s %s\n", truncate(it.HumanName(), 34), disk.FormatBytes(it.Bytes))
	}
	if len(items) > 8 {
		fmt.Fprintf(out, "  ... +%d\n", len(items)-8)
	}
	fmt.Fprintln(out)
}

func topN(items []item.Item, n int) []item.Item {
	if len(items) <= n {
		return items
	}
	return items[:n]
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
