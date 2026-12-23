package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sistematlan/mistah/internal/i18n"
)

func runHelpWithArgs(t *testing.T, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	flagLang = ""
	i18n.Set("")

	// Reset Cobra help flags between invocations so Execute doesn't carry sticky --help=true.
	clearCobraHelpFlags()

	prepareCLI(args)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs(args)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute(%v) error: %v", args, err)
	}
	return buf.String()
}

func clearCobraHelpFlags() {
	if f := rootCmd.Flags().Lookup("help"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	for _, sub := range rootCmd.Commands() {
		if f := sub.Flags().Lookup("help"); f != nil {
			_ = f.Value.Set("false")
			f.Changed = false
		}
	}
}

func TestCLIHelp_EnglishHasZeroSpanishLeakage(t *testing.T) {
	clearCobraHelpFlags()
	defer clearCobraHelpFlags()

	out := runHelpWithArgs(t, "--lang", "en", "--help")

	mustContain := []string{
		"Usage:",
		"Available Commands:",
		"Flags:",
		"mistah — scan disk, apps, developer caches, and projects.",
		"Interactive cleanup with item-by-item confirmation",
		"help for mistah",
	}
	for _, want := range mustContain {
		if !strings.Contains(out, want) {
			t.Errorf("English --help missing %q.\nGot:\n%s", want, out)
		}
	}

	mustNotContain := []string{
		"Limpia tu equipo",
		"Escaneo completo",
		"Limpieza interactiva",
		"Muestra la versión",
		"Comandos disponibles:",
		"Opciones:",
	}
	for _, forbidden := range mustNotContain {
		if strings.Contains(out, forbidden) {
			t.Errorf("English --help leaked Spanish string %q.\nGot:\n%s", forbidden, out)
		}
	}
}

func TestCLIHelp_SpanishHasZeroEnglishLeakage(t *testing.T) {
	clearCobraHelpFlags()
	defer clearCobraHelpFlags()

	out := runHelpWithArgs(t, "--lang=es", "--help")

	mustContain := []string{
		"Uso:",
		"Comandos disponibles:",
		"Opciones:",
		"mistah — analiza disco, apps, cachés de desarrollo y proyectos.",
		"Limpieza interactiva con confirmación ítem por ítem",
		"ayuda para mistah",
	}
	for _, want := range mustContain {
		if !strings.Contains(out, want) {
			t.Errorf("Spanish --help missing %q.\nGot:\n%s", want, out)
		}
	}

	mustNotContain := []string{
		"Usage:",
		"Available Commands:",
		"Flags:",
		"help for mistah",
		"Help about any command",
	}
	for _, forbidden := range mustNotContain {
		if strings.Contains(out, forbidden) {
			t.Errorf("Spanish --help leaked English string %q.\nGot:\n%s", forbidden, out)
		}
	}
}

func TestCLICleanHelp_BilingualFlagsAndExamples(t *testing.T) {
	clearCobraHelpFlags()
	defer clearCobraHelpFlags()

	enOut := runHelpWithArgs(t, "clean", "--lang", "en", "--help")
	if !strings.Contains(enOut, "Examples:") || !strings.Contains(enOut, "Global Flags:") || !strings.Contains(enOut, "Preview what would be removed") {
		t.Errorf("English `clean --help` missing expected localized content:\n%s", enOut)
	}
	if strings.Contains(enOut, "Reporta sin borrar") || strings.Contains(enOut, "Incluye todas las categorías") {
		t.Errorf("English `clean --help` leaked Spanish flag descriptions:\n%s", enOut)
	}

	clearCobraHelpFlags()
	esOut := runHelpWithArgs(t, "clean", "--lang", "es", "--help")
	if !strings.Contains(esOut, "Ejemplos:") || !strings.Contains(esOut, "Opciones globales:") || !strings.Contains(esOut, "Previsualiza qué se borraría") {
		t.Errorf("Spanish `clean --help` missing expected localized content:\n%s", esOut)
	}
	if strings.Contains(esOut, "Global Flags:") || strings.Contains(esOut, "Examples:") {
		t.Errorf("Spanish `clean --help` leaked English headings:\n%s", esOut)
	}
}
