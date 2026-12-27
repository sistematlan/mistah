package tui

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/sistematlan/mistah/internal/disk"
	"github.com/sistematlan/mistah/internal/i18n"
	"github.com/sistematlan/mistah/internal/item"
	"github.com/sistematlan/mistah/internal/wizard"
)

func checkGlyph() string {
	if runtime.GOOS == "windows" {
		return "[√]"
	}
	return "[✓]"
}

func spinGlyph(tick int) string {
	frames := []string{"|", "/", "-", "\\"}
	return frames[(tick/2)%len(frames)]
}

func (m *Model) View() string {
	w := max(72, m.width)
	h := max(22, m.height)
	th := m.Theme()

	scr := NewScreen(w, h)
	scr.Clear(th.DesktopRune, th.DesktopFg, th.DesktopBg)

	m.drawTopMenuBar(scr, th)
	m.drawBottomHotkeyBar(scr, th)

	switch m.tab {
	case tabQuick:
		m.drawQuickView(scr, th)
	case tabExplorer:
		m.drawExplorerView(scr, th)
	case tabApps:
		m.drawAppsView(scr, th)
	}

	if m.modal != modalNone {
		m.drawModal(scr, th)
	}

	return scr.RenderANSI()
}

func (m *Model) drawTopMenuBar(scr *Screen, th Theme) {
	scr.FillRect(0, 0, scr.W, 1, ' ', th.MenuFg, th.MenuBg, false)

	// Brand mark
	x := 1
	x += scr.WriteClipped(x, 0, 11, " ■ mistah ", th.WinTitleFg, th.WinBorder, true)
	x += 2

	tabs := []struct {
		id    tabID
		label string
	}{
		{tabQuick, i18n.T("tui.tab.quick")},
		{tabExplorer, i18n.T("tui.tab.explorer")},
		{tabApps, i18n.T("tui.tab.apps")},
	}

	for _, tb := range tabs {
		txt := " " + tb.label + " "
		tw := runewidth.StringWidth(txt)
		if m.tab == tb.id {
			scr.WriteClipped(x, 0, tw, txt, th.MenuActiveFg, th.MenuActiveBg, true)
		} else {
			writeMenuHotItem(scr, x, 0, txt, th.MenuFg, th.MenuHotkey, th.MenuBg)
		}
		x += tw + 1
	}

	// Right-aligned compact icon, update, theme & language indicators
	langTag := strings.ToUpper(string(i18n.Current()))
	fullInfo := fmt.Sprintf(" %s  %s  T:%s  L:%s ",
		i18n.T("tui.shortcut.label"),
		i18n.T("tui.update.label"),
		th.Name,
		langTag)
	medInfo := fmt.Sprintf(" %s  T:%s  L:%s ",
		i18n.T("tui.update.label"),
		th.Name,
		langTag)
	switch {
	case scr.W-runewidth.StringWidth(fullInfo) > x+1:
		writeMenuHotItem(scr, scr.W-runewidth.StringWidth(fullInfo)-1, 0, fullInfo, th.MenuFg, th.MenuHotkey, th.MenuBg)
	case scr.W-runewidth.StringWidth(medInfo) > x+1:
		writeMenuHotItem(scr, scr.W-runewidth.StringWidth(medInfo)-1, 0, medInfo, th.MenuFg, th.MenuHotkey, th.MenuBg)
	default:
		compactInfo := fmt.Sprintf(" I  U  T:%s  L:%s ", th.Name, langTag)
		cw := runewidth.StringWidth(compactInfo)
		if scr.W-cw > x {
			writeMenuHotItem(scr, scr.W-cw, 0, compactInfo, th.MenuFg, th.MenuHotkey, th.MenuBg)
		}
	}
}

