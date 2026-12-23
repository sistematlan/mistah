package cmd

import (
	"fmt"
	"sort"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/orphans"
	"github.com/spf13/cobra"
)

var orphansCmd = &cobra.Command{
	Use:   "orphans",
	Short: "Datos huérfanos: apps desinstaladas, media inflada",
	RunE: func(cmd *cobra.Command, args []string) error {
		list, err := orphans.Scan()
		if err != nil {
			return err
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Bytes > list[j].Bytes })
		simple := SimpleMode()
		total := item.TotalBytes(list)

		if JSONMode() {
			return writeJSON(cmd, map[string]any{
				"total_bytes": total,
				"total_human": disk.FormatBytes(total),
				"items":       toJSONItems(list, simple),
			})
		}

		out := cmd.OutOrStdout()
		if len(list) == 0 {
			fmt.Fprintln(out, i18n.T("ui.nothing"))
			return nil
		}

		fmt.Fprintf(out, "%-32s %-12s %-10s %s\n",
			cap1(i18n.T("ui.file")), cap1(i18n.T("ui.tool")),
			cap1(i18n.T("ui.size")), cap1(i18n.T("ui.detail")))
		fmt.Fprintf(out, "%-32s %-12s %-10s %s\n", "----", "----", "----", "----")
		for _, o := range list {
			fmt.Fprintf(out, "%-32s %-12s %-10s %s\n",
				truncate(o.HumanName(), 32), o.Tool,
				disk.FormatBytes(o.Bytes), o.HumanDetail(simple))
		}
		fmt.Fprintf(out, "\n%s: %s — %s\n",
			i18n.T("ui.total"), disk.FormatBytes(total),
			i18n.T("ui.requires-confirmation"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(orphansCmd)
}
