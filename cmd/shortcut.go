package cmd

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/shortcut"
	"github.com/spf13/cobra"
)

var (
	shortcutRemove  bool
	shortcutDesktop bool
)

func shortcutPlatformHintKey() string {
	switch runtime.GOOS {
	case "windows":
		return "shortcut.hint.windows"
	case "linux":
		return "shortcut.hint.linux"
	default:
		return "shortcut.hint.darwin"
	}
}

var shortcutCmd = &cobra.Command{
	Use:   "shortcut",
	Short: "Instala o elimina el ícono de acceso directo de Mistah en tu sistema",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if shortcutRemove {
			removed, err := shortcut.Remove()
			if err != nil {
				if errors.Is(err, shortcut.ErrNotFound) {
					if JSONMode() {
						return writeJSON(cmd, map[string]any{
							"removed": false,
							"reason":  "not_found",
						})
					}
					fmt.Fprintln(out, i18n.T("shortcut.not-found"))
					return nil
				}
				if JSONMode() {
					return writeJSON(cmd, map[string]any{
						"removed": false,
						"error":   err.Error(),
					})
				}
				return fmt.Errorf("%s", i18n.T("shortcut.err", err))
			}

			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"removed": true,
					"paths":   removed,
				})
			}
			fmt.Fprintln(out, i18n.T("shortcut.removed", strings.Join(removed, ", ")))
			return nil
		}

		res, err := shortcut.Install(shortcut.Options{
			Desktop: shortcutDesktop,
			Version: buildInfo.version,
		})
		if err != nil {
			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"installed": false,
					"error":     err.Error(),
				})
			}
			return fmt.Errorf("%s", i18n.T("shortcut.err", err))
		}

		if JSONMode() {
			return writeJSON(cmd, map[string]any{
				"installed":     true,
				"path":          res.Path,
				"desktop_path":  res.DesktopPath,
				"target_binary": res.TargetBin,
			})
		}

		fmt.Fprintln(out, i18n.T("shortcut.installed", res.Path))
		if res.DesktopPath != "" {
			fmt.Fprintln(out, i18n.T("shortcut.desktop-added", res.DesktopPath))
		}
		fmt.Fprintln(out, i18n.T(shortcutPlatformHintKey()))
		return nil
	},
}

func init() {
	shortcutCmd.Flags().BoolVar(&shortcutRemove, "remove", false,
		"Elimina el ícono de Mistah instalado previamente")
	shortcutCmd.Flags().BoolVar(&shortcutDesktop, "desktop", false,
		"Agrega también un acceso directo en el Escritorio")
	rootCmd.AddCommand(shortcutCmd)
}
