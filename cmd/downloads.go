package cmd

import (
	"fmt"
	"sort"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/downloads"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/spf13/cobra"
)

var downloadsCmd = &cobra.Command{
	Use:   "downloads",
	Short: "Analiza ~/Downloads y detecta archivos candidatos a borrar",
	RunE: func(cmd *cobra.Command, args []string) error {
		details, err := downloads.Scan()
		if err != nil {
			return err
		}
		simple := SimpleMode()
		grandTotal := sumBytes(details)

		if JSONMode() {
			type jsonDownload struct {
				Subcategory downloads.Subcategory `json:"subcategory"`
				AgeDays     int                   `json:"age_days"`
				Item        jsonItem              `json:"item"`
			}
			outList := make([]jsonDownload, 0, len(details))
			for _, d := range details {
				ji := toJSONItems([]item.Item{d.Item}, simple)[0]
				outList = append(outList, jsonDownload{
					Subcategory: d.Sub,
					AgeDays:     d.AgeDays,
					Item:        ji,
				})
			}
			return writeJSON(cmd, map[string]any{
				"total_bytes": grandTotal,
				"total_human": disk.FormatBytes(grandTotal),
				"items":       outList,
			})
		}

		out := cmd.OutOrStdout()
		if len(details) == 0 {
			fmt.Fprintln(out, i18n.T("ui.nothing"))
			return nil
		}

		groups := groupBySubcategory(details)
		order := []downloads.Subcategory{
			downloads.SubProjectFolder,
			downloads.SubInstaller,
			downloads.SubArchiveExtracted,
			downloads.SubDBDump,
			downloads.SubOldVideo,
			downloads.SubOldArchive,
			downloads.SubLargeOther,
		}

		for _, sub := range order {
			items := groups[sub]
			if len(items) == 0 {
				continue
			}
			sort.Slice(items, func(i, j int) bool { return items[i].Item.Bytes > items[j].Item.Bytes })

			total := sumBytes(items)
			subLabel := i18n.T("downloads.sub." + string(sub))
			fmt.Fprintf(out, "\n[%s] %d · %s\n", subLabel, len(items), disk.FormatBytes(total))
			fmt.Fprintf(out, "%-50s %-10s %-8s %s\n",
				cap1(i18n.T("ui.file")), cap1(i18n.T("ui.size")),
				cap1(i18n.T("ui.age")), cap1(i18n.T("ui.note")))
			fmt.Fprintf(out, "%-50s %-10s %-8s %s\n", "----", "----", "----", "----")
			for _, d := range items {
				fmt.Fprintf(out, "%-50s %-10s %-8s %s\n",
					truncate(d.Item.Name, 50),
					disk.FormatBytes(d.Item.Bytes),
					ageLabel(d.AgeDays),
					d.Item.HumanDetail(simple))
			}
		}

		fmt.Fprintf(out, "\n%s: %s\n", i18n.T("ui.total"), disk.FormatBytes(grandTotal))
		return nil
	},
}

func groupBySubcategory(details []downloads.Detail) map[downloads.Subcategory][]downloads.Detail {
	m := map[downloads.Subcategory][]downloads.Detail{}
	for _, d := range details {
		m[d.Sub] = append(m[d.Sub], d)
	}
	return m
}

func sumBytes(details []downloads.Detail) int64 {
	var total int64
	for _, d := range details {
		total += d.Item.Bytes
	}
	return total
}

func ageLabel(days int) string {
	switch {
	case days < 0:
		return "—"
	case days == 0:
		return i18n.T("ui.today")
	case days < 60:
		return fmt.Sprintf("%dd", days)
	case days < 730:
		return fmt.Sprintf("%dm", days/30)
	default:
		return fmt.Sprintf("%dy", days/365)
	}
}

func init() {
	rootCmd.AddCommand(downloadsCmd)
}
