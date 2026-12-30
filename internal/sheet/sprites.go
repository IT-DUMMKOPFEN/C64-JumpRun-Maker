package sheet

import "c64jumprun/internal/c64"

// The figures of a sheet.
const (
	Auto    = 0
	Single  = 1 // 24 × 21: one sprite
	Double  = 2 // 48 × 42: two sprites, on top of each other or side by side, whichever fits
	Over    = 3 // 24 × 42: two on top of each other
	Beside  = 4 // 48 × 21: two side by side
	Four    = 5 // 48 × 42: all four sprites
	Layouts = 6
)

// Size: of a figure in pixels.
func Size(layout int) (w, h int) {
	switch layout {
	case Double, Four:
		return 48, 42
	case Over:
		return 24, 42
	case Beside:
		return 48, 21
	}
	return 24, 21
}

// Pictures that are there twice, looking to the left and to the right.
const (
	KeepSecond = 0 // take the second of two mirrored rows
	KeepFirst  = 1
	KeepAll    = 2
)

// Why a figure is not imported.
const (
	Used   = 0
	Empty  = 1
	Mirror = 2 // the same as Ref, mirrored
	Same   = 3 // the same as Ref
	Off    = 4 // switched off by hand
)

// Figure: one picture of the sheet.
type Figure struct {
	Col, Row int
	X, Y     int // in the picture
	Skip     int
	Ref      int      // the figure it is the same as
	Parts    [][2]int // place of its sprites in the picture
	Pair     uint8    // c64.PairNone …
	OffX     int8
	Cut      bool // something does not fit into its sprites
}

// Options of an import of sprites.
type Options struct {
	Layout   int
	Mirrors  int
	Doubles  bool // equal pictures again and again
	Multi    int  // -1: find out, 0 hires, 1 multicolour
	KeepMC   bool // the multicolours are given
	MC1, MC2 uint8
}

// Detect: the layout that fits a picture.
func Detect(p *Pic) int {
	if p.W%48 != 0 || p.H < 42 {
		if p.W%48 == 0 && p.W > 0 && crossing(p, 48, 21, 24, 0) {
			return Beside
		}
		return Single
	}
	if p.H%42 <= 2 && crossing(p, 48, 42, 24, 0) && crossing(p, 48, 42, 0, 21) {
		for y := 0; y+42 <= p.H; y += 42 { // more than two sprites needed?
			for x := 0; x+48 <= p.W; x += 48 {
				if x0, y0, x1, y1, ok := p.box(x, y, 48, 42); ok && x1-x0 > 24 && y0 < 21 && y1 > 21 {
					return Four
				}
			}
		}
		return Double
	}
	return Single
}

// crossing: many of the figures of w × h go over their middle.
func crossing(p *Pic, w, h, sx, sy int) bool {
	n, all := 0, 0
	for y := 0; y+h <= p.H; y += h {
		for x := 0; x+w <= p.W; x += w {
			if _, _, _, _, ok := p.box(x, y, w, h); !ok {
				continue
			}
			all++
			hit := false
			if sx > 0 {
				for yy := y; yy < y+h && !hit; yy++ {
					hit = p.At(x+sx-1, yy) != None && p.At(x+sx, yy) != None
				}
			} else {
				for xx := x; xx < x+w && !hit; xx++ {
					hit = p.At(xx, y+sy-1) != None && p.At(xx, y+sy) != None
				}
			}
			if hit {
				n++
			}
		}
	}
	return all > 0 && n*2 > all
}

// box: the part of a rectangle that is not transparent (x1, y1 behind it).
func (p *Pic) box(x, y, w, h int) (x0, y0, x1, y1 int, ok bool) {
	x0, y0 = w, h
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			if p.At(x+xx, y+yy) != None {
				x0, y0, x1, y1, ok = min(x0, xx), min(y0, yy), max(x1, xx+1), max(y1, yy+1), true
			}
		}
	}
	return
}

func (p *Pic) same(ax, ay, bx, by, w, h int, mirror bool) bool {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			xx := x
			if mirror {
				xx = w - 1 - x
			}
			if p.At(ax+x, ay+y) != p.At(bx+xx, by+y) {
				return false
			}
		}
	}
	return true
}

// Grid: columns and rows of figures (what is left at the right and below is not used).
func Grid(p *Pic, layout int) (cols, rows int) {
	w, h := Size(layout)
	return p.W / w, p.H / h
}

