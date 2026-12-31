package app

import (
	"fmt"
	"strings"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
)

// --- The figure editor: all figures of the game with the sprites of their movements -----------------
//
// On the left the figures, in the middle a row for every movement with its pictures and how it looks
// in motion, on the right all sprites. A place is chosen, then every click on a sprite fills it and
// goes on to the next place; sprites can also be dragged onto a place.

var figureNames = []string{"Player", "Enemy 1", "Enemy 2", "Enemy 3", "Enemy 4", "Enemy 5", "Shot", "Enemy shot", "Grenade", "Explosion"}

type figDialog struct {
	row, slot int // the place chosen
	drag      int // the sprite dragged (-1: none)
	dragX     int // where it was taken
	dragY     int //
	scroll    [10]int
	pick      int  // scroll position of the sprites
	unused    bool // show only sprites no figure has
	rows      []figRow
	start     int64
}

// figRow: a movement (or direction).
type figRow struct {
	label, hint string
	slots       []figSlot
	w, h        int // room of its places in pixels of the screen
	pose, dir   int // for the preview; -1: none
	last        int // the number of its pictures
}

// figSlot: a place for a sprite.
type figSlot struct {
	x, y, w, h int // in the row
	v          int
	set        func(v int)
}

// openFigures shows the figure editor.
func (a *App) openFigures() {
	if a.figs == nil {
		a.figs = &figDialog{}
	}
	a.figs.drag, a.figs.start = -1, a.now
	a.ge.nameFor = -1
	a.modal = a.figs
}

func (d *figDialog) Title() string          { return "Figure editor: the sprites of all movements" }
func (d *figDialog) Size(a *App) (int, int) { return min(1500, a.W-16), a.H - 16 }
func (d *figDialog) Cancel(a *App)          { a.ge.nameTF.focus = false }

func (d *figDialog) Key(a *App, k KeyEvent) {
	e := a.ge
	if tf := e.nameTF; tf.focus {
		if k.Key == KeyEnter {
			tf.focus = false
			return
		}
		tf.Key(k)
		return
	}
	switch {
	case k.Mods.Ctrl && k.Key == 'Z' && !k.Mods.Shift:
		e.doUndo()
	case k.Mods.Ctrl && (k.Key == 'Y' || k.Key == 'Z'):
		e.doRedo()
	case k.Key == KeyDelete || k.Key == KeyBackspace:
		if s := d.cur(); s != nil && s.v >= 0 {
			s.set(-1)
		}
	case k.Key == KeyLeft && d.slot > 0:
		d.slot--
	case k.Key == KeyRight && d.row < len(d.rows) && d.slot+1 < len(d.rows[d.row].slots):
		d.slot++
	case k.Key == KeyUp && d.row > 0:
		d.row, d.slot = d.row-1, 0
	case k.Key == KeyDown && d.row+1 < len(d.rows):
		d.row, d.slot = d.row+1, 0
	case k.Key == KeyF1:
		a.openHelp("figures")
	case k.Key == KeyF6:
		d.edit(a)
	}
}

func (d *figDialog) Char(a *App, r rune) {
	if a.ge.nameTF.focus {
		a.ge.nameTF.Char(r)
	}
}

func (d *figDialog) cur() *figSlot {
	if d.row < 0 || d.row >= len(d.rows) || d.slot < 0 || d.slot >= len(d.rows[d.row].slots) {
		return nil
	}
	return &d.rows[d.row].slots[d.slot]
}

// edit opens the sprite editor with the sprite chosen; closing it leads back here.
func (d *figDialog) edit(a *App) {
	if s := d.cur(); s != nil && s.v >= 0 {
		a.ge.sprSel = s.v
	}
	a.later(func() {
		a.modal = nil
		a.gameEditSprites()
		a.figBack = true
	})
}

// put gives the place chosen sprite v and goes on to the next one.
func (d *figDialog) put(a *App, row, slot, v int) {
	if row < 0 || row >= len(d.rows) || slot < 0 || slot >= len(d.rows[row].slots) {
		return
	}
	frame := slot / max(1, len(d.rows[row].slots)/3)
	d.rows[row].slots[slot].set(v)
	d.row, d.slot = row, slot
	if f := a.ge.figure; game.IsPair(a.ge.p.Sprites, v) && f > 0 && f <= 5 { // it has filled both places
		d.slot = frame*2 + 1
	}
	d.build(a)
	if d.slot+1 < len(d.rows[d.row].slots) {
		d.slot++
	}
}

