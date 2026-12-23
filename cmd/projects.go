package cmd

import (
	"fmt"
	"os"

	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/projects"
	"github.com/spf13/cobra"
)

var projectsPath string

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "Analiza carpetas de código fuente y artefactos regenerables",
	RunE: func(cmd *cobra.Command, args []string) error {
		targetRoot := projectsPath
		if targetRoot == "" {
			home, _ := os.UserHomeDir()
			targetRoot = projects.ResolveDefaultRoot(home)
		}

		if info, err := os.Stat(targetRoot); err != nil || !info.IsDir() {
			if JSONMode() {
				return writeJSON(cmd, map[string]any{
					"root":           targetRoot,
					"exists":         false,
					"total_bytes":    0,
					"artifact_bytes": 0,
					"projects":       []projects.Project{},
				})
			}
			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("projects.not-found", targetRoot))
			return nil
		}

		list, err := projects.Scan(targetRoot)
		if err != nil {
			return err
		}

		var totalBytes, totalArtifacts int64
		for _, p := range list {
			totalBytes += p.Bytes
			totalArtifacts += p.ArtifactBytes
		}

		if JSONMode() {
			return writeJSON(cmd, map[string]any{
				"root":                targetRoot,
				"exists":              true,
				"total_bytes":         totalBytes,
				"total_human":         disk.FormatBytes(totalBytes),
				"artifact_bytes":      totalArtifacts,
				"artifact_size_human": disk.FormatBytes(totalArtifacts),
				"projects":            list,
			})
		}

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "%-32s %-5s %-13s %-28s %-10s %s\n",
			i18n.T("projects.col.name"),
			i18n.T("projects.col.git"),
			i18n.T("projects.col.last-commit"),
			i18n.T("projects.col.remote"),
			i18n.T("projects.col.size"),
			i18n.T("projects.col.artifacts"))
		fmt.Fprintf(out, "%-32s %-5s %-13s %-28s %-10s %s\n",
			"-------", "---", "-----------", "------", "-----", "---------")
		for _, p := range list {
			artStr := "—"
			if p.ArtifactBytes > 0 {
				artStr = disk.FormatBytes(p.ArtifactBytes)
			}
			fmt.Fprintf(out, "%-32s %-5s %-13s %-28s %-10s %s\n",
				truncate(p.Name, 32),
				p.HasGitStr(),
				p.LastCommitLabel(),
				p.ShortRemote(),
				disk.FormatBytes(p.Bytes),
				artStr)
		}
		fmt.Fprintln(out)
		fmt.Fprintln(out, i18n.T("projects.summary",
			len(list), disk.FormatBytes(totalBytes), disk.FormatBytes(totalArtifacts)))
		return nil
	},
}

func init() {
	home, _ := os.UserHomeDir()
	defaultDir := projects.ResolveDefaultRoot(home)
	projectsCmd.Flags().StringVar(&projectsPath, "path", defaultDir, "Directorio raíz de proyectos / Workspace root")
	rootCmd.AddCommand(projectsCmd)
}
