package app

import (
	"fmt"

	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
)

// speedChoice: the speed of an enemy: stands, slow, walks, fast, or any in 1/4 pixels per frame.
// With typ it is that of one enemy on the map: 0 takes the speed of the type, SpeedStand stands;
// without it is that of the type itself (0 stands). push is called before a change.
func (a *App) speedChoice(x, y, w int, id string, v *int, typ *game.Actor, push func()) int {
	u := &a.ui
	set := func(n int) {
		if *v != n {
			push()
			*v = n
		}
	}
	stand := 0
	a.img.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 20}, "Speed", a.th.Text)
	y += 20
	if typ != nil {
		stand = game.SpeedStand
		if u.Radio(id+"t", gfx.Rect{X: x, Y: y, W: w, H: 20}, fmt.Sprintf(T("As its type (%s)"), speedWord(typ.Speed)), *v == 0) {
			set(0)
		}
		y += 22
	}
	names := []string{"Stands", "Slow", "Walks", "Fast"}
	bw := (w - 12) / 4
	for i, n := range []int{stand, game.SpeedSlow, game.SpeedWalk, game.SpeedFast} {
		if u.ButtonEx(id+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, names[i], *v == n, true) {
			set(n)
		}
	}
	y += 26
	a.img.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Exactly", a.th.Text)
	r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
	cur := *v
	if typ != nil && cur == 0 {
		cur = typ.Speed
	}
	if nv := u.SpinnerText(id, r, max(cur, 0), 0, game.MaxEnemySpeed, 1, speedWord); nv != max(cur, 0) {
		if nv == 0 {
			nv = stand
		}
		set(nv)
	}
	u.Tip(id, r, "Pixels per frame (¼ steps)")
	return y + 26
}

// speedWord: a speed as text; 0 stands.
func speedWord(v int) string {
	if v <= 0 {
		return T("stands")
	}
	return speedText(v)
}