func (m *Model) drawBottomHotkeyBar(scr *Screen, th Theme) {
	y := scr.H - 1
	scr.FillRect(0, y, scr.W, 1, ' ', th.MenuFg, th.MenuBg, false)

	var keys string
	switch {
	case m.modal == modalAppClean && len(m.currentAppAssociated().Items) > 0:
		keys = " " + i18n.T("tui.modal.apps.keys")
	case m.modal != modalNone:
		keys = " " + i18n.T("tui.keys.modal")
	case m.tab == tabExplorer:
		keys = " " + i18n.T("tui.keys.explorer")
	case m.tab == tabApps:
		keys = " " + i18n.T("tui.keys.apps")
	default:
		keys = " " + i18n.T("tui.keys.quick")
	}

	// Highlight key tokens cleanly in Turbo Vision hotkey color
	tokens := strings.Split(keys, "  ")
	x := 1
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		parts := strings.SplitN(tok, " ", 2)
		kw := runewidth.StringWidth(parts[0])
		if x+kw+2 >= scr.W {
			break
		}
		scr.WriteClipped(x, y, kw, parts[0], th.MenuHotkey, th.MenuBg, true)
		x += kw + 1
		if len(parts) == 2 {
			lw := runewidth.StringWidth(parts[1])
			scr.WriteClipped(x, y, min(lw, scr.W-x-1), parts[1], th.MenuFg, th.MenuBg, false)
			x += lw + 2
		}
	}
}

func writeMenuHotItem(scr *Screen, x, y int, txt string, fg, hotFg, bg RGB) {
	col := 0
	highlighted := false
	for _, r := range txt {
		rw := runewidth.RuneWidth(r)
		if rw <= 0 {
			continue
		}
		useHot := false
		if !highlighted && ((r >= '1' && r <= '9') || r == 'T' || r == 'L' || r == 'U' || r == 'I') {
			useHot = true
			highlighted = true
		}
		if r == ' ' && highlighted {
			// allow next token's hotkey (for rightInfo)
			highlighted = false
		}
		c := fg
		if useHot {
			c = hotFg
		}
		scr.Set(x+col, y, r, c, bg, useHot)
		col += rw
	}
}

