package app

import (
	"fmt"
	"strings"

	"c64jumprun/internal/charmap"
	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
	"c64jumprun/internal/sheet"
)

// --- Import of PNG pictures: characters ---------------------------------------------------------------
//
// The picture is cut into 8 × 8 pixels. Characters that are already there are used again, the others
// come behind the last one. Several pictures can be imported together: then the two multicolours of
// the set are chosen for all of them.

type tileDialog struct {
	pics   []*sheet.Pic
	frames []int // pictures of an animation side by side in it
	keep   bool  // the multicolours of the set stay
	ask    bool  // a hires game, and the pictures have more colours
	toMC   bool  // … it becomes multicolour
	stamp  bool
	block  bool
	out    [][]sheet.Char
	mc1    uint8
	mc2    uint8
	plan   *tilePlan
	key    string
	scroll int
}

// tilePlan: the character of every cell, and what is new.
type tilePlan struct {
	ids   [][]uint16
	fresh map[uint16]sheet.Char
	old   int // cells whose character was there
	miss  int // characters without room
}

// charTarget: the map the characters go into (the one of the map editor when it is open).
func (a *App) charTarget() *charmap.Project {
	if a.mp != nil && a.mp.open {
		return a.mp.p
	}
	return a.ge.p.Map
}

// gameImportChars: characters from a picture.
func (a *App) gameImportChars() {
	if p := a.loadPic("Picture with characters (8 × 8 pixels)"); p != nil {
		a.openTiles(p)
	}
}

func (a *App) openTiles(p *sheet.Pic) {
	d := &tileDialog{stamp: true}
	d.keep = a.hasGraphics(true)
	d.toMC = !a.hasGraphics(false)
	d.add(a, p)
	a.modal = d
}

// hasGraphics: graphics (mc: in multicolour) are used on the map already.
func (a *App) hasGraphics(mc bool) bool {
	m := a.charTarget()
	for _, c := range m.Map {
		if int(c) >= charmap.FontChars && int(c) < m.N() && m.Chars[c] != [8]byte{} && (!mc || m.IsMC(c)) {
			return true
		}
	}
	return false
}

func (d *tileDialog) add(a *App, p *sheet.Pic) {
	if w, h := sheet.Cells(p); w < 1 || h < 1 {
		a.host.Info(AppName, T("The picture is smaller than a character (8 × 8 pixels)."))
		return
	}
	d.pics = append(d.pics, p)
	d.frames = append(d.frames, sheet.Phases(p))
	d.key = ""
	d.ask = !a.charTarget().Multi && sheet.Colourful(d.pics, a.ge.p.BG&15)
	d.block = d.blocksOK(a)
}

// multi: the characters are for a multicolour set.
func (d *tileDialog) multi(a *App) bool { return a.charTarget().Multi || d.ask && d.toMC }

func (d *tileDialog) Title() string          { return "Import characters from pictures" }
func (d *tileDialog) Size(a *App) (int, int) { return min(1000, a.W-20), min(680, a.H-30) }
func (d *tileDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.apply(a)
	}
}

// blockSize: of picture i in characters.
func (d *tileDialog) blockSize(i int) (int, int) {
	w, h := sheet.Cells(d.pics[i])
	return w / d.frames[i], h
}

// blockDim: the size of the blocks: the one of the game, or that of the smallest picture when there
// are no blocks yet.
func (d *tileDialog) blockDim(a *App) (w, h int) {
	m := a.charTarget()
	if len(m.Tiles) > 0 {
		return m.TileW, m.TileH
	}
	for i := range d.pics {
		bw, bh := d.blockSize(i)
		if i == 0 {
			w, h = bw, bh
		}
		w, h = min(w, bw), min(h, bh)
	}
	return w, h
}

// blocksOK: the pictures can become blocks: each is as large as a block or some of them.
func (d *tileDialog) blocksOK(a *App) bool {
	if len(d.pics) == 0 {
		return false
	}
	w, h := d.blockDim(a)
	if w > charmap.MaxTileDim || h > charmap.MaxTileDim || w*h < 2 {
		return false
	}
	for i := range d.pics {
		if bw, bh := d.blockSize(i); bw%w != 0 || bh%h != 0 {
			return false
		}
	}
	return true
}

func (d *tileDialog) update(a *App) {
	m := a.charTarget()
	key := fmt.Sprintf("%d %v %v %d %d %d %d", len(d.pics), d.keep, d.multi(a), a.ge.p.BG, m.MC1, m.MC2, a.palIdx)
	if key == d.key {
		return
	}
	d.key = key
	o := sheet.CharOptions{Multi: d.multi(a), BG: a.ge.p.BG & 15, KeepMC: d.keep, MC1: m.MC1 & 15, MC2: m.MC2 & 15}
	d.out, d.mc1, d.mc2 = sheet.Chars(d.pics, o, sheet.PalDist(a.pal))
	d.plan = planChars(a.ge.p, m, d.out)
}

