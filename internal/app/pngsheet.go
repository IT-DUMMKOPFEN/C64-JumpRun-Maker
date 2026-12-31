package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
	"c64jumprun/internal/sheet"
)

// --- Import of PNG pictures: sprites ------------------------------------------------------------------
//
// The sprites lie side by side in the picture without gaps: 24 × 21 pixels each, or figures of two
// (48 × 42: on top of each other or side by side) or four. They are put behind the sprites that are
// already there.

var pictureFilter = []Filter{{Name: "Images (*.png, *.bmp, *.gif)", Pattern: "*.png;*.bmp;*.gif"}}

// loadPic asks for a picture and reads it pixel by pixel.
func (a *App) loadPic(title string) *sheet.Pic {
	p, ok := a.host.OpenFile(title, pictureFilter, a.workDir())
	if !ok {
		return nil
	}
	a.rememberDir(p)
	return a.readPic(p)
}

func (a *App) readPic(path string) *sheet.Pic {
	data, err := a.host.ReadFile(path)
	if err == nil {
		img, err2 := decodeImage(data, path)
		if err2 == nil {
			if b := img.Bounds(); b.Dx() > 4096 || b.Dy() > 4096 {
				err2 = fmt.Errorf("%s", T("the picture is too large (at most 4096 × 4096 pixels)"))
			} else {
				return sheet.Load(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), img, a.pal)
			}
		}
		err = err2
	}
	a.host.Info(AppName, T("Cannot read the image:")+"\n"+err.Error())
	return nil
}

type sheetDialog struct {
	src    *sheet.Pic // as loaded
	pic    *sheet.Pic // with the background transparent
	bg     int8       // the colour that is transparent; -1: none
	ask    bool       // the picture has no transparent pixels
	o      sheet.Options
	off    map[int]bool
	use    int // 0 sprites only, 1 player, 2.. enemy types
	figs   []sheet.Figure
	res    *sheet.Result
	n      int // figures that are used
	key    string
	scroll int
	back   *figDialog // opened from the figure editor
}

func (d *sheetDialog) Back() Modal {
	if d.back == nil {
		return nil
	}
	return d.back
}

// gameImportSheet: sprites from a picture.
func (a *App) gameImportSheet() {
	if p := a.loadPic("Picture with sprites"); p != nil {
		a.openSheet(p)
	}
}

func (a *App) openSheet(p *sheet.Pic) {
	d := &sheetDialog{}
	d.set(a, p)
	a.modal = d
}

func (d *sheetDialog) set(a *App, p *sheet.Pic) {
	g := a.ge.p
	d.src, d.bg, d.ask, d.off, d.scroll, d.use = p, -1, !p.Transparent(), map[int]bool{}, 0, 0
	if d.ask {
		d.bg = p.Corner()
	}
	keep := false // the multicolours of sprites that are there already
	for _, s := range g.Sprites {
		keep = keep || s.Multi
	}
	d.o = sheet.Options{Multi: -1, KeepMC: keep}
	d.pic = p.Without(d.bg)
	d.o.Layout = sheet.Detect(d.pic)
	d.key = ""
}

func (d *sheetDialog) Title() string          { return "Import sprites from a picture" }
func (d *sheetDialog) Size(a *App) (int, int) { return min(1060, a.W-20), min(740, a.H-30) }
func (d *sheetDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.apply(a)
	}
}

// tool: the sheet has the rows of the sprite tool, so the movements are known.
func (d *sheetDialog) tool() bool {
	c, r := sheet.Grid(d.pic, d.o.Layout)
	return c == game.SheetCols && r == game.SheetRows
}

