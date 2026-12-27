package tui

// RGB represents a 24-bit TrueColor value.
type RGB struct {
	R, G, B uint8
	Valid   bool
}

func Hex(r, g, b uint8) RGB {
	return RGB{R: r, G: g, B: b, Valid: true}
}

// Scale multiplies RGB channels by factor (0.0 .. 1.0) to render authentic
// Turbo Vision translucent drop-shadows over underlying desktop/window cells.
func (c RGB) Scale(factor float64) RGB {
	if !c.Valid {
		return RGB{R: 0, G: 0, B: 0, Valid: true}
	}
	if factor < 0 {
		factor = 0
	}
	if factor > 1 {
		factor = 1
	}
	return RGB{
		R: uint8(float64(c.R) * factor),
		G: uint8(float64(c.G) * factor),
		B: uint8(float64(c.B) * factor),
		Valid: true,
	}
}

// Theme defines a complete Turbo-Vision-style color scheme.
type Theme struct {
	ID   string
	Name string

	DesktopBg   RGB
	DesktopFg   RGB
	DesktopRune rune

	MenuBg       RGB
	MenuFg       RGB
	MenuHotkey   RGB
	MenuActiveBg RGB
	MenuActiveFg RGB

	WinBg             RGB
	WinFg             RGB
	WinDim            RGB
	WinBorder         RGB
	WinBorderInactive RGB
	WinTitleBg        RGB
	WinTitleFg        RGB

	CursorBg RGB
	CursorFg RGB

	SafeFg   RGB
	AskFg    RGB
	DangerFg RGB
	AccentFg RGB

	ModalBg       RGB
	ModalFg       RGB
	ModalBorder   RGB
	ModalTitleBg  RGB
	ModalTitleFg  RGB
	ModalAccentFg RGB

	// Pixel-art stage colors
	StageBg    RGB
	StageDot   RGB
	StageFloor RGB
}

// ThemeTropical encodes mistah's Brutalist Tropical brand identity
// (Deep Jungle #0d2a1d, Maíz Cream #f4ead0, Axiote #ff6b35, Gold #ffd23f, Jade #4dd99a)
// mapped onto classic Turbo Vision window chrome & shadows.
var ThemeTropical = Theme{
	ID:          "tropical",
	Name:        "Tropical",
	DesktopBg:   Hex(0x06, 0x14, 0x0E),
	DesktopFg:   Hex(0x11, 0x30, 0x21),
	DesktopRune: '░',

	MenuBg:       Hex(0xF4, 0xEA, 0xD0),
	MenuFg:       Hex(0x0D, 0x2A, 0x1D),
	MenuHotkey:   Hex(0xD8, 0x43, 0x15),
	MenuActiveBg: Hex(0xFF, 0xD2, 0x3F),
	MenuActiveFg: Hex(0x0D, 0x2A, 0x1D),

	WinBg:             Hex(0x0D, 0x2A, 0x1D),
	WinFg:             Hex(0xF4, 0xEA, 0xD0),
	WinDim:            Hex(0x88, 0xAB, 0x97),
	WinBorder:         Hex(0xFF, 0xD2, 0x3F),
	WinBorderInactive: Hex(0x2E, 0x5E, 0x46),
	WinTitleBg:        Hex(0xFF, 0xD2, 0x3F),
	WinTitleFg:        Hex(0x0D, 0x2A, 0x1D),

	CursorBg: Hex(0xFF, 0x6B, 0x35),
	CursorFg: Hex(0xFF, 0xFD, 0xF7),

	SafeFg:   Hex(0x4D, 0xD9, 0x9A),
	AskFg:    Hex(0xFF, 0xD2, 0x3F),
	DangerFg: Hex(0xFF, 0x6B, 0x35),
	AccentFg: Hex(0xFF, 0xD2, 0x3F),

	ModalBg:       Hex(0xF4, 0xEA, 0xD0),
	ModalFg:       Hex(0x0D, 0x2A, 0x1D),
	ModalBorder:   Hex(0x0D, 0x2A, 0x1D),
	ModalTitleBg:  Hex(0xFF, 0x6B, 0x35),
	ModalTitleFg:  Hex(0xFF, 0xFD, 0xF7),
	ModalAccentFg: Hex(0xC9, 0x3B, 0x0B),

	StageBg:    Hex(0xED, 0xE0, 0xBD),
	StageDot:   Hex(0xD8, 0xC9, 0xA3),
	StageFloor: Hex(0x0D, 0x2A, 0x1D),
}

// ThemeBorland recreates the iconic 1991 Borland Turbo Vision / Turbo Pascal 7.0
// & Norton Utilities VGA palette (Royal Blue windows, Yellow double borders,
// Grey menu/dialogs with Red hotkey letters, and Cyan selection bars).
var ThemeBorland = Theme{
	ID:          "borland",
	Name:        "Turbo Pascal",
	DesktopBg:   Hex(0x00, 0x00, 0x55),
	DesktopFg:   Hex(0x22, 0x55, 0xAA),
	DesktopRune: '░',

	MenuBg:       Hex(0xC0, 0xC0, 0xC0),
	MenuFg:       Hex(0x00, 0x00, 0x00),
	MenuHotkey:   Hex(0xCC, 0x00, 0x00),
	MenuActiveBg: Hex(0x00, 0xAA, 0x00),
	MenuActiveFg: Hex(0x00, 0x00, 0x00),

	WinBg:             Hex(0x00, 0x00, 0xAA),
	WinFg:             Hex(0xFF, 0xFF, 0xFF),
	WinDim:            Hex(0x55, 0xFF, 0xFF),
	WinBorder:         Hex(0xFF, 0xFF, 0x55),
	WinBorderInactive: Hex(0x55, 0xAA, 0xFF),
	WinTitleBg:        Hex(0xFF, 0xFF, 0xFF),
	WinTitleFg:        Hex(0x00, 0x00, 0xAA),

	CursorBg: Hex(0x00, 0xAA, 0xAA),
	CursorFg: Hex(0x00, 0x00, 0x00),

	SafeFg:   Hex(0x55, 0xFF, 0x55),
	AskFg:    Hex(0xFF, 0xFF, 0x55),
	DangerFg: Hex(0xFF, 0x55, 0x55),
	AccentFg: Hex(0xFF, 0xFF, 0x55),

	ModalBg:       Hex(0xC0, 0xC0, 0xC0),
	ModalFg:       Hex(0x00, 0x00, 0x00),
	ModalBorder:   Hex(0xFF, 0xFF, 0xFF),
	ModalTitleBg:  Hex(0x00, 0x00, 0xAA),
	ModalTitleFg:  Hex(0xFF, 0xFF, 0x55),
	ModalAccentFg: Hex(0xAA, 0x00, 0x00),

	StageBg:    Hex(0x00, 0x18, 0x7A),
	StageDot:   Hex(0x00, 0x2B, 0x9E),
	StageFloor: Hex(0x55, 0xFF, 0xFF),
}

var AllThemes = []Theme{ThemeTropical, ThemeBorland}
