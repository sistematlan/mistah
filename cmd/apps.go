package cmd

import (
	"fmt"

	"github.com/sistematlan/mistah/internal/apps"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/spf13/cobra"
)

var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "Lista apps con fecha de último uso y tamaño",
	RunE: func(cmd *cobra.Command, args []string) error {
		list, err := apps.List()
		if err != nil {
			return err
		}

		if JSONMode() {
			type jsonApp struct {
				Name         string `json:"name"`
				Path         string `json:"path"`
				Bytes        int64  `json:"bytes"`
				SizeHuman    string `json:"size_human"`
				DaysSinceUse int    `json:"days_since_use"`
				LastUsed     string `json:"last_used"`
			}
			outApps := make([]jsonApp, 0, len(list))
			for _, a := range list {
				outApps = append(outApps, jsonApp{
					Name:         a.Name,
					Path:         a.Path,
					Bytes:        a.Bytes,
					SizeHuman:    disk.FormatBytes(a.Bytes),
					DaysSinceUse: a.DaysSinceUse,
					LastUsed:     a.LastUsedLabel(),
				})
			}
			return writeJSON(cmd, map[string]any{
				"total_count": len(outApps),
				"apps":        outApps,
			})
		}

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "%-40s %-10s %s\n",
			i18n.T("apps.col.name"), i18n.T("apps.col.size"), i18n.T("apps.col.last-used"))
		fmt.Fprintf(out, "%-40s %-10s %s\n", "---", "------", "----------")
		for _, a := range list {
			fmt.Fprintf(out, "%-40s %-10s %s\n", truncate(a.Name, 40), disk.FormatBytes(a.Bytes), a.LastUsedLabel())
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(appsCmd)
}