// usedSprites: the sprites that go into the game.
func (a *App) usedSprites() map[int]bool {
	e := a.ge
	if e.usedOf != e.p || e.usedGen != e.gen || e.used == nil {
		e.used, e.usedOf, e.usedGen = e.p.UsedSprites(), e.p, e.gen
	}
	return e.used
}

// setPose gives picture k of a pose of the player sprite v (-1: takes it away).
func (a *App) setPose(ps, k, v int) {
	e := a.ge
	h := &e.p.Hero
	l := append([]int(nil), h.Poses[ps]...)
	switch {
	case v < 0:
		if k < len(l) {
			l = append(l[:k], l[k+1:]...)
		}
	case k < len(l):
		l[k] = v
	case len(l) < game.MaxPoseFrames:
		l = append(l, v)
	}
	was := h.Pairs(e.p.Sprites)
	h.Poses[ps] = l
	if game.IsPair(e.p.Sprites, v) { // a figure of two sprites is a whole one
		h.SetTall(false)
	}
	if h.Pairs(e.p.Sprites) != was {
		e.p.HeroSize()
	}
}

const figZ = 2 // the pixel size of the pictures

// build makes the rows of the figure chosen.
func (d *figDialog) build(a *App) {
	e := a.ge
	p := e.p
	d.rows = d.rows[:0]
	const sw, sh, gap = c64.SpriteW*figZ + 4, c64.SpriteH*figZ + 4, 6
	switch {
	case e.figure == 0:
		h := &p.Hero
		pairs := h.Pairs(p.Sprites)
		for _, ps := range h.UsedPoses() {
			r := figRow{label: T(game.PoseNames[ps]), pose: ps, dir: -1, last: len(h.Poses[ps]), h: sh}
			if t := h.PoseHint(ps); t != "" {
				r.hint = T(t)
			}
			if from := h.PoseFrom(ps, len(p.Sprites)); from != ps && from >= 0 {
				r.hint = fmt.Sprintf(T("empty: takes “%s”"), T(game.PoseNames[from]))
			}
			if pairs {
				r.h = 2*c64.SpriteH*figZ + 4
			}
			x := 0
			for k := 0; k <= len(h.Poses[ps]) && k < game.MaxPoseFrames; k++ {
				v, w := -1, sw
				if k < len(h.Poses[ps]) {
					v = h.Poses[ps][k]
				}
				if game.IsPair(p.Sprites, v) && p.Sprites[v].Pair == c64.PairBeside {
					w = 2*c64.SpriteW*figZ + 4
				}
				ps, k := ps, k
				r.slots = append(r.slots, figSlot{x: x, w: w, h: r.h, v: v, set: func(v int) { e.push(); a.setPose(ps, k, v) }})
				x += w + gap
			}
			r.w = x - gap
			d.rows = append(d.rows, r)
		}
	case e.figure <= 5:
		ac := &p.Enemies[e.figure-1]
		dirs := []int{game.DirRight, game.DirLeft, game.DirStand}
		if e.allDirs {
			dirs = append(dirs, game.DirUp, game.DirUpRight, game.DirDownRight, game.DirDown, game.DirDownLeft, game.DirUpLeft)
		}
		type part struct {
			f    *[game.Dirs]game.Frames
			x, y int
		}
		parts := []part{{&ac.Frames, 0, 0}}
		switch ac.Size {
		case game.SizeTall:
			parts = []part{{&ac.Second, 0, 0}, {&ac.Frames, 0, 1}}
		case game.SizeLong:
			parts = []part{{&ac.Frames, 0, 0}, {&ac.Second, 1, 0}}
		case game.SizeBig:
			parts = []part{{&ac.Third, 0, 0}, {&ac.Fourth, 1, 0}, {&ac.Frames, 0, 1}, {&ac.Second, 1, 1}}
		}
		cols, lines := 1, 1
		for _, q := range parts {
			cols, lines = max(cols, q.x+1), max(lines, q.y+1)
		}
		for _, dir := range dirs {
			r := figRow{label: T(game.DirNames[dir]), pose: -1, dir: dir, h: lines*c64.SpriteH*figZ + 4}
			for k := 0; k < 3; k++ {
				for _, q := range parts {
					v := q.f[dir][k]
					if v >= 0 {
						r.last = k + 1
					}
					f, k := &q.f[dir][k], k
					r.slots = append(r.slots, figSlot{x: k*(cols*c64.SpriteW*figZ+4+gap+4) + q.x*c64.SpriteW*figZ, y: q.y * c64.SpriteH * figZ,
						w: c64.SpriteW*figZ + 4, h: c64.SpriteH*figZ + 4, v: v, set: func(v int) {
							e.push()
							if game.IsPair(p.Sprites, v) {
								ac.SetPicture(p.Sprites, dir, k, v)
							} else {
								*f = v
							}
						}})
				}
			}
			r.w = 3*(cols*c64.SpriteW*figZ+4+gap+4) - gap - 4
			if r.last == 0 {
				r.hint = T("empty: takes another direction")
				if ac.Mirror && (dir == game.DirLeft || dir == game.DirUpLeft || dir == game.DirDownLeft) {
					r.hint = T("empty: the right one, mirrored")
				}
			}
			d.rows = append(d.rows, r)
		}
	default:
		s := []*game.Shot{&p.Shot, &p.EShot, &p.Grenade, &p.Blast}[clampI(e.figure-6, 0, 3)]
		r := figRow{label: T("Pictures"), hint: T("played in a loop"), pose: -1, dir: -1, h: sh}
		for k := range s.Frames {
			f := &s.Frames[k]
			if *f >= 0 {
				r.last = k + 1
			}
			r.slots = append(r.slots, figSlot{x: k * (sw + gap), w: sw, h: sh, v: *f, set: func(v int) { e.push(); *f = v }})
		}
		r.w = len(s.Frames)*(sw+gap) - gap
		d.rows = append(d.rows, r)
	}
	d.row = clampI(d.row, 0, len(d.rows)-1)
	d.slot = clampI(d.slot, 0, len(d.rows[d.row].slots)-1)
}