// planChars finds a character for every cell.
func planChars(g *game.Project, m *charmap.Project, out [][]sheet.Char) *tilePlan {
	p := &tilePlan{fresh: map[uint16]sheet.Char{}}
	used := make([]bool, charmap.SetChars)
	mark := func(c int) {
		if c >= 0 && c < len(used) {
			used[c] = true
		}
	}
	for _, c := range m.Map {
		mark(int(c))
	}
	for k := range m.Tiles {
		for n := 0; n < m.Phases(k); n++ {
			for _, c := range m.Phase(k, n).Cells {
				mark(int(c))
			}
		}
	}
	for _, an := range m.Anims {
		for i := 0; i < int(an.Count); i++ {
			mark(int(an.Base) + i)
		}
	}
	for _, c := range []byte{g.EnergyChar, g.LifeChar, g.DoorChar} {
		mark(int(c))
	}
	for _, ac := range g.Actions {
		if ac.Change {
			mark(int(ac.After))
		}
	}
	mark(int(m.Empty))
	n := min(m.N(), charmap.SetChars)
	have := map[sheet.Char]uint16{}
	last := charmap.FontChars - 1
	blank := uint16(32)
	for c := n - 1; c >= charmap.FontChars; c-- {
		if m.Chars[c] != [8]byte{} {
			last = max(last, c)
			used[c] = true
			have[sheet.Char{Glyph: m.Chars[c], Color: m.Colors[c] & 15}] = uint16(c)
		}
	}
	if int(m.Empty) < n && m.Chars[m.Empty] == [8]byte{} {
		blank = m.Empty
	}
	var free []uint16
	for c := last + 1; c < n; c++ {
		if !used[c] {
			free = append(free, uint16(c))
		}
	}
	for c := charmap.FontChars; c <= last; c++ {
		if !used[c] {
			free = append(free, uint16(c))
		}
	}
	for _, l := range out {
		ids := make([]uint16, len(l))
		for i, ch := range l {
			if ch.Glyph == [8]byte{} {
				ids[i] = blank
				continue
			}
			c, ok := have[ch]
			if !ok {
				if len(free) == 0 {
					p.miss++
					ids[i] = blank
					continue
				}
				c, free = free[0], free[1:]
				have[ch] = c
				p.fresh[c] = ch
			} else if _, isNew := p.fresh[c]; !isNew {
				p.old++
			}
			ids[i] = c
		}
		p.ids = append(p.ids, ids)
	}
	return p
}

func (d *tileDialog) apply(a *App) {
	if len(d.pics) == 0 {
		return
	}
	d.update(a)
	if d.stamp && !(a.mp != nil && a.mp.open) {
		a.gameEditMap()
	}
	inMap := a.mp != nil && a.mp.open
	if inMap {
		a.mp.push()
	} else {
		a.ge.push()
	}
	m := a.charTarget()
	if d.multi(a) && !m.Multi { // the game becomes multicolour
		game.FitMap(m, true, m.MC1, m.MC2, 0, 0)
		if inMap {
			a.mp.mc = true
		}
	}
	lo := uint16(0)
	for c, ch := range d.plan.fresh {
		m.Chars[c], m.Colors[c] = ch.Glyph, ch.Color
		m.SetProp(c, 0)
		if lo == 0 || c < lo {
			lo = c
		}
	}
	if m.Multi && !d.keep {
		m.MC1, m.MC2 = d.mc1, d.mc2
	}
	if d.block && d.blocksOK(a) {
		tw, thh := d.blockDim(a)
		if len(m.Tiles) == 0 {
			m.SetTileSize(tw, thh)
		}
		for i, p := range d.pics {
			w, _ := sheet.Cells(p)
			bw, bh := d.blockSize(i)
			for part := 0; part < bw/tw*(bh/thh); part++ { // a larger picture is some blocks
				px, py := part%(bw/tw)*tw, part/(bw/tw)*thh
				cells := func(n int) []uint16 {
					var l []uint16
					for y := 0; y < thh; y++ {
						o := (py+y)*w + n*bw + px
						l = append(l, d.plan.ids[i][o:o+tw]...)
					}
					return l
				}
				name := blockName(p.Name)
				if bw > tw || bh > thh {
					name += " " + itoa(part+1)
				}
				k := m.AddTile(cells(0))
				m.SetTileInfo(k, name, 0)
				if n := d.frames[i]; n > 1 {
					m.SetPhases(k, n)
					for f := 0; f < n; f++ {
						for j, c := range cells(f) {
							m.SetPhaseCell(k, f, j, c, charmap.NoColor)
						}
					}
				}
				if inMap && part == 0 {
					a.mp.block = k
				}
			}
		}
	}
	if inMap {
		if lo > 0 {
			a.mp.setChar(int(lo))
		}
		if d.stamp {
			i := len(d.pics) - 1
			w, _ := sheet.Cells(d.pics[i])
			bw, bh := d.blockSize(i)
			c := &mapClip{w: bw, h: bh}
			for y := 0; y < bh; y++ {
				for x := 0; x < bw; x++ {
					c.cells = append(c.cells, d.plan.ids[i][y*w+x])
					c.own = append(c.own, charmap.NoColor)
				}
			}
			a.mp.clip, a.mp.pasting = c, true
		}
	}
	a.closeModal(false)
	s := fmt.Sprintf(T("%d new characters, from character %d on"), len(d.plan.fresh), lo)
	if len(d.plan.fresh) == 0 {
		s = T("All these characters were there already")
	}
	if inMap && d.stamp {
		s += " · " + T("click on the map to stamp the picture")
	}
	a.setStatus(s)
}

