package cmd

import (
	"fmt"
	"strings"

	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// prepareCLI inspects raw CLI arguments for `--lang <val>` or `--lang=<val>`
// BEFORE Cobra parses flags or renders `--help` (since `--help` short-circuits
// PersistentPreRunE), resolves the active language, and localizes every command,
// flag, and usage template heading.
func prepareCLI(args []string) {
	if raw, ok := extractLangArg(args); ok {
		flagLang = raw
	}
	applyLangFlag()
	localizeCLI(rootCmd)
}

func extractLangArg(args []string) (string, bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if a == "--lang" && i+1 < len(args) {
			return args[i+1], true
		}
		if strings.HasPrefix(a, "--lang=") {
			return strings.TrimPrefix(a, "--lang="), true
		}
	}
	return "", false
}

func localizeCLI(root *cobra.Command) {
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()

	root.Short = i18n.T("cli.root.short")
	root.Long = i18n.T("cli.root.long")

	versionCmd.Short = i18n.T("cli.version.short")
	scanCmd.Short = i18n.T("cli.scan.short")
	cachesCmd.Short = i18n.T("cli.caches.short")
	orphansCmd.Short = i18n.T("cli.orphans.short")
	downloadsCmd.Short = i18n.T("cli.downloads.short")
	projectsCmd.Short = i18n.T("cli.projects.short")
	appsCmd.Short = i18n.T("cli.apps.short")
	updateCmd.Short = i18n.T("cli.update.short")
	shortcutCmd.Short = i18n.T("cli.shortcut.short")
	cleanCmd.Short = i18n.T("cli.clean.short")
	cleanCmd.Long = i18n.T("cli.clean.long")
	cleanCmd.Example = i18n.T("cli.clean.examples")

	for _, sub := range root.Commands() {
		switch sub.Name() {
		case "help":
			sub.Short = i18n.T("cli.help.short")
			sub.Long = i18n.T("cli.help.short")
		case "completion":
			sub.Short = i18n.T("cli.completion.short")
		}
	}

	setFlagUsage(root.PersistentFlags(), "lang", "cli.flag.lang")
	setFlagUsage(root.PersistentFlags(), "advanced", "cli.flag.advanced")
	setFlagUsage(root.PersistentFlags(), "json", "cli.flag.json")
	setFlagUsage(root.PersistentFlags(), "classic", "cli.flag.classic")

	setFlagUsage(projectsCmd.Flags(), "path", "cli.flag.projects.path")

	setFlagUsage(updateCmd.Flags(), "check", "cli.flag.update.check")
	setFlagUsage(updateCmd.Flags(), "yes", "cli.flag.update.yes")

	setFlagUsage(shortcutCmd.Flags(), "remove", "cli.flag.shortcut.remove")
	setFlagUsage(shortcutCmd.Flags(), "desktop", "cli.flag.shortcut.desktop")

	setFlagUsage(cleanCmd.Flags(), "dry-run", "cli.flag.clean.dry-run")
	setFlagUsage(cleanCmd.Flags(), "yes", "cli.flag.clean.yes")
	setFlagUsage(cleanCmd.Flags(), "include-system", "cli.flag.clean.system")
	setFlagUsage(cleanCmd.Flags(), "include-projects", "cli.flag.clean.projects")
	setFlagUsage(cleanCmd.Flags(), "include-device", "cli.flag.clean.device")
	setFlagUsage(cleanCmd.Flags(), "include-orphans", "cli.flag.clean.orphans")
	setFlagUsage(cleanCmd.Flags(), "include-downloads", "cli.flag.clean.downloads")
	setFlagUsage(cleanCmd.Flags(), "all", "cli.flag.clean.all")

	root.InitDefaultVersionFlag()
	if vf := root.Flags().Lookup("version"); vf != nil {
		vf.Usage = i18n.T("cli.flag.version")
	}

	localizeHelpFlags(root)
	root.SetUsageTemplate(buildUsageTemplate())
}

func localizeHelpFlags(c *cobra.Command) {
	c.InitDefaultHelpFlag()
	if hf := c.Flags().Lookup("help"); hf != nil {
		hf.Usage = i18n.T("cli.flag.help", c.Name())
	}
	for _, sub := range c.Commands() {
		localizeHelpFlags(sub)
	}
}

func setFlagUsage(fs *pflag.FlagSet, name, key string) {
	if f := fs.Lookup(name); f != nil {
		f.Usage = i18n.T(key)
	}
}

func buildUsageTemplate() string {
	cmdPlaceholder := i18n.T("cli.command-placeholder")
	moreInfo := i18n.T("cli.more-info", "{{.CommandPath}}")

	return fmt.Sprintf(`%s{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} %s{{end}}{{if gt (len .Aliases) 0}}

%s
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

%s
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

%s{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

%s{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

%s
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

%s
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

%s{{end}}
`,
		i18n.T("cli.usage"),
		cmdPlaceholder,
		i18n.T("cli.aliases"),
		i18n.T("cli.examples"),
		i18n.T("cli.commands"),
		i18n.T("cli.additional-commands"),
		i18n.T("cli.flags"),
		i18n.T("cli.global-flags"),
		moreInfo,
	)
}