// figureThere: what the game does with the figure ("" it is used).
func (a *App) figureThere(i int) string {
	p := a.ge.p
	switch {
	case i >= 1 && i <= 5:
		for _, ac := range p.Actions {
			if ac.Kind == game.ActEnemy && ac.Enemy == i-1 {
				return ""
			}
		}
		return "not on the map"
	case i == 6 && p.Hero.Control != game.CtrlShoot:
		return "the player does not shoot"
	case i >= 8 && !p.Hero.Grenades:
		return "no grenades"
	}
	return ""
}

// figureFace: a sprite that shows the figure in the list (-1: it has none).
func (a *App) figureFace(i int) int {
	p := a.ge.p
	first := func(l []int) int {
		for _, v := range l {
			if v >= 0 && v < len(p.Sprites) {
				return v
			}
		}
		return -1
	}
	switch {
	case i == 0:
		if ps := p.Hero.PoseFrom(game.PoseStand, len(p.Sprites)); ps >= 0 {
			return first(p.Hero.Poses[ps])
		}
		return -1
	case i <= 5:
		ac := &p.Enemies[i-1]
		f := &ac.Frames
		if ac.Size == game.SizeTall {
			f = &ac.Second
		} else if ac.Size == game.SizeBig {
			f = &ac.Fourth
		}
		for _, dir := range []int{game.DirRight, game.DirLeft, game.DirStand} {
			if v := first(f[dir][:]); v >= 0 {
				return v
			}
		}
		return -1
	}
	s := []*game.Shot{&p.Shot, &p.EShot, &p.Grenade, &p.Blast}[clampI(i-6, 0, 3)]
	return first(s.Frames[:])
}

