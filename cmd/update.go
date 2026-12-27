package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/updater"
	"github.com/spf13/cobra"
)

var (
	updateCheckOnly bool
	updateYes       bool
)

func methodLabel(m updater.Method) string {
	switch m {
	case updater.MethodHomebrew:
		return i18n.T("update.method.homebrew")
	case updater.MethodScoop:
		return i18n.T("update.method.scoop")
	default:
		return i18n.T("update.method.standalone")
	}
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Busca actualizaciones y actualiza mistah vía Homebrew, Scoop o binario verificado",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		if !JSONMode() {
			fmt.Fprintln(out, i18n.T("update.checking"))
		}

		res, err := updater.CheckLatest(ctx, buildInfo.version)
		if err != nil {
			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"error": err.Error(),
				})
			}
			return fmt.Errorf("%s", i18n.T("update.err.check", err))
		}

		if updateCheckOnly {
			if JSONMode() {
				return writeJSON(cmd, res)
			}
			if !res.UpdateAvailable {
				fmt.Fprintln(out, i18n.T("update.up-to-date", res.CurrentVersion))
			} else {
				fmt.Fprintln(out, i18n.T("update.available", res.CurrentVersion, res.LatestVersion, methodLabel(res.Method)))
			}
			return nil
		}

		if !res.UpdateAvailable {
			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"updated":         false,
					"current_version": res.CurrentVersion,
					"latest_version":  res.LatestVersion,
					"method":          res.Method,
				})
			}
			fmt.Fprintln(out, i18n.T("update.up-to-date", res.CurrentVersion))
			return nil
		}

		if !JSONMode() {
			fmt.Fprintln(out, i18n.T("update.available", res.CurrentVersion, res.LatestVersion, methodLabel(res.Method)))
		}

		if !updateYes && !JSONMode() {
			fmt.Fprint(out, i18n.T("update.confirm"))
			reader := bufio.NewScanner(os.Stdin)
			if !reader.Scan() {
				fmt.Fprintln(out, i18n.T("update.Cancelled"))
				return nil
			}
			ans := strings.ToLower(strings.TrimSpace(reader.Text()))
			if ans != "y" && ans != "yes" && ans != "s" && ans != "si" && ans != "sí" {
				fmt.Fprintln(out, i18n.T("update.Cancelled"))
				return nil
			}
		}

		var logOut = out
		var logBuf strings.Builder
		if JSONMode() {
			logOut = &logBuf
		} else {
			fmt.Fprintln(out, i18n.T("update.running", res.LatestVersion, methodLabel(res.Method)))
		}

		if err := updater.Upgrade(ctx, res, logOut); err != nil {
			if errors.Is(err, updater.ErrPermissionDenied) {
				msg := i18n.T("update.err.perm", res.ExecutablePath)
				if JSONMode() {
					return writeJSON(cmd, map[string]any{"updated": false, "error": msg})
				}
				return errors.New(msg)
			}
			if JSONMode() {
				return writeJSON(cmd, map[string]any{"updated": false, "error": err.Error()})
			}
			return fmt.Errorf("%s", i18n.T("update.err.apply", err))
		}

		if JSONMode() {
			return writeJSON(cmd, map[string]any{
				"updated":          true,
				"previous_version": res.CurrentVersion,
				"installed":        res.LatestVersion,
				"method":           res.Method,
			})
		}

		fmt.Fprintln(out, i18n.T("update.success", res.LatestVersion))
		return nil
	},
}

func init() {
	updateCmd.Flags().BoolVar(&updateCheckOnly, "check", false,
		"Solo verifica si existe una versión nueva sin instalarla")
	updateCmd.Flags().BoolVar(&updateYes, "yes", false,
		"Instala la actualización disponible sin pedir confirmación")
	rootCmd.AddCommand(updateCmd)
}
