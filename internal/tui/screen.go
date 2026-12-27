package tui

import (
	"strconv"
	"strings"

	"github.com/mattn/go-runewidth"
)

// Cell represents one terminal character cell on our 2D compositor grid.
type Cell struct {
	Ch   rune
	Fg   RGB
	Bg   RGB
	Bold bool
	Skip bool // second column of a wide (2-cell) CJK/emoji rune
}

// Screen is a fast, zero-wrap 2D cell framebuffer supporting overlapping
// Turbo Vision windows, translucent drop-shadows, and half-block pixel blitting.
type Screen struct {
	W, H  int
	Cells []Cell
}

func NewScreen(w, h int) *Screen {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	s := &Screen{W: w, H: h, Cells: make([]Cell, w*h)}
	s.Clear(' ', Hex(255, 255, 255), Hex(0, 0, 0))
	return s
}

func (s *Screen) Clear(ch rune, fg, bg RGB) {
	c := Cell{Ch: ch, Fg: fg, Bg: bg}
	for i := range s.Cells {
		s.Cells[i] = c
	}
}

func (s *Screen) Set(x, y int, ch rune, fg, bg RGB, bold bool) {
	if x < 0 || x >= s.W || y < 0 || y >= s.H {
		return
	}
	idx := y*s.W + x
	rw := runewidth.RuneWidth(ch)
	if rw <= 0 {
		ch = ' '
		rw = 1
	}
	if rw == 2 && x+1 >= s.W {
		s.Cells[idx] = Cell{Ch: ' ', Fg: fg, Bg: bg, Bold: bold}
		return
	}
	s.Cells[idx] = Cell{Ch: ch, Fg: fg, Bg: bg, Bold: bold}
	if rw == 2 {
		s.Cells[idx+1] = Cell{Ch: ' ', Fg: fg, Bg: bg, Bold: bold, Skip: true}
	}
}

func (s *Screen) FillRect(x, y, w, h int, ch rune, fg, bg RGB, bold bool) {
	for row := y; row < y+h; row++ {
		if row < 0 || row >= s.H {
			continue
		}
		for col := x; col < x+w; col++ {
			if col < 0 || col >= s.W {
				continue
			}
			s.Cells[row*s.W+col] = Cell{Ch: ch, Fg: fg, Bg: bg, Bold: bold}
		}
	}
}

// ShadowRect dims underlying cells by factor (authentic Turbo Vision drop-shadow!).
func (s *Screen) ShadowRect(x, y, w, h int, factor float64) {
	for row := y; row < y+h; row++ {
		if row < 0 || row >= s.H {
			continue
		}
		for col := x; col < x+w; col++ {
			if col < 0 || col >= s.W {
				continue
			}
			idx := row*s.W + col
			c := s.Cells[idx]
			c.Fg = c.Fg.Scale(factor)
			c.Bg = c.Bg.Scale(factor)
			c.Bold = false
			s.Cells[idx] = c
		}
	}
}

// WriteClipped writes a plain string starting at (x, y), clipped to maxWidth cells.
func (s *Screen) WriteClipped(x, y, maxWidth int, text string, fg, bg RGB, bold bool) int {
	if y < 0 || y >= s.H || maxWidth <= 0 {
		return 0
	}
	col := 0
	for _, r := range text {
		if r == '\n' || r == '\r' {
			break
		}
		if r == '\t' {
			r = ' '
		}
		rw := runewidth.RuneWidth(r)
		if rw <= 0 {
			continue
		}
		if col+rw > maxWidth {
			if col < maxWidth {
				s.Set(x+col, y, '…', fg, bg, bold)
				col++
			}
			break
		}
		s.Set(x+col, y, r, fg, bg, bold)
		col += rw
	}
	return col
}