// Figures finds the figures of a sheet and what sprites they need. off: switched off by hand.
func Figures(p *Pic, o Options, off map[int]bool) []Figure {
	w, h := Size(o.Layout)
	cols, rows := Grid(p, o.Layout)
	fs := make([]Figure, 0, cols*rows)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			f := Figure{Col: c, Row: r, X: c * w, Y: r * h, Ref: -1}
			if _, _, _, _, ok := p.box(f.X, f.Y, w, h); !ok {
				f.Skip = Empty
			}
			fs = append(fs, f)
		}
	}
	if o.Mirrors != KeepAll {
		for r := 0; r+1 < rows; r++ {
			mir, eq, n := true, true, 0
			for c := 0; c < cols && mir; c++ {
				a, b := &fs[r*cols+c], &fs[(r+1)*cols+c]
				mir = p.same(a.X, a.Y, b.X, b.Y, w, h, true)
				eq = eq && p.same(a.X, a.Y, b.X, b.Y, w, h, false)
				if a.Skip != Empty {
					n++
				}
			}
			if !mir || eq || n == 0 {
				continue
			}
			from, to := r, r+1
			if o.Mirrors == KeepFirst {
				from, to = r+1, r
			}
			for c := 0; c < cols; c++ {
				if f := &fs[from*cols+c]; f.Skip == Used {
					f.Skip, f.Ref = Mirror, to*cols+c
				}
			}
			r++
		}
	}
	if !o.Doubles {
		for i := range fs {
			for j := 0; j < i && fs[i].Skip == Used; j++ {
				if fs[j].Skip == Used && p.same(fs[j].X, fs[j].Y, fs[i].X, fs[i].Y, w, h, false) {
					fs[i].Skip, fs[i].Ref = Same, j
				}
			}
		}
	}
	for i := range fs {
		if off[i] && fs[i].Skip == Used {
			fs[i].Skip = Off
		}
	}
	for r := 0; r < rows; r++ {
		p.parts(fs[r*cols:(r+1)*cols], o.Layout)
	}
	return fs
}

// parts: the sprites of the figures of one row.
func (p *Pic) parts(fs []Figure, layout int) {
	// the pictures of a row keep their place to each other: one window for all, when it fits
	u0, u1 := 48, 0
	for i := range fs {
		x0, y0, x1, _, ok := p.box(fs[i].X, fs[i].Y, 48, 42)
		if layout == Double && ok && y0 < 21 {
			u0, u1 = min(u0, x0), max(u1, x1)
		}
	}
	for i := range fs {
		f := &fs[i]
		x, y := f.X, f.Y
		switch layout {
		case Single:
			f.Parts = [][2]int{{x, y}}
		case Over:
			f.Parts, f.Pair = [][2]int{{x, y}, {x, y + 21}}, c64.PairOver
		case Beside:
			f.Parts, f.Pair = [][2]int{{x, y}, {x + 24, y}}, c64.PairBeside
		case Four:
			f.Parts = [][2]int{{x, y}, {x + 24, y}, {x, y + 21}, {x + 24, y + 21}}
		case Double:
			x0, y0, x1, _, ok := p.box(x, y, 48, 42)
			if !ok {
				continue
			}
			if y0 >= 21 && x1-x0 > 24 {
				f.Parts, f.Pair = [][2]int{{x, y + 21}, {x + 24, y + 21}}, c64.PairBeside
				continue
			}
			f.Cut = x1-x0 > 24
			if y0 < 21 && u1-u0 <= 24 {
				x0, x1 = u0, u1
			}
			s := window(x0, x1)
			f.OffX = int8(s - 12)
			if y0 >= 21 { // one sprite is enough
				f.Parts = [][2]int{{x + s, y + 21}}
				continue
			}
			f.Parts, f.Pair = [][2]int{{x + s, y}, {x + s, y + 21}}, c64.PairOver
		}
	}
}

// window: where the 24 pixels of a sprite begin that show x0 … x1 of 48, near the middle, even.
func window(x0, x1 int) int {
	lo, hi := max(0, x1-24), min(24, x0)
	if lo > hi { // too wide: the middle of it
		return min(24, max(0, (x0+x1)/2-12)) &^ 1
	}
	s := min(hi, max(lo, 12))
	if s&1 == 1 {
		if s-1 >= lo {
			s--
		} else {
			s++
		}
	}
	return min(24, s)
}

// Result of an import.
type Result struct {
	Sprites  []c64.Sprite
	First    []int // per figure: its first sprite (also of figures that are the same as another), -1
	Multi    bool
	MC1, MC2 uint8
	Colors   int  // colours in the pictures used
	Changed  bool // some colours had to be replaced
}

