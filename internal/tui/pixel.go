package tui

// PixelCanvas is a true 2D pixel framebuffer rendered onto the terminal via
// Unicode half-blocks ('▀' = 2 vertical pixels per terminal character cell).
type PixelCanvas struct {
	W, H   int
	Pixels []RGB
}

func NewPixelCanvas(w, h int) *PixelCanvas {
	if w < 4 {
		w = 4
	}
	if h < 4 {
		h = 4
	}
	return &PixelCanvas{W: w, H: h, Pixels: make([]RGB, w*h)}
}

func (pc *PixelCanvas) Fill(c RGB) {
	for i := range pc.Pixels {
		pc.Pixels[i] = c
	}
}

func (pc *PixelCanvas) Plot(x, y int, c RGB) {
	if !c.Valid || x < 0 || x >= pc.W || y < 0 || y >= pc.H {
		return
	}
	pc.Pixels[y*pc.W+x] = c
}

func (pc *PixelCanvas) Rect(x, y, w, h int, c RGB) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			pc.Plot(px, py, c)
		}
	}
}

func (pc *PixelCanvas) At(x, y int) RGB {
	if x < 0 || x >= pc.W || y < 0 || y >= pc.H {
		return RGB{}
	}
	return pc.Pixels[y*pc.W+x]
}

// Sprite map palette legend shared by the artisan broom & clutter sprites:
//
//	'.' transparent
//	'K' deep ink outline (#0d2a1d)
//	'O' axiote wood/accent (#ff6b35)
//	'G' maíz gold straw (#ffd23f)
//	'J' yucatec jade (#4dd99a)
//	'C' warm cream highlight (#f4ead0)
func spritePalette(th Theme) map[byte]RGB {
	ink := Hex(0x0D, 0x2A, 0x1D)
	if th.ID == "borland" {
		ink = Hex(0x00, 0x00, 0x22)
	}
	return map[byte]RGB{
		'K': ink,
		'O': Hex(0xFF, 0x6B, 0x35),
		'G': Hex(0xFF, 0xD2, 0x3F),
		'J': Hex(0x4D, 0xD9, 0x9A),
		'C': Hex(0xF4, 0xEA, 0xD0),
	}
}

func (pc *PixelCanvas) DrawSprite(ox, oy int, rows []string, pal map[byte]RGB) {
	for ry, row := range rows {
		for rx := 0; rx < len(row); rx++ {
			if c, ok := pal[row[rx]]; ok {
				pc.Plot(ox+rx, oy+ry, c)
			}
		}
	}
}