// blockName: the first word of a file name.
func blockName(s string) string {
	if i := strings.IndexAny(s, "_- ."); i > 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 16 {
		s = string(r[:16])
	}
	return s
}

func (d *tileDialog) Draw(a *App, r gfx.Rect) {
	d.update(a)
	u := &a.ui
	m := a.img
	th := a.th
	set := a.charTarget()
	rw := 320
	view := gfx.Rect{X: r.X, Y: r.Y, W: r.W - rw - 20, H: r.H}
	m.Fill(view, th.PanelAlt)
	if u.hover(view) && a.in.Wheel != 0 && !u.wheelUsed {
		d.scroll = max(0, d.scroll-a.in.Wheel*60)
		u.wheelUsed = true
	}
	old := m.SetClip(view.Intersect(m.Clip))
	y := view.Y + 8 - d.scroll
	del := -1
	for i, p := range d.pics {
		w, h := sheet.Cells(p)
		z := clampI((view.W-40)/2/(w*8), 1, 4)
		if w*8*2+40 > view.W { // one below the other
			z = 1
		}
		m.TextL(font.UIB, gfx.Rect{X: view.X + 10, Y: y, W: view.W - 50, H: 20}, fmt.Sprintf(T("%s · %d × %d characters"), p.Name, w, h), th.Text)
		if len(d.pics) > 1 && u.Button("tl_del"+itoa(i), gfx.Rect{X: view.Right() - 34, Y: y, W: 24, H: 20}, "×") {
			del = i
		}
		y += 24
		pw, ph := w*8*z, h*8*z
		ax, bx, by := view.X+10, view.X+30+pw, y
		if bx+pw > view.Right() {
			bx, by = ax, y+ph+8
		}
		bg := a.pal.Colors[a.ge.p.BG&15]
		m.Fill(gfx.Rect{X: ax, Y: y, W: pw, H: ph}, bg)
		m.Fill(gfx.Rect{X: bx, Y: by, W: pw, H: ph}, bg)
		for yy := 0; yy < h*8; yy++ {
			for xx := 0; xx < w*8; xx++ {
				if c := p.At(xx, yy); c >= 0 {
					m.Fill(gfx.Rect{X: ax + xx*z, Y: y + yy*z, W: z, H: z}, a.pal.Colors[c])
				}
				ch := &d.out[i][yy/8*w+xx/8]
				if c := d.charPixel(a, ch, d.multi(a), xx%8, yy%8); c >= 0 {
					m.Fill(gfx.Rect{X: bx + xx*z, Y: by + yy*z, W: z, H: z}, a.pal.Colors[c])
				}
			}
		}
		if n := d.frames[i]; n > 1 {
			for f := 0; f < n; f++ {
				dashedFrame(m, gfx.Rect{X: bx + f*pw/n, Y: by, W: pw / n, H: ph}, 0xFFFFFF, 0, 0)
			}
		}
		y = by + ph + 6
		m.Text(font.UI, ax, y, "Picture", th.TextDim)
		if bx > ax {
			m.Text(font.UI, bx, y, "as characters", th.TextDim)
		}
		y += 20
		m.TextL(font.UI, gfx.Rect{X: ax, Y: y, W: 210, H: 22}, "Pictures of an animation in it", th.Text)
		if n := u.Spinner("tl_f"+itoa(i), gfx.Rect{X: ax + 214, Y: y, W: 90, H: 22}, d.frames[i], 1, 8, 1, ""); n != d.frames[i] {
			step := 1
			if n < d.frames[i] {
				step = -1
			}
			for n > 1 && n <= 8 && w%n != 0 {
				n += step
			}
			if n >= 1 && n <= 8 && w%n == 0 {
				d.frames[i] = n
				d.block = d.block && d.blocksOK(a)
			}
		}
		y += 36
	}
	d.scroll = clampI(d.scroll, 0, max(0, y+d.scroll-view.Y-view.H))
	m.SetClip(old)
	m.Frame(view.Inset(-1), th.Border)
	if del >= 0 {
		d.pics = append(d.pics[:del:del], d.pics[del+1:]...)
		d.frames = append(d.frames[:del:del], d.frames[del+1:]...)
		d.key = ""
		d.update(a)
	}

	x, w := r.Right()-rw, rw
	y = r.Y
	hdr := func(t string) {
		u.Header(gfx.Rect{X: x, Y: y, W: w, H: 20}, t)
		y += 26
	}
	hdr("Pictures")
	y = a.panelText(x, y, w, "Cut into 8 × 8 pixels. What is left over at the right and below is not used (a line with the palette, for example).", true)
	if u.Button("tl_add", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Add another picture …") {
		a.later(func() {
			if p := a.loadPic("Picture with characters (8 × 8 pixels)"); p != nil {
				d.add(a, p)
			}
		})
	}
	y += 34
	hdr("Colours")
	if d.ask {
		v := u.Checkbox("tl_mc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Switch the game to multicolour", d.toMC)
		if v != d.toMC {
			d.toMC = v
			d.update(a)
		}
		y = a.panelText(x, y+24, w, "This game is hires: two colours per character. The pictures have more.", true)
		if d.toMC && a.hasGraphics(false) {
			y = a.panelText(x, y, w, "The graphics already there keep only the colours 0–7.", false)
		}
	}
	if d.multi(a) {
		for i, l := range []string{"from the pictures", "as in the game"} {
			bw := (w - 4) / 2
			if u.ButtonEx("tl_k"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 24}, l, d.keep == (i == 1), true) {
				d.keep = i == 1
			}
		}
		y += 30
		mx := x
		for i, c := range []uint8{d.mc1, d.mc2} {
			m.Fill(gfx.Rect{X: mx, Y: y, W: 20, H: 16}, a.pal.Colors[c&15])
			m.Frame(gfx.Rect{X: mx, Y: y, W: 20, H: 16}, th.BtnBorder)
			m.TextL(font.UI, gfx.Rect{X: mx + 26, Y: y, W: 40, H: 16}, fmt.Sprintf("MC%d", i+1), th.Text)
			mx += 70
		}
		y += 22
		y = a.panelText(x, y, w, "All characters share the background and two multicolours; each has one more colour of the first eight.", true)
		if !d.keep && (d.mc1 != set.MC1 || d.mc2 != set.MC2) && a.hasGraphics(true) {
			y = a.panelText(x, y, w, "The characters already there change their colours too!", false)
		}
	} else {
		y = a.panelText(x, y, w, "Hires: every character has the background and one colour.", true)
	}
	y += 6
	hdr("Afterwards")
	d.stamp = u.Checkbox("tl_stamp", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Stamp the picture onto the map", d.stamp)
	y += 24
	if d.blocksOK(a) {
		d.block = u.Checkbox("tl_block", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Make a block of every picture", d.block)
		y += 24
	} else {
		d.block = false
		y = a.panelText(x, y, w, "No block: all blocks of a game have the same size, these pictures have another one.", true)
	}
	by := r.Bottom() - 30
	s := fmt.Sprintf(T("%d new characters, %d cells use characters that are there"), len(d.plan.fresh), d.plan.old)
	for _, ln := range wrapText(font.UIB, s, w) {
		m.Text(font.UIB, x, y+8, ln, th.Text)
		y += 18
	}
	if d.plan.miss > 0 {
		for _, ln := range wrapText(font.UI, fmt.Sprintf(T("The set is full: %d characters find no room."), d.plan.miss), w) {
			m.Text(font.UI, x, y+10, ln, 0xE04040)
			y += 18
		}
	}
	if u.Button("tl_no", gfx.Rect{X: r.Right() - 250, Y: by, W: 120, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("tl_ok", gfx.Rect{X: r.Right() - 120, Y: by, W: 120, H: 28}, "Import", true, len(d.pics) > 0) && len(d.pics) > 0 {
		d.apply(a)
	}
}

// charPixel: the colour of a pixel of a new character (-1: background).
func (d *tileDialog) charPixel(a *App, ch *sheet.Char, multi bool, x, y int) int {
	b := ch.Glyph[y]
	if multi && ch.Color&8 != 0 {
		switch b >> (6 - x&6) & 3 {
		case 1:
			return int(d.mc1)
		case 2:
			return int(d.mc2)
		case 3:
			return int(ch.Color & 7)
		}
		return -1
	}
	if b&(0x80>>x) != 0 {
		return int(ch.Color & 15)
	}
	return -1
}
