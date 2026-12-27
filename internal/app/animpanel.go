package app

import (
	"fmt"

	"c64jumprun/internal/charmap"
	"c64jumprun/internal/font"
	"c64jumprun/internal/gfx"
)

// animSection: character c can be animated – it shows the pixels of the next characters one after
// the other – and its colour can change (map editor and game editor; id: prefix of the controls).
func (a *App) animSection(x, y, w int, id string, p *charmap.Project, c uint16, push func()) int {
	u := &a.ui
	m := a.img
	th := a.th
	idx := -1
	for i, an := range p.Anims {
		if an.Base == c {
			idx = i
		}
	}
	if idx < 0 {
		if in := p.AnimOf(c); in != nil {
			return a.panelText(x, y, w, fmt.Sprintf(T("A frame of the animation of character $%02X."), in.Base), true) + 4
		}
	}
	num := func(name, label string, v, lo, hi int, tip string) int {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, label, th.Text)
		r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
		nv := u.Spinner(id+name, r, v, lo, hi, 1, "")
		u.Tip(id+name, r, tip)
		y += 26
		return nv
	}
	// pixels
	frames, speed := 1, 8
	if idx >= 0 {
		frames, speed = p.Anims[idx].Count, p.Anims[idx].Speed
	}
	nf, ns := num("_anf", "Animation", frames, 1, 8, "Frames: this character and the ones after it in the set (1 = no animation)"), speed
	if frames > 1 {
		ns = num("_ans", "Frames per picture", speed, 1, 50, "How long each frame shows (50 = one second)")
	}
	if nf != frames || ns != speed {
		push()
		nf = min(nf, p.N()-int(c))
		switch {
		case idx >= 0 && nf <= 1:
			p.Anims = append(p.Anims[:idx], p.Anims[idx+1:]...)
		case idx >= 0:
			p.Anims[idx].Count, p.Anims[idx].Speed = nf, ns
		case nf > 1:
			p.Anims = append(p.Anims, charmap.Anim{Base: c, Count: nf, Speed: ns})
		}
	}
	// colours
	own := p.Colors[c] & 15
	colors, cs := []byte{own}, 12
	if ca := p.ColAnimOf(c); ca != nil {
		colors, cs = ca.Colors, ca.Speed
	}
	nc, ncs := num("_acn", "Colours", len(colors), 1, charmap.MaxAnimColors, "The character changes between so many colours (1 = it keeps its colour)"), cs
	if len(colors) > 1 {
		ncs = num("_acs", "Frames per colour", cs, 1, 100, "How long each colour shows (50 = one second)")
	}
	if nc != len(colors) || ncs != cs {
		push()
		l := append([]byte(nil), colors...)
		for len(l) < nc { // blinking: its own colour, the background, …
			next := p.BG & 15
			if len(l)%2 == 0 {
				next = own
			}
			l = append(l, next)
		}
		p.SetColAnim(c, l[:nc], ncs)
		colors = l[:nc]
	}
	if len(colors) > 1 {
		a.animSel = clampI(a.animSel, 0, len(colors)-1)
		for i, v := range colors {
			r := gfx.Rect{X: x + i*26, Y: y, W: 24, H: 22}
			m.Fill(r, a.pal.Colors[v&15])
			m.Frame(r, th.BtnBorder)
			if i == a.animSel {
				m.Frame(r.Inset(-1), th.Accent)
				m.Frame(r, th.Accent)
			}
			if cl, _ := u.press(id+"_acc"+itoa(i), r, 0); cl {
				a.animSel = i
			}
			u.Tip(id+"_acc"+itoa(i), r, "Click a place, then its colour below")
		}
		y += 28
		y += a.toolPalette(id+"_acp", x, y, w, int(colors[a.animSel]), func(v int) {
			push()
			l := append([]byte(nil), colors...)
			l[a.animSel] = byte(v)
			p.SetColAnim(c, l, ncs)
		}) + 4
		if p.Multi {
			y = a.panelText(x, y, w, "Multicolour map: a hires character uses colours 0–7, a multicolour one too.", true)
		}
	}
	// preview
	if nf > 1 || len(colors) > 1 {
		t := int(a.now / 20)
		col := p.AnimColor(c, t) & 15
		r := gfx.Rect{X: x, Y: y, W: 34, H: 34}
		m.Fill(r, a.pal.Colors[p.BG&15])
		if p.Multi {
			col = col&7 | own&8
		}
		a.drawGlyph(gfx.Rect{X: x + 1, Y: y + 1, W: 32, H: 32}, p.Chars[p.AnimFrame(c, t)], col, p.Multi && col >= 8)
		m.Frame(r, th.Border)
		a.needAnim = true
		txt := T("Preview")
		if nf > 1 {
			txt = fmt.Sprintf(T("Frames $%02X–$%02X"), c, int(c)+nf-1)
		}
		a.panelText(x+42, y+8, w-42, txt, true)
		y += 40
	}
	return y + 4
}