func (d *figDialog) Draw(a *App, r gfx.Rect) {
	e := a.ge
	in := &a.in
	if e.nameTF.focus && in.Pressed[0] {
		e.nameTF.focus = false // (a click on it gives it back)
	}
	d.build(a)
	lw := 196
	pw := 54*5 + 10
	if r.W > 1180 {
		pw = 54*7 + 10
	}
	d.drawList(a, gfx.Rect{X: r.X, Y: r.Y, W: lw, H: r.H})
	mid := gfx.Rect{X: r.X + lw + 14, Y: r.Y, W: r.W - lw - pw - 28, H: r.H}
	y := d.drawHead(a, mid.X, mid.Y, mid.W)
	d.build(a) // (the size may have changed)
	area := gfx.Rect{X: mid.X, Y: y, W: mid.W, H: mid.Bottom() - y}
	over, overSlot := d.drawRows(a, area)
	d.drawSprites(a, gfx.Rect{X: r.Right() - pw, Y: r.Y, W: pw, H: r.H})
	// a sprite in the hand
	if d.drag >= 0 && d.drag < len(e.p.Sprites) {
		moved := abs(in.MX-d.dragX)+abs(in.MY-d.dragY) > 6
		if moved {
			a.gameDrawSprite(&e.p.Sprites[d.drag], in.MX-24, in.MY-21, 2)
		}
		if !in.Down[0] {
			v := d.drag
			d.drag = -1
			if !moved { // a click: into the place chosen
				d.put(a, d.row, d.slot, v)
			} else if over >= 0 {
				d.put(a, over, overSlot, v)
			}
		}
		a.needAnim = true
	}
}

// drawList: the figures.
func (d *figDialog) drawList(a *App, r gfx.Rect) {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	h := clampI((r.H-190)/len(figureNames), 36, 58)
	for i, n := range figureNames {
		c := gfx.Rect{X: r.X, Y: r.Y + i*h, W: r.W, H: h - 4}
		on := e.figure == i
		if on {
			m.Fill(c, th.Accent)
		} else {
			m.Fill(c, th.Btn)
		}
		m.Frame(c, th.BtnBorder)
		box := gfx.Rect{X: c.X + 3, Y: c.Y + 3, W: 52, H: c.H - 6}
		m.Fill(box, a.spriteBG())
		if v := a.figureFace(i); v >= 0 {
			old := m.SetClip(box.Intersect(m.Clip))
			a.gameDrawSprite(&e.p.Sprites[v], box.X+2, box.Y+(box.H-42)/2, 2)
			m.SetClip(old)
		}
		col, dim := th.Text, th.TextDim
		if on {
			col, dim = th.AccentText, th.AccentText
		}
		tx := gfx.Rect{X: box.Right() + 8, Y: c.Y, W: c.Right() - box.Right() - 12, H: c.H}
		sub := a.figureThere(i)
		name := T(n)
		if i >= 1 && i <= 5 && e.p.Enemies[i-1].Name != "" {
			name = itoa(i) + " · " + e.p.Enemies[i-1].Name
		}
		tr.off++
		if sub != "" {
			tr.off--
			sub = T(sub)
			tr.off++
			tx.H = c.H / 2
			m.TextL(font.UI, gfx.Rect{X: tx.X, Y: c.Y + c.H/2 - 2, W: tx.W, H: c.H / 2}, gfx.Elide(font.UI, sub, tx.W), dim)
		}
		m.TextL(font.UIB, tx, gfx.Elide(font.UIB, name, tx.W), col)
		tr.off--
		if c1, _ := u.press("fg_f"+itoa(i), c, 0); c1 && !on {
			e.figure, e.slotPend = i, ""
			d.row, d.slot = 0, 0
			d.start = a.now
			d.build(a)
		}
	}
	// the movement chosen, large
	y := r.Y + len(figureNames)*h + 4
	box := gfx.Rect{X: r.X, Y: y, W: r.W, H: min(r.Bottom()-y, 230)}
	if d.row >= len(d.rows) || box.H < 80 {
		return
	}
	row := &d.rows[d.row]
	m.Fill(box, a.spriteBG())
	m.Frame(box, th.BtnBorder)
	tr.off++
	m.TextC(font.UI, gfx.Rect{X: box.X, Y: box.Bottom() - 20, W: box.W, H: 18}, gfx.Elide(font.UI, row.label, box.W-8), 0xFFFFFF)
	tr.off--
	d.drawPreview(a, row, gfx.Rect{X: box.X + 4, Y: box.Y + 4, W: box.W - 8, H: box.H - 26}, 4)
}

