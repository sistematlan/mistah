package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"
	"github.com/sistematlan/mistah/internal/apps"
	"github.com/sistematlan/mistah/internal/cleaner"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/inventory"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/shortcut"
	"github.com/sistematlan/mistah/internal/updater"
	"github.com/sistematlan/mistah/internal/wizard"
)

type tabID int

const (
	tabQuick tabID = iota
	tabExplorer
	tabApps
)

type modalKind int

const (
	modalNone modalKind = iota
	modalConfirmSweep
	modalPreview
	modalAppClean
	modalUpdateBusy
	modalUpdateConfirm
	modalDone
)

type updateCheckDoneMsg struct {
	res updater.CheckResult
	err error
}

type updateApplyDoneMsg struct {
	version string
	err     error
}

type shortcutInstallDoneMsg struct {
	res shortcut.Result
	err error
}

type tickMsg time.Time

type scanDoneMsg struct {
	diskInfo disk.Info
	inv      inventory.Inventory
	apps     []apps.App
	err      error
}

type cleanDoneMsg struct {
	summary    cleaner.Summary
	nextReview []item.Item
}

// Model holds the complete full-screen Turbo Vision + Pixel-Art TUI state.
type Model struct {
	version       string
	width, height int
	themeIdx      int
	tab           tabID

	scanning bool
	sweeping bool
	scanErr  error

	diskInfo disk.Info
	inv      inventory.Inventory
	totals   wizard.LevelTotals

	// Tab 1: Quick levels (0=Light, 1=Standard, 2=Deep)
	levelCursor int

	// Tab 2: Detailed Explorer
	allItems       []item.Item
	selected       map[int]bool
	explorerCursor int
	explorerOffset int

	// Tab 3: Apps & Leftovers
	appList    []apps.App
	appCursor  int
	appOffset  int
	assocCache map[string]apps.AssociatedData

	// Modal state
	modal        modalKind
	modalTitle   string
	modalLines   []string
	pendingSweep  []item.Item
	pendingNext   []item.Item // review items queued for Explorer after Quick safe sweep
	pendingUpdate updater.CheckResult
	lastSummary   cleaner.Summary

	// Pixel-art broom animation state
	broom BroomAnim
}

// IsInteractiveTTY returns true when both stdin and stdout are attached to a real terminal.
func IsInteractiveTTY(in, out *os.File) bool {
	if in == nil || out == nil {
		return false
	}
	return isatty.IsTerminal(in.Fd()) && isatty.IsTerminal(out.Fd())
}

// NewModel constructs an initial TUI model ready for tea.NewProgram.
func NewModel() *Model {
	return &Model{
		version:    "dev",
		width:      100,
		height:     30,
		themeIdx:   0, // Tropical identity by default
		tab:        tabQuick,
		scanning:   true,
		selected:   make(map[int]bool),
		assocCache: make(map[string]apps.AssociatedData),
	}
}

