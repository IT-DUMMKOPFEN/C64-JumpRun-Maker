package app

import (
	"fmt"

	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
)

// gameObject: what objects have in common – used with down, the story point they need, how they
// look afterwards – and what a station recharges.
func (a *App) gameObject(x, y, w int, t *game.Action, num func(label string, v *int, lo, hi int, tip string)) int {
	e := a.ge
	u := &a.ui
	push := func() {
		if t != &e.tpl {
			e.push()
		}
	}
	check := func(id, label string, on bool, tip string) bool {
		r := gfx.Rect{X: x, Y: y, W: w, H: 20}
		v := u.Checkbox(id, r, label, on)
		if tip != "" {
			u.Tip(id, r, tip)
		}
		y += 24
		if v != on {
			push()
		}
		return v
	}
	if t.Kind == game.ActStation {
		y = a.panelText(x, y, w, "Recharges:", true)
		for i, n := range game.FillNames {
			if v := check("ge_fill"+itoa(i), n, t.Fill>>i&1 != 0, ""); v != (t.Fill>>i&1 != 0) {
				t.Fill ^= 1 << i
			}
		}
		t.Once = check("ge_once", "Works only once", t.Once, "Cells of a station side by side count together")
	}
	if game.CanUse(t) {
		t.Use = check("ge_use", "Use with down", t.Use, "Works when the player stands in front of it and presses down; else by touching it")
	}
	if game.CanNeed(t.Kind) {
		r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
		a.img.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Works from", a.th.Text)
		show := func(v int) string {
			if v == 0 {
				return T("always")
			}
			return fmt.Sprintf(T("story point %d"), v)
		}
		if nv := u.SpinnerText("ge_need", r, t.Need, 0, 100, 1, show); nv != t.Need {
			push()
			t.Need = nv
		}
		u.Tip("ge_need", r, "Before this story point only a hint comes (right, “Story and dialogs”)")
		y += 28
	}
	if game.CanChange(t) {
		if v := check("ge_change", "Looks different afterwards", t.Change, "When it is done this cell shows another character"); v != t.Change {
			t.Change, t.After = v, uint16(e.propChar)
		}
		if t.Change {
			t.After = uint16(clampI(int(t.After), 0, e.p.Map.N()-1))
			r := gfx.Rect{X: x, Y: y, W: 26, H: 26}
			a.gameCharBox(r, t.After, e.p.Map.Colors[t.After])
			if u.ButtonEx("ge_after", gfx.Rect{X: x + 32, Y: y + 2, W: w - 32, H: 22}, "Take the character above", false, true) {
				if t.After != uint16(e.propChar) {
					push()
					t.After = uint16(e.propChar)
				}
			}
			u.Tip("ge_after", gfx.Rect{X: x + 32, Y: y + 2, W: w - 32, H: 22}, "Choose the character under “Characters: walls, ladders …” (or with tool 1 on the map) first")
			y += 32
		}
	}
	return y
}