func (m *Model) drawQuickView(scr *Screen, th Theme) {
	bodyY := 2
	bodyH := scr.H - 4
	leftW := max(36, (scr.W-6)*44/100)
	rightW := scr.W - leftW - 5
	leftX := 2
	rightX := leftX + leftW + 2

	stageWinH := max(15, (bodyH*60)/100)
	diskWinH := bodyH - stageWinH - 1
	if diskWinH < 7 {
		diskWinH = 7
		stageWinH = max(12, bodyH-diskWinH-1)
	}

	// 1. Top-Left: Pixel-Art Broom Stage Window
	scr.DrawWindow(leftX, bodyY, leftW, stageWinH, i18n.T("tui.win.stage"),
		th.WinBg, th.WinFg, th.WinBorder, th.WinTitleBg, th.WinTitleFg, true, true)

	pixW := max(20, leftW-4)
	pixCharH := max(12, stageWinH-3)
	pixH := pixCharH * 2
	canvas := m.broom.Render(pixW, pixH, th)
	scr.BlitPixels(leftX+2, bodyY+1, canvas)

	// Status line right below pixel stage (CP437/Consolas safe symbols)
	statusY := bodyY + stageWinH - 2
	var statusTxt string
	statusFg := th.SafeFg
	switch {
	case m.scanning:
		statusTxt = spinGlyph(m.broom.Tick) + " " + i18n.T("tui.scanning")
		statusFg = th.AccentFg
	case m.sweeping:
		statusTxt = spinGlyph(m.broom.Tick) + " " + i18n.T("tui.sweeping")
		statusFg = th.AccentFg
	default:
		statusTxt = "♦ " + i18n.T("tui.status.ready", disk.FormatBytes(m.totals.Deep), len(m.allItems))
	}
	scr.WriteClipped(leftX+2, statusY, leftW-4, statusTxt, statusFg, th.WinBg, true)

	// 2. Bottom-Left: Norton SpeedDisk-style Visual Disk Map
	diskY := bodyY + stageWinH + 1
	scr.DrawWindow(leftX, diskY, leftW, diskWinH, i18n.T("tui.win.disk"),
		th.WinBg, th.WinFg, th.WinBorderInactive, th.WinTitleBg, th.WinTitleFg, false, true)
	m.drawDiskMap(scr, th, leftX+2, diskY+1, leftW-4, diskWinH-2)

	// 3. Right: Interactive 3-Level Selector
	scr.DrawWindow(rightX, bodyY, rightW, bodyH, i18n.T("tui.win.levels"),
		th.WinBg, th.WinFg, th.WinBorder, th.WinTitleBg, th.WinTitleFg, true, true)

	scr.WriteClipped(rightX+3, bodyY+2, rightW-6, i18n.T("wizard.tagline"), th.WinDim, th.WinBg, false)

	levels := []struct {
		lvl   wizard.Level
		badge string
		name  string
		desc  string
		bytes int64
	}{
		{wizard.LevelLight, "01 · LIGHT", i18n.T("wizard.level.light.name"), i18n.T(wizard.LevelDescKey(wizard.LevelLight)), m.totals.Light},
		{wizard.LevelStandard, "02 · STANDARD", i18n.T("wizard.level.standard.name"), i18n.T(wizard.LevelDescKey(wizard.LevelStandard)), m.totals.Standard},
		{wizard.LevelDeep, "03 · DEEP", i18n.T("wizard.level.deep.name"), i18n.T(wizard.LevelDescKey(wizard.LevelDeep)), m.totals.Deep},
	}

	cardH := max(4, (bodyH-6)/3)
	cy := bodyY + 4
	for idx, lv := range levels {
		isSel := idx == m.levelCursor
		cBg := th.WinBg
		cFg := th.WinFg
		dimFg := th.WinDim
		sizeFg := th.SafeFg
		if isSel {
			cBg = th.CursorBg
			cFg = th.CursorFg
			dimFg = th.CursorFg
			sizeFg = th.CursorFg
		}
		if cy+3 >= bodyY+bodyH-1 {
			break
		}
		scr.FillRect(rightX+2, cy, rightW-4, min(cardH-1, 4), ' ', cFg, cBg, false)

		pointer := "  "
		if isSel {
			pointer = "► "
		}
		header := fmt.Sprintf("%s[%s]  %s", pointer, lv.badge, lv.name)
		scr.WriteClipped(rightX+3, cy, rightW-18, header, cFg, cBg, true)

		szStr := disk.FormatBytes(lv.bytes)
		sw := runewidth.StringWidth(szStr)
		scr.WriteClipped(rightX+rightW-4-sw, cy, sw, szStr, sizeFg, cBg, true)

		scr.WriteClipped(rightX+5, cy+1, rightW-8, lv.desc, dimFg, cBg, false)

		safe, rev := wizard.PlanForSplit(lv.lvl, m.inv)
		meta := fmt.Sprintf("%d %s · %d %s",
			len(safe), strings.ToLower(i18n.T("tui.badge.safe")),
			len(rev), strings.ToLower(i18n.T("tui.badge.ask")))
		scr.WriteClipped(rightX+5, cy+2, rightW-8, meta, dimFg, cBg, false)

		cy += cardH
	}
}