func (d *sheetDialog) update(a *App) {
	g := a.ge.p
	d.o.MC1, d.o.MC2 = g.SprMC1&15, g.SprMC2&15
	key := fmt.Sprintf("%p %+v %d %v %d", d.src, d.o, d.bg, d.off, a.palIdx)
	if key == d.key {
		return
	}
	d.key = key
	d.pic = d.src.Without(d.bg)
	d.figs = sheet.Figures(d.pic, d.o, d.off)
	d.res = sheet.Convert(d.pic, d.figs, d.o, sheet.PalDist(a.pal))
	d.n = 0
	for _, f := range d.figs {
		if f.Skip == sheet.Used {
			d.n++
		}
	}
}

// hidden: sprites have pixels in the background colour.
func (d *sheetDialog) hidden(bg uint8) bool {
	for i := range d.res.Sprites {
		s := &d.res.Sprites[i]
		if s.Color&15 == bg || s.Multi && (d.res.MC1&15 == bg || d.res.MC2&15 == bg) {
			return true
		}
	}
	return false
}

func (d *sheetDialog) apply(a *App) {
	d.update(a)
	e := a.ge
	n := len(d.res.Sprites)
	if n == 0 {
		return
	}
	inSpr := a.spr != nil && a.spr.open
	if inSpr {
		a.closeSprites()
	}
	at := len(e.p.Sprites)
	if at+n > sprMax {
		a.host.Info(AppName, fmt.Sprintf(T("There is room for %d sprites, that would be %d."), sprMax, at+n))
		return
	}
	e.push()
	p := e.p
	p.Sprites = append(append([]c64.Sprite(nil), p.Sprites...), d.res.Sprites...)
	if d.res.Multi && !d.o.KeepMC {
		p.SprMC1, p.SprMC2 = d.res.MC1, d.res.MC2
	}
	first := make([]int, len(d.res.First))
	for i, v := range d.res.First {
		if first[i] = v; v >= 0 {
			first[i] += at
		}
	}
	if d.tool() && d.use > 0 {
		if d.use == 1 {
			p.SheetHero(first)
		} else {
			p.SheetEnemy(d.use-2, first)
		}
		e.figure = d.use - 1
	}
	e.sprSel = at
	if d.back != nil {
		d.back.pick = 1 << 30
	}
	e.stripScroll, e.pickScroll = at/9*28, at/2/5*48 // (about where they are; the lists limit it)
	a.closeModal(false)
	if inSpr {
		a.gameEditSprites()
	}
	a.setStatus(fmt.Sprintf(T("%d pictures = %d sprites from %s, from sprite %d on"), d.n, n, d.src.Name, at))
}