// drawHead: name, size and what counts for all movements of the figure.
func (d *figDialog) drawHead(a *App, x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	switch {
	case e.figure == 0:
		h := &p.Hero
		for i, n := range []string{"Whole figure", "Legs + upper body"} {
			r := gfx.Rect{X: x + i*184, Y: y, W: 180, H: 26}
			if u.ButtonEx("fg_tall"+itoa(i), r, n, h.Tall == (i == 1), true) && h.Tall != (i == 1) {
				e.push()
				h.SetTall(i == 1)
			}
		}
		y += 32
		y = a.panelText(x, y, w, "Draw him looking to the right: the pictures for the left side are mirrored in the game. Empty poses take the nearest one.", true)
	case e.figure <= 5:
		ac := &p.Enemies[e.figure-1]
		if e.nameFor != e.figure {
			e.nameTF.Set(ac.Name)
			e.nameFor = e.figure
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 50, H: 26}, "Name", th.Text)
		e.nameTF.Draw(a, "fg_name", gfx.Rect{X: x + 52, Y: y + 1, W: 150, H: 24})
		if s := e.nameTF.String(); s != ac.Name {
			ac.Name = s
			e.dirty = true
		}
		bx := x + 212
		bw := min(96, (x+w-bx)/game.Sizes)
		for i, n := range game.SizeNames {
			r := gfx.Rect{X: bx + i*bw, Y: y, W: bw - 4, H: 26}
			if u.ButtonEx("fg_size"+itoa(i), r, n, ac.Size == i, true) && ac.Size != i {
				e.push()
				ac.Size = i
			}
		}
		y += 32
		if v := u.Checkbox("fg_mirror", gfx.Rect{X: x, Y: y, W: 270, H: 20}, "Left directions: mirror the right ones", ac.Mirror); v != ac.Mirror {
			e.push()
			ac.Mirror = v
		}
		e.allDirs = u.Checkbox("fg_dirs", gfx.Rect{X: x + 280, Y: y, W: max(100, w-280), H: 20}, "All 8 directions (for flying enemies)", e.allDirs)
		y += 26
	default:
		y = a.panelText(x, y, w, "Up to 4 sprites, played in a loop:", true)
	}
	m.HLine(x, x+w-1, y+2, th.Border)
	return y + 8
}

// drawRows: the movements; it returns the place under the mouse.
func (d *figDialog) drawRows(a *App, area gfx.Rect) (over, overSlot int) {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	over = -1
	labelW := 170
	pre := 150 // the preview at the right
	step := func(r *figRow) int { return max(r.h, 46) + 14 }
	total := 0
	for i := range d.rows {
		total += step(&d.rows[i])
	}
	at := &d.scroll[clampI(e.figure, 0, 9)]
	a.scrollBox(area, total, 60, at)
	old := m.SetClip(area.Intersect(m.Clip))
	defer m.SetClip(old)
	y := area.Y - *at
	bg := a.spriteBG()
	for i := range d.rows {
		r := &d.rows[i]
		h := step(r)
		if y+h < area.Y || y > area.Bottom() {
			y += h
			continue
		}
		card := gfx.Rect{X: area.X, Y: y, W: area.W - 8, H: h - 4}
		m.Fill(card, th.PanelAlt)
		if i == d.row {
			m.Frame(card, th.Accent)
		}
		tr.off++
		m.TextL(font.UIB, gfx.Rect{X: card.X + 8, Y: card.Y + 6, W: labelW - 12, H: 18}, gfx.Elide(font.UIB, r.label, labelW-12), th.Text)
		ty := card.Y + 25
		for _, ln := range wrapText(font.UI, r.hint, labelW-14) {
			m.TextL(font.UI, gfx.Rect{X: card.X + 8, Y: ty, W: labelW - 12, H: 16}, ln, th.TextDim)
			ty += 15
		}
		tr.off--
		ox, oy := card.X+labelW, card.Y+5
		for k := range r.slots {
			s := &r.slots[k]
			c := gfx.Rect{X: ox + s.x, Y: oy + s.y, W: s.w, H: s.h}
			m.Fill(c, bg)
			m.Frame(c, th.BtnBorder)
			if s.v >= 0 && s.v < len(e.p.Sprites) {
				a.drawFigurePart(s.v, c, e.figure == 0)
			} else {
				m.TextC(font.UI, c, "+", th.TextDim)
			}
		}
		for k := range r.slots { // (the frames above their neighbours)
			s := &r.slots[k]
			c := gfx.Rect{X: ox + s.x, Y: oy + s.y, W: s.w, H: s.h}
			if i == d.row && k == d.slot {
				m.Frame(c, 0xFFFFFF)
				m.Frame(c.Inset(-1), th.Accent)
				m.Frame(c.Inset(-2), th.Accent)
			}
			id := fmt.Sprintf("fg_s%d_%d", i, k)
			u.mark(id, c)
			if u.hover(c) && u.hover(area) {
				over, overSlot = i, k
				m.Frame(c, 0xFFFFFF)
				if a.in.Pressed[0] {
					d.row, d.slot = i, k
				}
				if a.in.Pressed[1] && s.v >= 0 {
					s.set(-1)
					d.row, d.slot = i, k
				}
				tip := T("Click: choose this place, then a sprite on the right · right click: empty")
				if s.v >= 0 {
					tip = fmt.Sprintf(T("Sprite %d"), s.v) + " · " + tip
				}
				tr.off++
				u.Tip(id, c, tip)
				tr.off--
			}
		}
		// how it looks in motion
		if px := card.Right() - pre + 10; ox+r.w+10 <= px {
			d.drawPreview(a, r, gfx.Rect{X: px, Y: oy, W: pre - 18, H: max(r.h, 42)}, figZ)
		}
		y += h
	}
	return over, overSlot
}

