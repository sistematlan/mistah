package cmd

import (
	"fmt"
	"io"
	"sort"

	"github.com/sistematlan/mistah/internal/cleaner"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/inventory"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/wizard"
	"github.com/spf13/cobra"
)

var (
	cleanDryRun           bool
	cleanYes              bool
	cleanIncludeOrphans   bool
	cleanIncludeDownloads bool
	cleanIncludeSystem    bool
	cleanIncludeDevice    bool
	cleanIncludeProjects  bool
	cleanAll              bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Limpieza interactiva con confirmación por ítem",
	Long: `Recorre los caches detectados y, opcionalmente, otros tipos de datos
recuperables. Por cada ítem pregunta s/N/v(er)/q(uit). Use --dry-run para
previsualizar.

Ejemplos:
  mistah clean --dry-run                # ver qué se borraría (solo caches dev)
  mistah clean --dry-run --json         # reporte estructurado JSON sin borrar
  mistah clean                          # interactivo, solo caches dev
  mistah clean --include-projects       # también node_modules/artefactos de proyectos inactivos (>45d)
  mistah clean --include-system         # también papelera, cachés de apps, snapshots, logs
  mistah clean --all                    # todas las categorías (equivale al wizard Deep)
  mistah clean --yes                    # sin confirmaciones (CI)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := collectCleanCandidates()
		if err != nil {
			return err
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Bytes > items[j].Bytes })

		mode := cleaner.Interactive
		modeLabel := "interactive"
		switch {
		case cleanDryRun || (JSONMode() && !cleanYes):
			// In --json mode without --yes, safely default to dry-run so stdout remains pure JSON
			mode = cleaner.DryRun
			modeLabel = "dry-run"
		case cleanYes:
			mode = cleaner.Yes
			modeLabel = "yes"
		}

		out := cmd.OutOrStdout()
		simple := SimpleMode()

		if len(items) == 0 {
			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"mode":          modeLabel,
					"removed":       0,
					"skipped":       0,
					"failed":        0,
					"bytes_freed":   0,
					"bytes_planned": 0,
					"results":       []any{},
				})
			}
			fmt.Fprintln(out, i18n.T("ui.nothing"))
			return nil
		}

		planOut := out
		if JSONMode() {
			planOut = io.Discard
		} else {
			fmt.Fprintln(out, i18n.T("cleaner.plan", len(items), disk.FormatBytes(item.TotalBytes(items))))
			if mode == cleaner.DryRun {
				fmt.Fprintln(out, i18n.T("ui.dry-run-mode"))
			}
		}

		var prompter cleaner.Prompter
		if mode == cleaner.Interactive {
			prompter = cleaner.NewTerminalPrompter()
		}
		cleaner.SimpleMode = simple
		plan := cleaner.New(items, mode, prompter, planOut)
		results := plan.Run()
		s := cleaner.Summarize(results)

		if JSONMode() {
			type jsonResult struct {
				Item    jsonItem `json:"item"`
				Skipped bool     `json:"skipped"`
				Reason  string   `json:"reason,omitempty"`
				Error   string   `json:"error,omitempty"`
			}
			resOut := make([]jsonResult, 0, len(results))
			for _, r := range results {
				errStr := ""
				if r.Error != nil {
					errStr = r.Error.Error()
				}
				resOut = append(resOut, jsonResult{
					Item:    toJSONItems([]item.Item{r.Item}, simple)[0],
					Skipped: r.Skipped,
					Reason:  r.Reason,
					Error:   errStr,
				})
			}
			return writeJSON(cmd, map[string]any{
				"mode":                modeLabel,
				"removed":             s.Removed,
				"skipped":             s.Skipped,
				"failed":              s.Failed,
				"bytes_freed":         s.BytesFreed,
				"bytes_freed_human":   disk.FormatBytes(s.BytesFreed),
				"bytes_planned":       s.BytesPlanned,
				"bytes_planned_human": disk.FormatBytes(s.BytesPlanned),
				"results":             resOut,
			})
		}

		fmt.Fprintln(out)
		fmt.Fprintln(out, i18n.T("cleaner.summary", s.Removed, s.Skipped, s.Failed))
		fmt.Fprintln(out, i18n.T("cleaner.freed",
			disk.FormatBytes(s.BytesFreed), disk.FormatBytes(s.BytesPlanned)))
		if mode != cleaner.DryRun {
			wizard.WriteCoffeeHintIfEarned(out, s.BytesFreed)
		}
		return nil
	},
}

func collectCleanCandidates() ([]item.Item, error) {
	inv, err := inventory.Scan()
	if err != nil {
		return nil, err
	}

	all := append([]item.Item{}, inv.Caches...)

	if cleanAll || cleanIncludeSystem || cleanIncludeProjects {
		if cleanAll || cleanIncludeSystem {
			all = append(all, inv.System...)
		}
		for _, it := range inv.DevAdvanced {
			if cleanAll || (cleanIncludeProjects && it.Tool == "project-artifacts") || (cleanIncludeSystem && it.Tool != "project-artifacts") {
				all = append(all, it)
			}
		}
	}
	if cleanAll || cleanIncludeDevice {
		all = append(all, inv.Device...)
	}
	if cleanAll || cleanIncludeOrphans {
		all = append(all, inv.Orphans...)
	}
	if cleanAll || cleanIncludeDownloads {
		all = append(all, inv.Downloads...)
	}

	return all, nil
}

func init() {
	cleanCmd.Flags().BoolVar(&cleanDryRun, "dry-run", false, "Reporta sin borrar")
	cleanCmd.Flags().BoolVar(&cleanYes, "yes", false, "Confirmar todo automáticamente")
	cleanCmd.Flags().BoolVar(&cleanIncludeSystem, "include-system", false,
		"Incluye datos de sistema (papelera, cachés de apps, snapshots de Time Machine, logs)")
	cleanCmd.Flags().BoolVar(&cleanIncludeProjects, "include-projects", false,
		"Incluye node_modules y artefactos regenerables de proyectos inactivos (>45 días)")
	cleanCmd.Flags().BoolVar(&cleanIncludeDevice, "include-device", false,
		"Incluye datos de dispositivos (backups de iPhone/iPad, firmware iOS)")
	cleanCmd.Flags().BoolVar(&cleanIncludeOrphans, "include-orphans", false,
		"Incluye datos huérfanos (Docker leftover, WhatsApp media, etc.)")
	cleanCmd.Flags().BoolVar(&cleanIncludeDownloads, "include-downloads", false,
		"Incluye candidatos de ~/Downloads (instaladores ya usados, ZIPs extraídos, dumps viejos)")
	cleanCmd.Flags().BoolVar(&cleanAll, "all", false,
		"Incluye todas las categorías (equivale al nivel Profundo del wizard)")
	rootCmd.AddCommand(cleanCmd)
}