func (m *Model) drawDiskMap(scr *Screen, th Theme, x, y, w, h int) {
	if w < 10 || h < 3 {
		return
	}
	total := max(int64(1), int64(m.diskInfo.Total))
	reclaim := m.totals.Deep
	switch m.levelCursor {
	case 0:
		reclaim = m.totals.Light
	case 1:
		reclaim = m.totals.Standard
	}
	usedNet := max(int64(0), int64(m.diskInfo.Used)-reclaim)

	cells := w
	reclaimCells := int((reclaim * int64(cells)) / total)
	if reclaim > 0 && reclaimCells == 0 {
		reclaimCells = 1
	}
	usedCells := int((usedNet * int64(cells)) / total)
	if usedCells+reclaimCells > cells {
		usedCells = max(0, cells-reclaimCells)
	}

	// Row 0: compact summary numbers so "Libre: 10.3 GB" never clips
	line := fmt.Sprintf("%s:%s  %s:%s  %s:%s",
		i18n.T("tui.disk.used"), strings.ReplaceAll(m.diskInfo.UsedStr, " ", ""),
		i18n.T("tui.disk.reclaim"), strings.ReplaceAll(disk.FormatBytes(reclaim), " ", ""),
		i18n.T("tui.disk.free"), strings.ReplaceAll(m.diskInfo.FreeStr, " ", ""))
	scr.WriteClipped(x, y, w, line, th.WinFg, th.WinBg, false)

	// Rows 1..min(2): Norton SpeedDisk block cluster map!
	barRows := 1
	if h >= 5 {
		barRows = 2
	}
	totalBarCells := cells * barRows
	recTotal := int((reclaim * int64(totalBarCells)) / total)
	if reclaim > 0 && recTotal == 0 {
		recTotal = 1
	}
	usedTotal := int((usedNet * int64(totalBarCells)) / total)
	if usedTotal+recTotal > totalBarCells {
		usedTotal = max(0, totalBarCells-recTotal)
	}

	idx := 0
	for r := 0; r < barRows; r++ {
		for c := 0; c < cells; c++ {
			switch {
			case idx < usedTotal:
				scr.Set(x+c, y+1+r, '█', th.WinDim, th.WinBg, false)
			case idx < usedTotal+recTotal:
				scr.Set(x+c, y+1+r, '▓', th.DangerFg, th.WinBg, true)
			default:
				scr.Set(x+c, y+1+r, '░', th.SafeFg, th.WinBg, false)
			}
			idx++
		}
	}

	// Color-matched legend swatches matching the exact cluster colors above!
	legendY := y + 1 + barRows
	if legendY < y+h {
		lx := x
		scr.Set(lx, legendY, '█', th.WinDim, th.WinBg, false)
		lx += 2
		lx += scr.WriteClipped(lx, legendY, max(0, x+w-lx), i18n.T("tui.disk.used")+"  ", th.WinFg, th.WinBg, false)

		if lx+4 < x+w {
			scr.Set(lx, legendY, '▓', th.DangerFg, th.WinBg, true)
			lx += 2
			lx += scr.WriteClipped(lx, legendY, max(0, x+w-lx), i18n.T("tui.disk.reclaim")+"  ", th.WinFg, th.WinBg, false)
		}
		if lx+4 < x+w {
			scr.Set(lx, legendY, '░', th.SafeFg, th.WinBg, false)
			lx += 2
			scr.WriteClipped(lx, legendY, max(0, x+w-lx), i18n.T("tui.disk.free"), th.WinFg, th.WinBg, false)
		}
	}
}

func (m *Model) drawExplorerView(scr *Screen, th Theme) {
	bodyY := 2
	bodyH := scr.H - 4
	detailH := 6
	listH := bodyH - detailH - 1
	winW := scr.W - 5

	chosen := m.selectedItems()
	title := fmt.Sprintf("%s — %s",
		i18n.T("tui.win.explorer"),
		i18n.T("tui.status.selected", len(chosen), disk.FormatBytes(item.TotalBytes(chosen))))

	scr.DrawWindow(2, bodyY, winW, listH, title,
		th.WinBg, th.WinFg, th.WinBorder, th.WinTitleBg, th.WinTitleFg, true, true)

	rowsAvail := max(1, listH-2)
	if m.explorerCursor < m.explorerOffset {
		m.explorerOffset = m.explorerCursor
	}
	if m.explorerCursor >= m.explorerOffset+rowsAvail {
		m.explorerOffset = m.explorerCursor - rowsAvail + 1
	}

	if len(m.allItems) == 0 {
		msg := i18n.T("ui.nothing")
		if m.scanning {
			msg = i18n.T("tui.scanning")
		}
		scr.WriteClipped(4, bodyY+2, winW-8, msg, th.WinDim, th.WinBg, false)
	} else {
		for r := 0; r < rowsAvail; r++ {
			idx := m.explorerOffset + r
			if idx >= len(m.allItems) {
				break
			}
			it := m.allItems[idx]
			ry := bodyY + 1 + r
			isCur := idx == m.explorerCursor

			rBg := th.WinBg
			rFg := th.WinFg
			badgeFg := th.SafeFg
			badgeTxt := i18n.T("tui.badge.safe")
			if it.Risk == item.RiskAskBefore {
				badgeFg = th.AskFg
				badgeTxt = i18n.T("tui.badge.ask")
			} else if it.Risk == item.RiskDangerous {
				badgeFg = th.DangerFg
				badgeTxt = i18n.T("tui.badge.danger")
			}

			if isCur {
				rBg = th.CursorBg
				rFg = th.CursorFg
				badgeFg = th.CursorFg
			}
			scr.FillRect(3, ry, winW-2, 1, ' ', rFg, rBg, false)

			mark := "[ ]"
			if m.selected[idx] {
				mark = checkGlyph()
			}
			scr.WriteClipped(4, ry, 3, mark, rFg, rBg, m.selected[idx])
			scr.WriteClipped(9, ry, 9, fmt.Sprintf("%-8s", badgeTxt), badgeFg, rBg, true)

			sz := fmt.Sprintf("%10s", disk.FormatBytes(it.Bytes))
			scr.WriteClipped(winW-11, ry, 10, sz, rFg, rBg, true)

			nameMax := max(12, winW-32)
			scr.WriteClipped(19, ry, nameMax, it.HumanName(), rFg, rBg, isCur)
		}
	}

	// Bottom Inspector Window
	detY := bodyY + listH + 1
	scr.DrawWindow(2, detY, winW, detailH, i18n.T("tui.win.detail"),
		th.WinBg, th.WinFg, th.WinBorderInactive, th.WinTitleBg, th.WinTitleFg, false, true)

	if len(m.allItems) > 0 && m.explorerCursor < len(m.allItems) {
		it := m.allItems[m.explorerCursor]
		scr.WriteClipped(4, detY+1, winW-6, it.HumanDetail(true), th.WinFg, th.WinBg, true)
		pathStr := it.Path
		if pathStr == "" {
			pathStr = it.Tool
		}
		scr.WriteClipped(4, detY+2, winW-6, i18n.T("ui.path")+": "+pathStr, th.WinDim, th.WinBg, false)
		scr.WriteClipped(4, detY+3, winW-6, i18n.T("ui.risk")+": "+it.HumanRisk(), th.AccentFg, th.WinBg, false)
	}
}