// drawFigurePart: a sprite in a place, or the figure of two that begins with it.
func (a *App) drawFigurePart(v int, c gfx.Rect, pair bool) {
	sp := a.ge.p.Sprites
	const w, h = c64.SpriteW * figZ, c64.SpriteH * figZ
	switch {
	case pair && game.IsPair(sp, v) && sp[v].Pair == c64.PairOver:
		a.gameDrawSprite(&sp[v], c.X+2, c.Bottom()-2-2*h, figZ)
		a.gameDrawSprite(&sp[v+1], c.X+2, c.Bottom()-2-h, figZ)
	case pair && game.IsPair(sp, v):
		a.gameDrawSprite(&sp[v], c.X+2, c.Bottom()-2-h, figZ)
		a.gameDrawSprite(&sp[v+1], c.X+2+w, c.Bottom()-2-h, figZ)
	default:
		a.gameDrawSprite(&sp[v], c.X+2, c.Bottom()-2-h, figZ)
	}
}

// drawPreview: the movement as the game shows it, at most z times as large.
func (d *figDialog) drawPreview(a *App, r *figRow, c gfx.Rect, z int) {
	e := a.ge
	m := a.img
	t := int((a.now - d.start) / 140)
	var parts []testPart
	w, h := c64.SpriteW, c64.SpriteH
	switch {
	case e.figure > 5:
		var l []int
		for _, s := range r.slots {
			if s.v >= 0 {
				l = append(l, s.v)
			}
		}
		if len(l) > 0 {
			parts = []testPart{{spr: l[t%len(l)]}}
		}
	default:
		parts, w, h = a.figurePicture(e.figure+1, r.pose, r.dir, t)
	}
	for z > 1 && (h*z > c.H || w*z > c.W) {
		z--
	}
	box := gfx.Rect{X: c.X + (c.W-w*z-4)/2, Y: c.Bottom() - h*z, W: w*z + 4, H: h * z}
	seen := false
	for _, q := range parts {
		if q.spr < 0 || q.spr >= len(e.p.Sprites) {
			continue
		}
		if !seen {
			m.Fill(box, a.spriteBG())
		}
		s := e.p.Sprites[q.spr]
		if q.mirror {
			s.FlipH()
		}
		a.gameDrawSprite(&s, box.X+2+q.x*z, box.Y+q.y*z, z)
		seen = true
	}
	if seen {
		a.needAnim = true
	}
}