// DrawWindow renders a classic Borland Turbo Vision double-bordered window
// (`╔══╡ Title ╞══╗`) with optional 2-column right & 1-row bottom drop shadow.
func (s *Screen) DrawWindow(x, y, w, h int, title string, bg, fg, border, titleBg, titleFg RGB, active, shadow bool) {
	if w < 4 || h < 3 {
		return
	}
	if shadow {
		s.ShadowRect(x+w, y+1, 2, h, 0.30)
		s.ShadowRect(x+2, y+h, w-2, 1, 0.30)
	}

	s.FillRect(x, y, w, h, ' ', fg, bg, false)

	var tl, tr, bl, br, horz, vert rune
	if active {
		tl, tr, bl, br, horz, vert = '╔', '╗', '╚', '╝', '═', '║'
	} else {
		tl, tr, bl, br, horz, vert = '┌', '┐', '└', '┘', '─', '│'
	}

	s.Set(x, y, tl, border, bg, active)
	s.Set(x+w-1, y, tr, border, bg, active)
	s.Set(x, y+h-1, bl, border, bg, active)
	s.Set(x+w-1, y+h-1, br, border, bg, active)

	for col := x + 1; col < x+w-1; col++ {
		s.Set(col, y, horz, border, bg, active)
		s.Set(col, y+h-1, horz, border, bg, active)
	}
	for row := y + 1; row < y+h-1; row++ {
		s.Set(x, row, vert, border, bg, active)
		s.Set(x+w-1, row, vert, border, bg, active)
	}

	if title != "" && w > 8 {
		badge := " " + title + " "
		bw := runewidth.StringWidth(badge)
		maxBW := w - 6
		if bw > maxBW {
			badge = " " + runewidth.Truncate(title, maxBW-2, "…") + " "
			bw = runewidth.StringWidth(badge)
		}
		tx := x + (w-bw)/2
		if tx > x+1 {
			s.Set(tx-1, y, '╡', border, bg, active)
		}
		s.WriteClipped(tx, y, bw, badge, titleFg, titleBg, true)
		if tx+bw < x+w-1 {
			s.Set(tx+bw, y, '╞', border, bg, active)
		}
	}
}

// BlitPixels renders a 2D pixel framebuffer at character coords (sx, sy)
// using Unicode upper-half blocks ('▀'), packing 2 vertical pixels per cell.
func (s *Screen) BlitPixels(sx, sy int, pc *PixelCanvas) {
	if pc == nil {
		return
	}
	charH := (pc.H + 1) / 2
	for cy := 0; cy < charH; cy++ {
		ty := sy + cy
		if ty < 0 || ty >= s.H {
			continue
		}
		pyTop := cy * 2
		pyBot := pyTop + 1
		for cx := 0; cx < pc.W; cx++ {
			tx := sx + cx
			if tx < 0 || tx >= s.W {
				continue
			}
			top := pc.At(cx, pyTop)
			bot := top
			if pyBot < pc.H {
				bot = pc.At(cx, pyBot)
			}
			if top == bot {
				s.Set(tx, ty, ' ', top, top, false)
			} else {
				s.Set(tx, ty, '▀', top, bot, false)
			}
		}
	}
}

// RenderANSI serializes the 2D screen into a diff-compressed 24-bit ANSI string.
func (s *Screen) RenderANSI() string {
	var b strings.Builder
	b.Grow(s.W * s.H * 8)

	for y := 0; y < s.H; y++ {
		if y > 0 {
			b.WriteString("\x1b[0m\n")
		}
		var curFg, curBg RGB
		hasFg, hasBg, curBold := false, false, false

		for x := 0; x < s.W; x++ {
			c := s.Cells[y*s.W+x]
			if c.Skip {
				continue
			}
			needBoldChange := c.Bold != curBold
			needFgChange := !hasFg || c.Fg != curFg
			needBgChange := !hasBg || c.Bg != curBg

			if needBoldChange && !c.Bold {
				// Reset clears bold; force color re-emit
				b.WriteString("\x1b[0m")
				curBold = false
				hasFg, hasBg = false, false
				needFgChange, needBgChange = true, true
			}

			if (c.Bold && !curBold) || needFgChange || needBgChange {
				b.WriteString("\x1b[")
				first := true
				if c.Bold && !curBold {
					b.WriteByte('1')
					curBold = true
					first = false
				}
				if needFgChange && c.Fg.Valid {
					if !first {
						b.WriteByte(';')
					}
					b.WriteString("38;2;")
					b.WriteString(strconv.Itoa(int(c.Fg.R)))
					b.WriteByte(';')
					b.WriteString(strconv.Itoa(int(c.Fg.G)))
					b.WriteByte(';')
					b.WriteString(strconv.Itoa(int(c.Fg.B)))
					curFg = c.Fg
					hasFg = true
					first = false
				}
				if needBgChange && c.Bg.Valid {
					if !first {
						b.WriteByte(';')
					}
					b.WriteString("48;2;")
					b.WriteString(strconv.Itoa(int(c.Bg.R)))
					b.WriteByte(';')
					b.WriteString(strconv.Itoa(int(c.Bg.G)))
					b.WriteByte(';')
					b.WriteString(strconv.Itoa(int(c.Bg.B)))
					curBg = c.Bg
					hasBg = true
				}
				b.WriteByte('m')
			}

			ch := c.Ch
			if ch == 0 {
				ch = ' '
			}
			b.WriteRune(ch)
		}
	}
	b.WriteString("\x1b[0m")
	return b.String()
}