func (d *sheetDialog) Draw(a *App, r gfx.Rect) {
	d.update(a)
	u := &a.ui
	m := a.img
	th := a.th
	g := a.ge.p
	// the sheet, in the colours the sprites will have
	rw := 330
	view := gfx.Rect{X: r.X, Y: r.Y, W: r.W - rw - 20, H: r.H - 30}
	hidden := d.hidden(g.BG & 15)
	if hidden {
		m.Fill(view, hiddenBG)
	} else {
		m.Fill(view, a.pal.Colors[g.BG&15])
	}
	fw, fh := sheet.Size(d.o.Layout)
	cols, rows := sheet.Grid(d.pic, d.o.Layout)
	z := clampI((view.W-12)/max(1, cols*fw), 1, 3)
	total := rows * fh * z
	if u.hover(view) && a.in.Wheel != 0 && !u.wheelUsed {
		d.scroll -= a.in.Wheel * 60
		u.wheelUsed = true
	}
	d.scroll = clampI(d.scroll, 0, max(0, total-view.H+8))
	old := m.SetClip(view.Intersect(m.Clip))
	x0, y0 := view.X+4, view.Y+4-d.scroll
	for i := range d.figs {
		f := &d.figs[i]
		fr := gfx.Rect{X: x0 + f.X*z, Y: y0 + f.Y*z, W: fw * z, H: fh * z}
		if fr.Bottom() < view.Y || fr.Y > view.Bottom() {
			continue
		}
		if f.Skip == sheet.Used {
			for k, q := range f.Parts {
				a.drawSheetSprite(&d.res.Sprites[d.res.First[i]+k], d.res, x0+q[0]*z, y0+q[1]*z, z)
			}
			if f.Cut {
				m.FrameA(fr, 0xFF4030, 200)
			} else {
				m.FrameA(fr, 0x40E060, 150)
			}
			for _, q := range f.Parts { // the sprites it is made of
				if len(f.Parts) > 1 {
					m.FrameA(gfx.Rect{X: x0 + q[0]*z, Y: y0 + q[1]*z, W: 24 * z, H: 21 * z}, 0xFFFFFF, 60)
				}
			}
		} else {
			for y := 0; y < fh; y++ {
				for x := 0; x < fw; x++ {
					if c := d.pic.At(f.X+x, f.Y+y); c >= 0 {
						m.FillA(gfx.Rect{X: fr.X + x*z, Y: fr.Y + y*z, W: z, H: z}, a.pal.Colors[c], 70)
					}
				}
			}
			m.FrameA(fr, 0x808080, 90)
		}
		if view.Contains(a.in.MX, a.in.MY) && fr.Contains(a.in.MX, a.in.MY) {
			m.Frame(fr, 0xFFFFFF)
			why := ""
			switch f.Skip {
			case sheet.Used:
				why = fmt.Sprintf(T("%d sprites · click: leave it out"), len(f.Parts))
				if f.Cut {
					why = T("something does not fit into its two sprites") + " · " + why
				}
			case sheet.Empty:
				why = T("empty")
			case sheet.Mirror:
				why = T("left out: the game mirrors the other direction by itself")
			case sheet.Same:
				why = T("left out: the same picture is there already")
			case sheet.Off:
				why = T("left out · click: take it")
			}
			tr.off++
			u.Tip("sh_v", view, fmt.Sprintf("%d/%d: %s", f.Row+1, f.Col+1, why))
			tr.off--
			if a.in.Pressed[0] && (f.Skip == sheet.Used || f.Skip == sheet.Off) {
				d.off[i] = !d.off[i]
				if !d.off[i] {
					delete(d.off, i)
				}
			}
		}
	}
	m.SetClip(old)
	m.Frame(view.Inset(-1), th.Border)
	m.Text(font.UI, r.X, view.Bottom()+8, "Green: is imported. Click a picture to leave it out. Mouse wheel: scroll.", th.TextDim)

	x := r.Right() - rw
	w := rw
	y := r.Y
	tr.off++
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, gfx.Elide(font.UIB, fmt.Sprintf("%s · %d × %d", d.src.Name, d.src.W, d.src.H), w), th.Text)
	tr.off--
	y += 22
	if u.Button("sh_load", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Another picture …") {
		a.later(func() {
			if p := a.loadPic("Picture with sprites"); p != nil {
				d.set(a, p)
			}
		})
	}
	y += 32
	row := func(id string, sel int, labels ...string) int {
		bw := (w - 4*(len(labels)-1)) / len(labels)
		res := -1
		for i, l := range labels {
			if u.ButtonEx(id+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 24}, l, sel == i, true) {
				res = i
			}
		}
		y += 28
		return res
	}
	hdr := func(t string) {
		u.Header(gfx.Rect{X: x, Y: y, W: w, H: 20}, t)
		y += 25
	}
	hdr("A picture of the sheet is")
	lay := d.o.Layout
	if v := row("sh_l", lay-sheet.Single, "1 sprite", "2: over or beside"); v >= 0 {
		lay = sheet.Single + v
	}
	if v := row("sh_m", lay-sheet.Over, "2 high", "2 long", "2 × 2"); v >= 0 {
		lay = sheet.Over + v
	}
	if lay != d.o.Layout {
		d.o.Layout, d.off, d.scroll, d.use = lay, map[int]bool{}, 0, 0
	}
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 16}, fmt.Sprintf(T("%d × %d pixels each · %d columns, %d rows"), fw, fh, cols, rows), th.TextDim)
	y += 22
	hdr("There twice, mirrored: take")
	if v := row("sh_i", d.o.Mirrors, "the 2nd row", "the 1st row", "both"); v >= 0 {
		d.o.Mirrors = v
	}
	y = a.panelText(x, y, w, "Figures must look to the right, the game mirrors them.", true)
	d.o.Doubles = !u.Checkbox("sh_dbl", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Equal pictures only once", !d.o.Doubles)
	y += 26
	hdr("Colours")
	if v := row("sh_c", d.o.Multi+1, "Automatic", "Hires", "Multicolour"); v >= 0 {
		d.o.Multi = v - 1
	}
	if d.res.Multi {
		k := 0
		if d.o.KeepMC {
			k = 1
		}
		if v := row("sh_k", k, "from the picture", "as in the game"); v >= 0 {
			d.o.KeepMC = v == 1
		}
		mx := x
		for i, c := range []uint8{d.res.MC1, d.res.MC2} {
			m.Fill(gfx.Rect{X: mx, Y: y, W: 20, H: 16}, a.pal.Colors[c&15])
			m.Frame(gfx.Rect{X: mx, Y: y, W: 20, H: 16}, th.BtnBorder)
			m.TextL(font.UI, gfx.Rect{X: mx + 26, Y: y, W: 110, H: 16}, fmt.Sprintf("MC%d", i+1), th.Text)
			mx += 70
		}
		y += 20
		if d.o.KeepMC && d.res.Changed {
			y = a.panelText(x, y, w, "All sprites share two colours. Some of the picture are replaced by those of the game.", true)
		} else if !d.o.KeepMC && (d.res.MC1 != g.SprMC1 || d.res.MC2 != g.SprMC2) && len(g.Sprites) > 0 {
			y = a.panelText(x, y, w, "All sprites share these two colours: the ones already there change too.", true)
		}
	}
	if hidden {
		y = a.panelText(x, y, w, fmt.Sprintf(T("Parts of the figures have the background colour of the game (%s): they are not seen there."), T(c64.ColorNames[g.BG&15])), true)
	}
	if d.ask {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, "Transparent colour", th.Text)
		y += 20
		a.toolColorChoice("sh_bg", x, y, w, int(d.bg), "None", func(c int) { d.bg = int8(c) })
		y += 28
	}
	y += 4
	hdr("Use them for")
	if d.tool() {
		if v := row("sh_u", d.use, "only sprites", "Player"); v >= 0 {
			d.use = v
		}
		if v := row("sh_e", d.use-2, "Enemy 1", "2", "3", "4", "5"); v >= 0 {
			d.use = v + 2
		}
		if d.use == 1 {
			y = a.panelText(x, y, w, "The movements of the sheet are known: standing, running, shooting, ducking, crawling, jumping, falling and climbing get their pictures.", true)
		} else if d.use > 1 {
			y = a.panelText(x, y, w, "The enemy gets the running pictures.", true)
		}
	} else {
		y = a.panelText(x, y, w, "Afterwards give them to the poses under “Player, enemies, shots”.", true)
	}
	by := r.Bottom() - 30
	at := len(g.Sprites)
	n := len(d.res.Sprites)
	if y+20 < by {
		m.TextL(font.UIB, gfx.Rect{X: x, Y: by - 26, W: w, H: 20}, fmt.Sprintf(T("%d pictures = %d sprites, from sprite %d on"), d.n, n, at), th.Text)
	}
	if u.Button("sh_no", gfx.Rect{X: r.Right() - 250, Y: by, W: 120, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("sh_ok", gfx.Rect{X: r.Right() - 120, Y: by, W: 120, H: 28}, "Import", true, n > 0) && n > 0 {
		d.apply(a)
	}
}

func (a *App) drawSheetSprite(s *c64.Sprite, res *sheet.Result, x, y, z int) {
	a.drawSpriteMC(s, res.MC1, res.MC2, x, y, z)
}