// Run launches the full-screen alternate-buffer TUI.
func Run(currentVersion string) error {
	m := NewModel()
	m.version = currentVersion
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func tuiMethodLabel(m updater.Method) string {
	switch m {
	case updater.MethodHomebrew:
		return i18n.T("update.method.homebrew")
	case updater.MethodScoop:
		return i18n.T("update.method.scoop")
	default:
		return i18n.T("update.method.standalone")
	}
}

func checkUpdateCmd(curVer string) tea.Cmd {
	return func() tea.Msg {
		res, err := updater.CheckLatest(context.Background(), curVer)
		return updateCheckDoneMsg{res: res, err: err}
	}
}

func applyUpdateCmd(res updater.CheckResult) tea.Cmd {
	return func() tea.Msg {
		err := updater.Upgrade(context.Background(), res, io.Discard)
		return updateApplyDoneMsg{version: res.LatestVersion, err: err}
	}
}

func tuiShortcutHintKey() string {
	switch runtime.GOOS {
	case "windows":
		return "shortcut.hint.windows"
	case "linux":
		return "shortcut.hint.linux"
	default:
		return "shortcut.hint.darwin"
	}
}

func installShortcutCmd(ver string) tea.Cmd {
	return func() tea.Msg {
		res, err := shortcut.Install(shortcut.Options{Version: ver})
		return shortcutInstallDoneMsg{res: res, err: err}
	}
}

func (m *Model) Theme() Theme {
	return AllThemes[m.themeIdx%len(AllThemes)]
}

func tickCmd() tea.Cmd {
	return tea.Tick(75*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func scanAllCmd() tea.Cmd {
	return func() tea.Msg {
		dInfo, _ := disk.Usage("/")
		inv, err := inventory.Scan()
		appList, _ := apps.List()
		sort.Slice(appList, func(i, j int) bool { return appList[i].Bytes > appList[j].Bytes })
		return scanDoneMsg{
			diskInfo: dInfo,
			inv:      inv,
			apps:     appList,
			err:      err,
		}
	}
}

func runCleanCmd(targets []item.Item, nextReview []item.Item) tea.Cmd {
	return func() tea.Msg {
		cleaner.SimpleMode = true
		plan := cleaner.New(targets, cleaner.Yes, nil, io.Discard)
		results := plan.Run()
		return cleanDoneMsg{
			summary:    cleaner.Summarize(results),
			nextReview: nextReview,
		}
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), scanAllCmd())
}

func (m *Model) rebuildExplorerItems() {
	flat := wizard.PlanFor(wizard.LevelDeep, m.inv)
	sort.Slice(flat, func(i, j int) bool { return flat[i].Bytes > flat[j].Bytes })
	m.allItems = flat
	m.selected = make(map[int]bool, len(flat))
	for i, it := range flat {
		if it.Risk == item.RiskSafe {
			m.selected[i] = true
		}
	}
	if m.explorerCursor >= len(m.allItems) {
		m.explorerCursor = max(0, len(m.allItems)-1)
	}
}

func (m *Model) currentAppAssociated() apps.AssociatedData {
	if len(m.appList) == 0 || m.appCursor < 0 || m.appCursor >= len(m.appList) {
		return apps.AssociatedData{}
	}
	a := m.appList[m.appCursor]
	if cached, ok := m.assocCache[a.Path]; ok {
		return cached
	}
	ad := apps.FindAssociated(a)
	m.assocCache[a.Path] = ad
	return ad
}

func (m *Model) selectedItems() []item.Item {
	var out []item.Item
	for i, it := range m.allItems {
		if m.selected[i] {
			out = append(out, it)
		}
	}
	return out
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.broom.Step(m.scanning || m.sweeping)
		return m, tickCmd()

	case scanDoneMsg:
		m.scanning = false
		m.scanErr = msg.err
		m.diskInfo = msg.diskInfo
		m.inv = msg.inv
		m.totals = wizard.ComputeTotals(msg.inv)
		m.appList = msg.apps
		m.assocCache = make(map[string]apps.AssociatedData)
		m.rebuildExplorerItems()
		return m, nil

	case cleanDoneMsg:
		m.sweeping = false
		m.lastSummary = msg.summary
		m.modal = modalDone
		m.modalTitle = i18n.T("tui.modal.done.title")
		lines := []string{
			i18n.T("cleaner.summary", msg.summary.Removed, msg.summary.Skipped, msg.summary.Failed),
			i18n.T("cleaner.freed", disk.FormatBytes(msg.summary.BytesFreed), disk.FormatBytes(msg.summary.BytesPlanned)),
		}
		if msg.summary.BytesFreed >= wizard.CoffeeHintThresholdBytes {
			lines = append(lines, "", i18n.T("wizard.coffee"))
		}
		if len(msg.nextReview) > 0 {
			lines = append(lines, "", fmt.Sprintf("→ %d %s (Tab 2)", len(msg.nextReview), i18n.T("tui.badge.ask")))
			m.tab = tabExplorer
		}
		m.modalLines = lines
		m.scanning = true
		return m, scanAllCmd()

	case updateCheckDoneMsg:
		if msg.err != nil {
			m.modal = modalDone
			m.modalTitle = i18n.T("tui.modal.update.title")
			m.modalLines = []string{i18n.T("update.err.check", msg.err)}
			return m, nil
		}
		if !msg.res.UpdateAvailable {
			m.modal = modalDone
			m.modalTitle = i18n.T("tui.modal.update.title")
			m.modalLines = []string{i18n.T("update.up-to-date", msg.res.CurrentVersion)}
			return m, nil
		}
		m.pendingUpdate = msg.res
		m.modal = modalUpdateConfirm
		m.modalTitle = i18n.T("tui.modal.update.title")
		m.modalLines = []string{
			i18n.T("update.available", msg.res.CurrentVersion, msg.res.LatestVersion, tuiMethodLabel(msg.res.Method)),
		}
		return m, nil

	case updateApplyDoneMsg:
		m.modal = modalDone
		m.modalTitle = i18n.T("tui.modal.update.title")
		if msg.err != nil {
			if errors.Is(msg.err, updater.ErrPermissionDenied) {
				m.modalLines = []string{i18n.T("update.err.perm", m.pendingUpdate.ExecutablePath)}
			} else {
				m.modalLines = []string{i18n.T("update.err.apply", msg.err)}
			}
			return m, nil
		}
		m.version = msg.version
		m.modalLines = []string{i18n.T("update.success", msg.version)}
		return m, nil

	case shortcutInstallDoneMsg:
		m.modal = modalDone
		m.modalTitle = i18n.T("tui.modal.shortcut.title")
		if msg.err != nil {
			m.modalLines = []string{i18n.T("shortcut.err", msg.err)}
			return m, nil
		}
		m.modalLines = []string{
			i18n.T("shortcut.installed", msg.res.Path),
			"",
			i18n.T(tuiShortcutHintKey()),
		}
		return m, nil

	case tea.MouseMsg:
		if m.modal != modalNone {
			return m, nil
		}
		if msg.Button == tea.MouseButtonWheelUp {
			return m.handleKey(tea.KeyMsg{Type: tea.KeyUp})
		}
		if msg.Button == tea.MouseButtonWheelDown {
			return m.handleKey(tea.KeyMsg{Type: tea.KeyDown})
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if msg.Y == 0 {
				// Top menu bar click hotspots
				switch {
				case msg.X >= 14 && msg.X < 32:
					m.tab = tabQuick
				case msg.X >= 33 && msg.X < 49:
					m.tab = tabExplorer
				case msg.X >= 50 && msg.X < 70:
					m.tab = tabApps
				case msg.X >= m.width-26 && msg.X < m.width-11:
					m.themeIdx = (m.themeIdx + 1) % len(AllThemes)
				case msg.X >= m.width-10:
					m.toggleLang()
				}
				return m, nil
			}
			// Body click support for mouse-driven Windows/Mac users
			if !m.scanning && !m.sweeping {
				switch m.tab {
				case tabQuick:
					bodyH := max(22, m.height) - 4
					cardH := max(4, (bodyH-6)/3)
					if msg.Y >= 6 {
						idx := (msg.Y - 6) / cardH
						if idx >= 0 && idx <= 2 {
							if m.levelCursor == idx {
								return m.handleQuickKey("enter")
							}
							m.levelCursor = idx
						}
					}
				case tabExplorer:
					row := msg.Y - 3
					idx := m.explorerOffset + row
					if row >= 0 && idx >= 0 && idx < len(m.allItems) {
						m.explorerCursor = idx
						if msg.X <= 8 {
							m.selected[idx] = !m.selected[idx]
						}
					}
				case tabApps:
					row := msg.Y - 3
					idx := m.appOffset + row
					if row >= 0 && idx >= 0 && idx < len(m.appList) {
						if m.appCursor == idx {
							return m.handleAppsKey("enter")
						}
						m.appCursor = idx
					}
				}
			}
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) toggleLang() {
	if i18n.Current() == i18n.LangES {
		i18n.Set(i18n.LangEN)
	} else {
		i18n.Set(i18n.LangES)
	}
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := strings.ToLower(msg.String())

	if key == "ctrl+c" {
		return m, tea.Quit
	}

	// Active modal intercepts input
	if m.modal != modalNone {
		return m.handleModalKey(key)
	}

	// Global shortcuts
	switch key {
	case "q":
		return m, tea.Quit
	case "t":
		m.themeIdx = (m.themeIdx + 1) % len(AllThemes)
		return m, nil
	case "l":
		m.toggleLang()
		return m, nil
	case "u":
		m.modal = modalUpdateBusy
		m.modalTitle = i18n.T("tui.modal.update.title")
		m.modalLines = []string{i18n.T("tui.modal.update.checking")}
		return m, checkUpdateCmd(m.version)
	case "i":
		m.modal = modalUpdateBusy
		m.modalTitle = i18n.T("tui.modal.shortcut.title")
		m.modalLines = []string{i18n.T("tui.modal.shortcut.busy")}
		return m, installShortcutCmd(m.version)
	case "1":
		m.tab = tabQuick
		return m, nil
	case "2":
		m.tab = tabExplorer
		return m, nil
	case "3":
		m.tab = tabApps
		return m, nil
	case "tab":
		m.tab = (m.tab + 1) % 3
		return m, nil
	case "shift+tab":
		m.tab = (m.tab + 2) % 3
		return m, nil
	}

	if m.scanning || m.sweeping {
		return m, nil
	}

	switch m.tab {
	case tabQuick:
		return m.handleQuickKey(key)
	case tabExplorer:
		return m.handleExplorerKey(key)
	case tabApps:
		return m.handleAppsKey(key)
	}
	return m, nil
}

func (m *Model) handleModalKey(key string) (tea.Model, tea.Cmd) {
	switch m.modal {
	case modalPreview, modalDone:
		if key == "esc" || key == "enter" || key == " " || key == "q" || key == "v" {
			m.modal = modalNone
		}
		return m, nil

	case modalUpdateBusy:
		return m, nil

	case modalUpdateConfirm:
		switch key {
		case "enter", "y", "s":
			m.modal = modalUpdateBusy
			m.modalLines = []string{i18n.T("tui.modal.update.updating", tuiMethodLabel(m.pendingUpdate.Method))}
			return m, applyUpdateCmd(m.pendingUpdate)
		case "esc", "n", "q":
			m.modal = modalNone
		}
		return m, nil

	case modalConfirmSweep:
		switch key {
		case "enter", "y", "s":
			targets := m.pendingSweep
			nextRev := m.pendingNext
			m.pendingSweep = nil
			m.pendingNext = nil
			m.modal = modalNone
			if len(targets) == 0 {
				if len(nextRev) > 0 {
					m.tab = tabExplorer
				}
				return m, nil
			}
			m.sweeping = true
			return m, runCleanCmd(targets, nextRev)
		case "esc", "n", "q":
			m.pendingSweep = nil
			m.pendingNext = nil
			m.modal = modalNone
		}
		return m, nil

	case modalAppClean:
		ad := m.currentAppAssociated()
		switch key {
		case "c":
			safe := ad.SafeItems()
			m.modal = modalNone
			if len(safe) > 0 {
				m.sweeping = true
				return m, runCleanCmd(safe, nil)
			}
		case "a":
			m.modal = modalNone
			if len(ad.Items) > 0 {
				m.sweeping = true
				return m, runCleanCmd(ad.Items, nil)
			}
		case "esc", "n", "q", "enter":
			m.modal = modalNone
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) handleQuickKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.levelCursor > 0 {
			m.levelCursor--
		}
	case "down", "j":
		if m.levelCursor < 2 {
			m.levelCursor++
		}
	case "enter", " ":
		lvl := wizard.Level(m.levelCursor)
		safe, review := wizard.PlanForSplit(lvl, m.inv)
		if len(safe) == 0 && len(review) == 0 {
			return m, nil
		}
		if len(safe) == 0 && len(review) > 0 {
			// Only review items exist -> jump straight to Explorer for per-item choice
			m.tab = tabExplorer
			return m, nil
		}
		m.openConfirmModal(safe, review)
	}
	return m, nil
}

func (m *Model) handleExplorerKey(key string) (tea.Model, tea.Cmd) {
	n := len(m.allItems)
	if n == 0 {
		return m, nil
	}
	switch key {
	case "up", "k":
		if m.explorerCursor > 0 {
			m.explorerCursor--
		}
	case "down", "j":
		if m.explorerCursor < n-1 {
			m.explorerCursor++
		}
	case "pgup":
		m.explorerCursor = max(0, m.explorerCursor-10)
	case "pgdown":
		m.explorerCursor = min(n-1, m.explorerCursor+10)
	case " ":
		m.selected[m.explorerCursor] = !m.selected[m.explorerCursor]
	case "a":
		// Toggle all RiskSafe items
		allSafeSelected := true
		for i, it := range m.allItems {
			if it.Risk == item.RiskSafe && !m.selected[i] {
				allSafeSelected = false
				break
			}
		}
		for i, it := range m.allItems {
			if it.Risk == item.RiskSafe {
				m.selected[i] = !allSafeSelected
			}
		}
	case "v":
		it := m.allItems[m.explorerCursor]
		m.openPreviewModal(it)
	case "enter":
		chosen := m.selectedItems()
		if len(chosen) > 0 {
			m.openConfirmModal(chosen, nil)
		}
	}
	return m, nil
}

func (m *Model) handleAppsKey(key string) (tea.Model, tea.Cmd) {
	n := len(m.appList)
	if n == 0 {
		return m, nil
	}
	switch key {
	case "up", "k":
		if m.appCursor > 0 {
			m.appCursor--
		}
	case "down", "j":
		if m.appCursor < n-1 {
			m.appCursor++
		}
	case "pgup":
		m.appCursor = max(0, m.appCursor-10)
	case "pgdown":
		m.appCursor = min(n-1, m.appCursor+10)
	case "enter", " ":
		a := m.appList[m.appCursor]
		ad := m.currentAppAssociated()
		m.modal = modalAppClean
		m.modalTitle = i18n.T("tui.modal.apps.title")
		if len(ad.Items) == 0 {
			m.modalLines = []string{i18n.T("tui.modal.apps.empty", a.Name)}
		} else {
			m.modalLines = []string{
				i18n.T("tui.modal.apps.body", len(ad.Items), disk.FormatBytes(ad.TotalBytes()), a.Name),
				fmt.Sprintf("  [C] %s: %s", i18n.T("tui.badge.safe"), disk.FormatBytes(ad.SafeBytes())),
				fmt.Sprintf("  [A] %s: %s", i18n.T("ui.total"), disk.FormatBytes(ad.TotalBytes())),
			}
		}
	}
	return m, nil
}

func (m *Model) openConfirmModal(targets []item.Item, deferredReview []item.Item) {
	askCount := 0
	for _, it := range targets {
		if it.Risk != item.RiskSafe {
			askCount++
		}
	}
	m.pendingSweep = targets
	m.pendingNext = deferredReview
	m.modal = modalConfirmSweep
	m.modalTitle = i18n.T("tui.modal.confirm.title")
	lines := []string{
		i18n.T("tui.modal.confirm.body", len(targets), disk.FormatBytes(item.TotalBytes(targets))),
	}
	if askCount == 0 {
		lines = append(lines, i18n.T("tui.modal.confirm.safe"))
	} else {
		lines = append(lines, i18n.T("tui.modal.confirm.ask", askCount))
	}
	m.modalLines = lines
}

func (m *Model) openPreviewModal(it item.Item) {
	m.modal = modalPreview
	m.modalTitle = i18n.T("tui.modal.preview.title") + " — " + it.HumanName()
	var lines []string
	if it.Path != "" {
		lines = append(lines, it.Path, "")
	}
	if rem, err := cleaner.DefaultResolver(it); err == nil {
		if pv, ok := rem.(cleaner.Previewer); ok {
			for _, ln := range strings.Split(pv.Preview(it), "\n") {
				if strings.TrimSpace(ln) != "" {
					lines = append(lines, ln)
				}
			}
		} else {
			lines = append(lines, rem.Describe(it))
		}
	}
	if len(lines) > 10 {
		lines = lines[:10]
	}
	m.modalLines = lines
}