func (m *Model) drawAppsView(scr *Screen, th Theme) {
	bodyY := 2
	bodyH := scr.H - 4
	leftW := max(36, (scr.W-6)*52/100)
	rightW := scr.W - leftW - 5
	leftX := 2
	rightX := leftX + leftW + 2

	scr.DrawWindow(leftX, bodyY, leftW, bodyH, fmt.Sprintf("%s (%d)", i18n.T("tui.win.apps"), len(m.appList)),
		th.WinBg, th.WinFg, th.WinBorder, th.WinTitleBg, th.WinTitleFg, true, true)

	rowsAvail := max(1, bodyH-2)
	if m.appCursor < m.appOffset {
		m.appOffset = m.appCursor
	}
	if m.appCursor >= m.appOffset+rowsAvail {
		m.appOffset = m.appCursor - rowsAvail + 1
	}

	for r := 0; r < rowsAvail; r++ {
		idx := m.appOffset + r
		if idx >= len(m.appList) {
			break
		}
		a := m.appList[idx]
		ry := bodyY + 1 + r
		isCur := idx == m.appCursor
		rBg, rFg := th.WinBg, th.WinFg
		if isCur {
			rBg, rFg = th.CursorBg, th.CursorFg
		}
		scr.FillRect(leftX+1, ry, leftW-2, 1, ' ', rFg, rBg, false)
		sz := fmt.Sprintf("%9s", disk.FormatBytes(a.Bytes))
		scr.WriteClipped(leftX+leftW-11, ry, 9, sz, rFg, rBg, true)
		scr.WriteClipped(leftX+3, ry, max(10, leftW-16), a.Name, rFg, rBg, isCur)
	}

	// Right: App Leftovers & Cache Inspector
	scr.DrawWindow(rightX, bodyY, rightW, bodyH, i18n.T("tui.win.leftovers"),
		th.WinBg, th.WinFg, th.WinBorderInactive, th.WinTitleBg, th.WinTitleFg, false, true)

	if len(m.appList) > 0 && m.appCursor < len(m.appList) {
		a := m.appList[m.appCursor]
		ad := m.currentAppAssociated()

		scr.WriteClipped(rightX+2, bodyY+1, rightW-4, a.Name, th.AccentFg, th.WinBg, true)
		scr.WriteClipped(rightX+2, bodyY+2, rightW-4,
			fmt.Sprintf("%s: %s  ·  %s: %s", i18n.T("tui.apps.bundle"), disk.FormatBytes(a.Bytes), i18n.T("tui.apps.last-used"), a.LastUsedLabel()),
			th.WinFg, th.WinBg, false)
		scr.WriteClipped(rightX+2, bodyY+3, rightW-4, a.Path, th.WinDim, th.WinBg, false)

		y := bodyY + 5
		if len(ad.Items) == 0 {
			scr.WriteClipped(rightX+2, y, rightW-4, i18n.T("tui.modal.apps.empty", a.Name), th.WinDim, th.WinBg, false)
		} else {
			for _, it := range ad.Items {
				if y >= bodyY+bodyH-3 {
					break
				}
				bFg := th.SafeFg
				bTag := "[" + i18n.T("tui.badge.safe") + "]"
				if it.Risk != item.RiskSafe {
					bFg = th.AskFg
					bTag = "[" + i18n.T("tui.badge.ask") + "]"
				}
				scr.WriteClipped(rightX+2, y, 10, bTag, bFg, th.WinBg, true)
				sz := disk.FormatBytes(it.Bytes)
				sw := runewidth.StringWidth(sz)
				scr.WriteClipped(rightX+rightW-3-sw, y, sw, sz, th.WinFg, th.WinBg, true)
				scr.WriteClipped(rightX+13, y, max(8, rightW-18-sw), it.Name, th.WinFg, th.WinBg, false)
				y++
			}
			scr.WriteClipped(rightX+2, bodyY+bodyH-2, rightW-4, i18n.T("tui.apps.hint"), th.SafeFg, th.WinBg, true)
		}
	}
}

