package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sistematlan/mistah/internal/apps"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/inventory"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/shortcut"
	"github.com/sistematlan/mistah/internal/updater"
)

func TestBroomAnim_MultiCycleHalfBlockRendering(t *testing.T) {
	var anim BroomAnim
	scr := NewScreen(44, 16)

	for i := 0; i < 140; i++ {
		anim.Step(i%3 == 0)
		pc := anim.Render(36, 22, ThemeTropical)
		if pc.W != 36 || pc.H != 22 {
			t.Fatalf("unexpected pixel canvas dimensions: %dx%d", pc.W, pc.H)
		}
		scr.BlitPixels(2, 2, pc)
	}

	out := scr.RenderANSI()
	if !strings.ContainsRune(out, '▀') {
		t.Errorf("expected half-block pixel art rune '▀' in rendered ANSI frame")
	}
}

func TestModel_ThemeToggleLangToggleAndViews(t *testing.T) {
	i18n.Set(i18n.LangES)
	defer i18n.Set("")

	m := NewModel()
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	m.Update(scanDoneMsg{
		diskInfo: disk.Info{Total: 256 << 30, Used: 200 << 30, Free: 56 << 30, UsedStr: "200 GB", FreeStr: "56 GB"},
		inv: inventory.Inventory{
			System: []item.Item{
				{Name: "Spotify", Path: "/tmp/spotify", Bytes: 2 << 30, Risk: item.RiskSafe, Category: item.CategorySystem},
			},
			Downloads: []item.Item{
				{Name: "old.zip", Path: "/tmp/old.zip", Bytes: 1 << 30, Risk: item.RiskAskBefore, Category: item.CategoryDownload},
			},
		},
		apps: []apps.App{
			{Name: "Spotify", Path: "/Applications/Spotify.app", Bytes: 400 << 20},
		},
	})

	// Default theme must be mistah's Tropical identity
	if m.Theme().ID != "tropical" {
		t.Fatalf("expected default theme 'tropical', got %q", m.Theme().ID)
	}
	v1 := m.View()
	if !strings.Contains(v1, "Tropical") || !strings.Contains(v1, "╔") {
		t.Errorf("expected Turbo Vision double border and Tropical theme indicator in Quick view")
	}

	// Press 't' -> toggles to Borland Turbo Pascal theme
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	if m.Theme().ID != "borland" {
		t.Fatalf("expected theme 'borland' after pressing T, got %q", m.Theme().ID)
	}
	v2 := m.View()
	if !strings.Contains(v2, "Turbo Pascal") {
		t.Errorf("expected 'Turbo Pascal' indicator after theme toggle")
	}

	// Switch to Tab 2 (Explorer) and open confirmation modal
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	vExplorer := m.View()
	if !strings.Contains(vExplorer, "[✓]") {
		t.Errorf("expected pre-selected [✓] safe item in Explorer view")
	}

	// Switch to Tab 3 (Apps)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	vApps := m.View()
	if !strings.Contains(vApps, "Spotify") {
		t.Errorf("expected Spotify in Apps view")
	}

	// Toggle language ES -> EN via 'l'
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if i18n.Current() != i18n.LangEN {
		t.Errorf("expected LangEN after pressing L, got %q", i18n.Current())
	}

	// Press 'i' -> opens shortcut busy modal, then completes cleanly on shortcutInstallDoneMsg
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if m.modal != modalUpdateBusy {
		t.Fatalf("expected modalUpdateBusy after pressing I, got %v", m.modal)
	}
	m.Update(shortcutInstallDoneMsg{res: shortcut.Result{Path: "/Users/test/Applications/Mistah.app"}})
	if m.modal != modalDone || !strings.Contains(m.View(), "Mistah.app") {
		t.Errorf("expected shortcut completion modal mentioning Mistah.app")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // close modal

	// Press 'u' -> opens update busy modal, then shows up-to-date modal
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if m.modal != modalUpdateBusy {
		t.Fatalf("expected modalUpdateBusy after pressing U, got %v", m.modal)
	}
	m.Update(updateCheckDoneMsg{res: updater.CheckResult{CurrentVersion: "v0.8.0", LatestVersion: "v0.8.0", UpdateAvailable: false}})
	if m.modal != modalDone || !strings.Contains(m.View(), "v0.8.0") {
		t.Errorf("expected update up-to-date modal mentioning v0.8.0")
	}
}