// Convert makes the sprites of the figures that are used.
func Convert(p *Pic, fs []Figure, o Options, dist Dist) *Result {
	res := &Result{MC1: o.MC1, MC2: o.MC2}
	var n [16]int
	pairs := true
	for i := range fs {
		if fs[i].Skip != Used {
			continue
		}
		for _, q := range fs[i].Parts {
			for y := 0; y < 21; y++ {
				for x := 0; x < 24; x++ {
					c := p.At(q[0]+x, q[1]+y)
					if c >= 0 {
						n[c]++
					}
					if x&1 == 0 && p.At(q[0]+x+1, q[1]+y) != c {
						pairs = false
					}
				}
			}
		}
	}
	var cols []int
	for c := range n {
		if n[c] > 0 {
			cols = append(cols, c)
		}
	}
	for i := range cols { // the most used first
		for j := i; j > 0 && n[cols[j]] > n[cols[j-1]]; j-- {
			cols[j], cols[j-1] = cols[j-1], cols[j]
		}
	}
	res.Colors = len(cols)
	res.Multi = pairs && len(cols) > 1
	if o.Multi >= 0 {
		res.Multi = o.Multi == 1
	}
	// the slot (1 own colour, 2 and 3 multicolours) of every colour of the picture
	var slot [16]int
	own := -1
	if res.Multi {
		if !o.KeepMC && len(cols) > 0 {
			res.MC1, res.MC2 = uint8(cols[0]), uint8(cols[min(1, len(cols)-1)])
			if len(cols) == 1 { // (one colour is the own one)
				res.MC1, res.MC2 = o.MC1, o.MC2
			}
		}
		slot, own = slots(cols, n, int(res.MC1), int(res.MC2), dist)
	}
	res.First = make([]int, len(fs))
	for i := range fs {
		res.First[i] = -1
		f := &fs[i]
		if f.Skip != Used {
			continue
		}
		res.First[i] = len(res.Sprites)
		col := own
		sl := slot
		if col < 0 { // the most used colour that is not a multicolour
			var fn [16]int
			for _, q := range f.Parts {
				for y := 0; y < 21; y++ {
					for x := 0; x < 24; x++ {
						if c := p.At(q[0]+x, q[1]+y); c >= 0 && (!res.Multi || c != int8(res.MC1) && c != int8(res.MC2)) {
							fn[c]++
						}
					}
				}
			}
			col = 1
			for c := range fn {
				if fn[c] > fn[col] {
					col = c
				}
			}
			for c := range sl {
				sl[c] = 1
				if res.Multi {
					d := dist(c, col)
					if e := dist(c, int(res.MC1)); e < d {
						d, sl[c] = e, 2
					}
					if dist(c, int(res.MC2)) < d {
						sl[c] = 3
					}
				}
			}
		}
		for k, q := range f.Parts {
			s := c64.Sprite{Multi: res.Multi, Color: uint8(col)}
			if k == 0 {
				s.Pair, s.OffX = f.Pair, f.OffX
			}
			for y := 0; y < 21; y++ {
				for x := 0; x < s.PixelW(); x++ {
					xx := x
					if s.Multi {
						xx = 2 * x
					}
					c := p.At(q[0]+xx, q[1]+y)
					if c < 0 && s.Multi {
						c = p.At(q[0]+xx+1, q[1]+y)
					}
					if c < 0 {
						continue
					}
					v := sl[c]
					if have := []int{0, col, int(res.MC1), int(res.MC2)}[v]; have != int(c) {
						res.Changed = true
					}
					s.Set(x, y, v)
				}
			}
			res.Sprites = append(res.Sprites, s)
		}
	}
	for i := range fs {
		if (fs[i].Skip == Same || fs[i].Skip == Mirror) && fs[i].Ref >= 0 {
			r := fs[i].Ref
			if fs[r].Skip == Same {
				r = fs[r].Ref
			}
			res.First[i] = res.First[r]
		}
	}
	return res
}

// slots: up to three colours get a slot each, the one that fits a multicolour worst becomes the own
// colour of the sprites; own -1: there are more colours.
func slots(cols []int, n [16]int, mc1, mc2 int, dist Dist) (slot [16]int, own int) {
	if len(cols) == 0 || len(cols) > 3 {
		return slot, -1
	}
	best := -1
	for _, pm := range [][3]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {3, 1, 2}, {2, 3, 1}, {3, 2, 1}} {
		sum, ow := 0, -1
		for i, c := range cols {
			switch pm[i] {
			case 1:
				ow = c
			case 2:
				sum += n[c] * dist(c, mc1)
			case 3:
				sum += n[c] * dist(c, mc2)
			}
		}
		if best < 0 || sum < best {
			best = sum
			if ow < 0 {
				ow = cols[0]
			}
			own = ow
			for i, c := range cols {
				slot[c] = pm[i]
			}
		}
	}
	return slot, own
}