// 4 multi-frame pixel-art sprites for the Artisan Brutalist Broom (17w × 22h px):
// Slender 3px angled wooden handle + jade ferrule + flared golden straw shoulders
// + Yucatec woven cuff + dynamic bending straw skirt!
var (
	broomFrameRest = []string{
		".......KKK.......",
		".......KCK.......",
		".......KOK.......",
		".......KOK.......",
		".......KOGK......",
		".......KOK.......",
		".......KOK.......",
		".......KOGK......",
		".......KOK.......",
		".......KOK.......",
		"......KKJKK......",
		".....KKGGGKK.....",
		"....KKGOGOGKK....",
		"...KKGGGGGGGKK...",
		"..KKJJJJJJJJJKK..",
		"..KKOOOOOOOOOKK..",
		"..KGGGGGGGGGGGK..",
		".KGGOGGGGGOGGGGK.",
		".KGGOGGGGGOGGGGK.",
		".KGKOGGK.KGGOGKGK",
		".KK.KK.K.K.KK.KK.",
		".................",
	}

	broomFrameDrag1 = []string{
		"....KKK..........",
		"....KCK..........",
		"....KOK..........",
		".....KOK.........",
		".....KOK.........",
		".....KOGK........",
		"......KOK........",
		"......KOK........",
		"......KOGK.......",
		".......KOK.......",
		"......KKJKK......",
		".....KKGGGKK.....",
		"....KKGOGOGKK....",
		"...KKGGGGGGGKK...",
		"..KKJJJJJJJJJKK..",
		"..KKOOOOOOOOOKK..",
		"..KGGGGGGGGGGGK..",
		"...KGGOGGGOGGGGK.",
		"...KGGOGGGOGGGGK.",
		"....KGGOGKOGGGGKK",
		"....KGKOGK.KOGKGK",
		".....KK.KK..KK.KK",
	}

	broomFrameDrag2 = []string{
		"...KKK...........",
		"...KCK...........",
		"....KOK..........",
		"....KOK..........",
		".....KOK.........",
		".....KOGK........",
		"......KOK........",
		"......KOK........",
		".......KOK.......",
		".......KOK.......",
		"......KKJKK......",
		".....KKGGGKK.....",
		"....KKGOGOGKK....",
		"...KKGGGGGGGKK...",
		"..KKJJJJJJJJJKK..",
		"..KKOOOOOOOOOKK..",
		"...KGGGGGGGGGGGK.",
		"...KGGOGGGGOGGGKK",
		"....KGGOGGGOGGGKK",
		".....KGGOGKOGGGKK",
		".....KGKOGK.KOKKK",
		"......KK.KK..KKK.",
	}

	broomFrameFlick = []string{
		".........KKK.....",
		".........KCK.....",
		"........KOK......",
		"........KOK......",
		"........KOK......",
		".......KOGK......",
		".......KOK.......",
		".......KOK.......",
		".......KOK.......",
		".......KOK.......",
		"......KKJKK......",
		".....KKGGGKK.....",
		"....KKGOGOGKK....",
		"...KKGGGGGGGKK...",
		"..KKJJJJJJJJJKK..",
		"..KKOOOOOOOOOKK..",
		".KGGGGGGGGGGGK...",
		"KGGOGGGGGOGGGK...",
		"KGGOGGGGGOGGGK...",
		"KGKOGK.K.KOGKK...",
		"KK.KK.....KKK....",
		".................",
	}

	// Everyday clutter pixel sprites (cache folder, phone backup, mail, zip, disc)
	clutterSprites = [][]string{
		{ // 0: Disc (.dmg)
			".KKK.",
			"KCCCK",
			"KCOGK",
			"KCCCK",
			".KKK.",
		},
		{ // 1: Smartphone backup
			"KKKK",
			"KJJJ",
			"KCJK",
			"KJJK",
			"KOCK",
			"KKKK",
		},
		{ // 2: Zip box
			"KKKKK",
			"KOGOK",
			"KOKOK",
			"KOGOK",
			"KKKKK",
		},
		{ // 3: Photo/Media frame
			"KKKKKK",
			"KCJJGK",
			"KCJJJK",
			"KCKKKK",
			"KKKKKK",
		},
		{ // 4: Mail envelope
			"KKKKKK",
			"KKCCKK",
			"KCKKCK",
			"KCCCCK",
			"KKKKKK",
		},
		{ // 5: Cache folder
			"KKK...",
			"KGGKKK",
			"KGGGGK",
			"KGOOGK",
			"KKKKKK",
		},
	}
)

type pixelSpark struct {
	x, y   float64
	vx, vy float64
	life   int
	color  RGB
}

type tossedClutter struct {
	spriteIdx int
	x, y      float64
	vx, vy    float64
	life      int
}

// BroomAnim manages the pixel-art sweeping simulation across ticks.
type BroomAnim struct {
	Tick    int
	Sparks  []pixelSpark
	Tossed  []tossedClutter
	Cleaned [6]bool
	lastPos int
}

func (ba *BroomAnim) Step(fast bool) {
	step := 1
	if fast {
		step = 2
	}
	ba.Tick += step

	// Update sparks
	alive := ba.Sparks[:0]
	for _, sp := range ba.Sparks {
		sp.x += sp.vx
		sp.y += sp.vy
		sp.vy += 0.18 // gentle gravity
		sp.life--
		if sp.life > 0 {
			alive = append(alive, sp)
		}
	}
	ba.Sparks = alive

	// Update tossed clutter
	tAlive := ba.Tossed[:0]
	for _, tc := range ba.Tossed {
		tc.x += tc.vx
		tc.y += tc.vy
		tc.vy += 0.25
		tc.life--
		if tc.life > 0 {
			tAlive = append(tAlive, tc)
		}
	}
	ba.Tossed = tAlive
}