func wrapModalLines(lines []string, maxW int) []string {
	if maxW < 16 {
		return lines
	}
	var out []string
	for _, ln := range lines {
		if ln == "" || runewidth.StringWidth(ln) <= maxW {
			out = append(out, ln)
			continue
		}
		words := strings.Fields(ln)
		if len(words) == 0 {
			out = append(out, ln)
			continue
		}
		cur := ""
		for _, w := range words {
			cand := w
			if cur != "" {
				cand = cur + " " + w
			}
			if runewidth.StringWidth(cand) <= maxW {
				cur = cand
			} else {
				if cur != "" {
					out = append(out, cur)
				}
				cur = w
			}
		}
		if cur != "" {
			out = append(out, cur)
		}
	}
	return out
}

func (m *Model) drawModal(scr *Screen, th Theme) {
	mw := min(scr.W-8, 68)
	wrapped := wrapModalLines(m.modalLines, mw-6)
	mh := min(scr.H-4, len(wrapped)+6)
	if mh < 7 {
		mh = 7
	}
	mx := (scr.W - mw) / 2
	my := (scr.H - mh) / 2

	scr.DrawWindow(mx, my, mw, mh, m.modalTitle,
		th.ModalBg, th.ModalFg, th.ModalBorder, th.ModalTitleBg, th.ModalTitleFg, true, true)

	for i, ln := range wrapped {
		ry := my + 2 + i
		if ry >= my+mh-2 {
			break
		}
		scr.WriteClipped(mx+3, ry, mw-6, ln, th.ModalFg, th.ModalBg, i == 0)
	}

	// Classic centered Turbo Vision button prompt at modal bottom
	var btnLine string
	switch {
	case m.modal == modalAppClean && len(m.currentAppAssociated().Items) > 0:
		btnLine = "[ C: " + i18n.T("tui.badge.safe") + " ]   [ A: " + i18n.T("ui.total") + " ]   [ Esc ]"
	case m.modal == modalConfirmSweep || m.modal == modalUpdateConfirm:
		btnLine = "[ Enter: OK ]   [ Esc: Cancel ]"
	case m.modal == modalUpdateBusy:
		btnLine = spinGlyph(m.broom.Tick)
	default:
		btnLine = "[ Enter / Esc ]"
	}
	bw := runewidth.StringWidth(btnLine)
	bx := mx + max(2, (mw-bw)/2)
	scr.WriteClipped(bx, my+mh-2, mw-4, btnLine, th.ModalAccentFg, th.ModalBg, true)
}
