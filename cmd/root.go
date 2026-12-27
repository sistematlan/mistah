package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/tui"
	"github.com/sistematlan/mistah/internal/wizard"
	"github.com/spf13/cobra"
)

// Global flags shared by every command.
var (
	flagLang     string
	flagAdvanced bool
	flagJSON     bool
	flagClassic  bool
)

var buildInfo struct {
	version, commit, date string
}

type jsonItem struct {
	Name        string        `json:"name"`
	Tool        string        `json:"tool,omitempty"`
	Path        string        `json:"path,omitempty"`
	Bytes       int64         `json:"bytes"`
	SizeHuman   string        `json:"size_human"`
	Category    item.Category `json:"category"`
	Risk        item.Risk     `json:"risk"`
	Description string        `json:"description,omitempty"`
}

func toJSONItems(items []item.Item, simple bool) []jsonItem {
	out := make([]jsonItem, 0, len(items))
	for _, it := range items {
		out = append(out, jsonItem{
			Name:        it.HumanName(),
			Tool:        it.Tool,
			Path:        it.Path,
			Bytes:       it.Bytes,
			SizeHuman:   disk.FormatBytes(it.Bytes),
			Category:    it.Category,
			Risk:        it.Risk,
			Description: it.HumanDetail(simple),
		})
	}
	return out
}

func writeJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func JSONMode() bool { return flagJSON }

var rootCmd = &cobra.Command{
	Use:   "mistah",
	Short: "Limpia tu equipo al estilo open-source",
	Long:  "mistah — analiza disco, apps, cachés y proyectos. Libera espacio con confirmación explícita y cero telemetría.",
	Version: "",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		applyLangFlag()
		localizeCLI(cmd.Root())
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagJSON {
			return scanCmd.RunE(cmd, args)
		}
		if !flagClassic && tui.IsInteractiveTTY(os.Stdin, os.Stdout) {
			return tui.Run(buildInfo.version)
		}
		return wizard.Run(os.Stdin, cmd.OutOrStdout())
	},
	SilenceUsage: true,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Muestra la versión, commit y fecha de compilación",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagJSON {
			return writeJSON(cmd, map[string]string{
				"version": buildInfo.version,
				"commit":  buildInfo.commit,
				"date":    buildInfo.date,
			})
		}
		fmt.Fprintf(cmd.OutOrStdout(), "mistah %s (commit %s, %s)\n",
			buildInfo.version, buildInfo.commit, buildInfo.date)
		return nil
	},
}

func applyLangFlag() {
	switch flagLang {
	case "":
	case "es":
		i18n.Set(i18n.LangES)
	case "en":
		i18n.Set(i18n.LangEN)
	default:
		if l, ok := i18n.ParseLocale(flagLang); ok {
			i18n.Set(l)
		} else {
			_ = os.Setenv("LANG", flagLang)
			i18n.Set("")
		}
	}
}

func SimpleMode() bool { return !flagAdvanced }

func Execute() {
	prepareCLI(os.Args[1:])
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func SetBuildInfo(version, commit, date string) {
	buildInfo.version = version
	buildInfo.commit = commit
	buildInfo.date = date
	rootCmd.Version = fmt.Sprintf("%s (commit %s, %s)", version, commit, date)
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagLang, "lang", "",
		"Idioma / Language (es | en). Autodetects from $LANG by default.")
	rootCmd.PersistentFlags().BoolVar(&flagAdvanced, "advanced", false,
		"Muestra detalles técnicos y rutas completas (developer mode).")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false,
		"Emite salida estructurada en JSON (scripting / CI).")
	rootCmd.PersistentFlags().BoolVar(&flagClassic, "classic", false,
		"Usa el asistente clásico en texto plano en lugar de pantalla completa.")
	// Allow Windows users to double-click mistah.exe directly in Explorer to open the full-screen TUI.
	cobra.MousetrapHelpText = ""
	rootCmd.AddCommand(versionCmd)
}