// Render draws the current animation frame onto a PixelCanvas of size (w × h px).
func (ba *BroomAnim) Render(w, h int, th Theme) *PixelCanvas {
	pc := NewPixelCanvas(w, h)
	pc.Fill(th.StageBg)

	// Subtle background pixel grid dots (every 4px)
	for py := 2; py < h-4; py += 4 {
		for px := 2; px < w-2; px += 4 {
			pc.Plot(px, py, th.StageDot)
		}
	}

	floorY := h - 3
	// Solid floor line + dashed sub-floor
	for px := 2; px < w-2; px++ {
		pc.Plot(px, floorY, th.StageFloor)
		if px%3 != 0 && floorY+1 < h {
			pc.Plot(px, floorY+1, th.StageDot)
		}
	}

	pal := spritePalette(th)

	// Cycle math: 64 ticks total
	//   0..43:  sweep right -> left across floor
	//   44..51: wrist flick & lift at left edge
	//   52..63: graceful arc back to right edge (reset clutter at tick 56)
	const cycleLen = 64
	phase := ba.Tick % cycleLen
	if phase < ba.lastPos {
		ba.Cleaned = [6]bool{}
	}
	ba.lastPos = phase

	leftX := 3
	rightX := w - 20
	if rightX < leftX+6 {
		rightX = leftX + 6
	}

	// Place up to 6 clutter items spaced along the floor
	itemCount := len(clutterSprites)
	itemXs := make([]int, itemCount)
	span := rightX - leftX
	for i := 0; i < itemCount; i++ {
		itemXs[i] = leftX + 2 + (span*(i+1))/(itemCount+1)
	}

	var broomX, broomY int
	var sprite []string
	baseBroomY := floorY - 22

	switch {
	case phase < 44:
		progress := float64(phase) / 43.0
		broomX = rightX - int(progress*float64(rightX-leftX))
		broomY = baseBroomY
		if (phase/4)%2 == 0 {
			sprite = broomFrameDrag1
		} else {
			sprite = broomFrameDrag2
			broomY = baseBroomY + 1 // subtle downward scrub press
		}

		// Trigger clutter toss & sparks when leading bristle edge reaches item!
		leadX := broomX + 2
		sparkColors := []RGB{pal['O'], pal['G'], pal['J']}
		for i := 0; i < itemCount; i++ {
			if !ba.Cleaned[i] && leadX <= itemXs[i]+3 {
				ba.Cleaned[i] = true
				sh := len(clutterSprites[i])
				ba.Tossed = append(ba.Tossed, tossedClutter{
					spriteIdx: i,
					x:         float64(itemXs[i]),
					y:         float64(floorY - sh),
					vx:        -1.15,
					vy:        -1.85,
					life:      8,
				})
				for s := 0; s < 3; s++ {
					ba.Sparks = append(ba.Sparks, pixelSpark{
						x:     float64(itemXs[i] + s),
						y:     float64(floorY - 2),
						vx:    -0.8 - float64(s)*0.35,
						vy:    -1.4 - float64(s%2)*0.6,
						life:  7 + s,
						color: sparkColors[(i+s)%len(sparkColors)],
					})
				}
			}
		}

	case phase < 52:
		// Satisfying upward wrist flick at the left end
		broomX = leftX
		broomY = baseBroomY - 3
		sprite = broomFrameFlick

	default:
		// Smooth airborne arc return from left -> right
		retProg := float64(phase-52) / 11.0
		broomX = leftX + int(retProg*float64(rightX-leftX))
		arcLift := int(5.0 * (1.0 - (2*retProg-1)*(2*retProg-1)))
		broomY = baseBroomY - 1 - arcLift
		sprite = broomFrameRest
		if phase >= 58 {
			ba.Cleaned = [6]bool{}
		}
	}

	// Draw uncleaned floor clutter items
	for i := 0; i < itemCount; i++ {
		if ba.Cleaned[i] {
			continue
		}
		sp := clutterSprites[i]
		pc.DrawSprite(itemXs[i], floorY-len(sp), sp, pal)
	}

	// Draw flying tossed clutter
	for _, tc := range ba.Tossed {
		sp := clutterSprites[tc.spriteIdx]
		pc.DrawSprite(int(tc.x), int(tc.y), sp, pal)
	}

	// Draw dynamic floor contact shadow beneath broom
	shadowW := 11
	if phase >= 44 {
		shadowW = 7
	}
	for sx := broomX + 2; sx < broomX+2+shadowW; sx++ {
		if sx > 2 && sx < w-2 && floorY+1 < h {
			pc.Plot(sx, floorY+1, th.StageFloor)
		}
	}

	// Draw the artisan pixel broom
	if broomY < 0 {
		broomY = 0
	}
	pc.DrawSprite(broomX, broomY, sprite, pal)

	// Draw pixel dust sparks
	for _, sp := range ba.Sparks {
		pc.Plot(int(sp.x), int(sp.y), sp.color)
	}

	return pc
}