// drawSprites: all sprites of the game to choose from.
func (d *figDialog) drawSprites(a *App, r gfx.Rect) {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	used := a.usedSprites()
	bw := (r.W - 6) / 2
	if u.Button("fg_png", gfx.Rect{X: r.X, Y: r.Y, W: bw, H: 26}, "From a picture (PNG) …") {
		a.later(func() {
			if pic := a.loadPic("Picture with sprites"); pic != nil {
				a.openSheet(pic)
				a.modal.(*sheetDialog).back = d
			}
		})
	}
	if u.Button("fg_edit", gfx.Rect{X: r.X + bw + 6, Y: r.Y, W: bw, H: 26}, "Paint (F6) …") {
		d.edit(a)
	}
	y := r.Y + 32
	if len(p.Sprites) == 0 {
		a.panelText(r.X, y, r.W, "No sprites yet: import a picture or paint them.", true)
		return
	}
	y = a.panelText(r.X, y, r.W, "Click a place, then the sprites one after the other: the next place follows by itself. Or drag a sprite onto a place.", true)
	y = a.panelText(r.X, y, r.W, fmt.Sprintf(T("%d of %d sprites are needed in the game (green dot); only these are exported."), len(used), len(p.Sprites)), true)
	d.unused = u.Checkbox("fg_unused", gfx.Rect{X: r.X, Y: y, W: r.W, H: 20}, "Only sprites that are not needed yet", d.unused)
	y += 26
	var list []int
	for i := range p.Sprites {
		if a.figureOf(i) == i && !(d.unused && used[i]) {
			list = append(list, i)
		}
	}
	const cw, ch = 54, 60
	per := max(1, (r.W-8)/cw)
	box := gfx.Rect{X: r.X, Y: y, W: r.W, H: r.Bottom() - y}
	rows := (len(list) + per - 1) / per
	a.scrollBox(box, rows*ch, ch, &d.pick)
	old := m.SetClip(box.Intersect(m.Clip))
	cur := d.cur()
	bg := a.spriteBG()
	for k, i := range list {
		c := gfx.Rect{X: box.X + k%per*cw, Y: box.Y - d.pick + k/per*ch, W: cw - 2, H: 46}
		if c.Bottom()+14 < box.Y || c.Y >= box.Bottom() {
			continue
		}
		m.Fill(c, bg)
		if game.IsPair(p.Sprites, i) {
			a.gameDrawFigure(i, c)
		} else {
			a.gameDrawSprite(&p.Sprites[i], c.X+2, c.Y+2, 2)
		}
		tr.off++
		m.TextC(font.UI, gfx.Rect{X: c.X, Y: c.Bottom(), W: c.W, H: 13}, itoa(i), th.TextDim)
		tr.off--
		if used[i] {
			m.Fill(gfx.Rect{X: c.Right() - 7, Y: c.Y + 2, W: 5, H: 5}, 0x40E060)
		}
		if cur != nil && cur.v == i {
			m.Frame(c.Inset(-1), th.Accent)
			m.Frame(c, 0xFFFFFF)
		}
		id := "fg_p" + itoa(i)
		u.mark(id, c)
		if u.hover(c) && u.hover(box) {
			m.Frame(c, 0xFFFFFF)
			if a.in.Pressed[0] {
				d.drag, d.dragX, d.dragY = i, a.in.MX, a.in.MY
				e.sprSel = i
			}
			tip := fmt.Sprintf(T("Sprite %d"), i)
			if who := a.spriteUsers(i); who != "" {
				tip += " · " + who
			}
			tr.off++
			u.Tip(id, c, tip)
			tr.off--
		}
	}
	m.SetClip(old)
}

// spriteUsers: the figures that have sprite i.
func (a *App) spriteUsers(i int) string {
	p := a.ge.p
	var l []string
	has := func(f []int) bool {
		for _, v := range f {
			if v >= 0 && (v == i || game.IsPair(p.Sprites, i) && v == i+1) {
				return true
			}
		}
		return false
	}
	for ps := range p.Hero.Poses {
		if has(p.Hero.Poses[ps]) {
			l = append(l, T("Player")+": "+T(game.PoseNames[ps]))
		}
	}
	for k := range p.Enemies {
		ac := &p.Enemies[k]
	dirs:
		for d := 0; d < game.Dirs; d++ {
			for _, f := range []*[game.Dirs]game.Frames{&ac.Frames, &ac.Second, &ac.Third, &ac.Fourth} {
				if has(f[d][:]) {
					l = append(l, T(figureNames[k+1]))
					break dirs
				}
			}
		}
	}
	for k, s := range []*game.Shot{&p.Shot, &p.EShot, &p.Grenade, &p.Blast} {
		if has(s.Frames[:]) {
			l = append(l, T(figureNames[6+k]))
		}
	}
	return strings.Join(l, ", ")
}
