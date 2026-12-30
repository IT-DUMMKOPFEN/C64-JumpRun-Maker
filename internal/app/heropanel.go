package app

import (
	"fmt"

	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
)

// --- the player: his pictures (poses) and how he moves ----------------------------------------------

// gameHero: size and control, then the sprites of every pose the figure needs.
func (a *App) gameHero(x, y, w int) int {
	e := a.ge
	m := a.img
	th := a.th
	h := &e.p.Hero
	y = a.gameHeroSize(x, y, w)
	y = a.panelText(x, y, w, "Draw him looking to the right: the pictures for the left side are mirrored in the game. Empty poses take the nearest one.", true)
	if h.Pairs(e.p.Sprites) {
		y = a.panelText(x, y, w, "Pictures of two sprites, one above the other or side by side: the figure is up to 42 pixels high.", true)
	}
	if h.Tall {
		y = a.panelText(x, y, w, "Two sprites: legs and upper body are separate, so he can run and aim at the same time.", true)
		y = a.gameHeroPreview(x, y, w)
	}
	for _, ps := range h.UsedPoses() {
		n := len(h.Poses[ps])
		label := T(game.PoseNames[ps])
		m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 18}, label, th.Text)
		if hint := h.PoseHint(ps); hint != "" {
			m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, hint, th.TextDim)
		}
		y += 20
		per := max(1, w/54)
		show := min(game.MaxPoseFrames, n+1)
		for k := 0; k < show; k++ {
			v := -1
			if k < n {
				v = h.Poses[ps][k]
			}
			old := v
			r := gfx.Rect{X: x + (k%per)*54, Y: y + (k/per)*48, W: 52, H: 46}
			a.gameSlot(r, &v, fmt.Sprintf("ge_ps%d_%d", ps, k))
			if v == old {
				continue
			}
			h = &e.p.Hero // (undo has made a copy)
			l := append([]int(nil), h.Poses[ps]...)
			switch {
			case v < 0:
				l = append(l[:k], l[min(k+1, len(l)):]...)
			case k < len(l):
				l[k] = v
			default:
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
			break
		}
		y += ((show+per-1)/per)*48 + 4
	}
	return y
}

// gameHeroSize: one or two sprites high, and the measures of his body.
func (a *App) gameHeroSize(x, y, w int) int {
	e := a.ge
	u := &a.ui
	h := &e.p.Hero
	bw := (w - 4) / 2
	for i, n := range []string{"Whole figure", "Legs + upper body"} {
		r := gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 24}
		if u.ButtonEx("ge_tall"+itoa(i), r, n, h.Tall == (i == 1), true) && h.Tall != (i == 1) {
			e.push()
			h = &e.p.Hero
			h.SetTall(i == 1)
		}
	}
	return y + 30
}

// gameHeroPreview: the legs and the upper body put together as in the game.
func (a *App) gameHeroPreview(x, y, w int) int {
	e := a.ge
	h := &e.p.Hero
	const z = 2
	r := gfx.Rect{X: x, Y: y, W: 64, H: 46 * z}
	a.img.Fill(r, a.pal.Colors[e.p.BG&15])
	draw := func(ps, dy int) {
		if l := h.Poses[ps]; len(l) > 0 && l[0] >= 0 && l[0] < len(e.p.Sprites) {
			a.gameDrawSprite(&e.p.Sprites[l[0]], r.X+8, r.Bottom()-4-21*z-dy*z, z)
		}
	}
	draw(game.PoseStand, 0)
	up := game.PoseUpperStand
	if len(h.Poses[up]) == 0 {
		up = game.PoseAimSide
	}
	draw(up, h.Split)
	a.img.Frame(r, a.th.BtnBorder)
	ty := a.heroNum(x+72, y, w-72, "ge_split", "Upper body", &h.Split, 0, 21, "Lines the upper sprite lies above the legs (21: directly on top, less: they overlap)", nil)
	a.panelText(x+72, ty, w-72, "Standing, as in the game", true)
	return y + r.H + 8
}

// heroNum: a labelled number of the player.
func (a *App) heroNum(x, y, w int, id, label string, v *int, lo, hi int, tip string, show func(int) string) int {
	e := a.ge
	u := &a.ui
	lw := min(122, w/2)
	a.img.TextL(font.UI, gfx.Rect{X: x, Y: y, W: lw, H: 22}, label, a.th.Text)
	r := gfx.Rect{X: x + lw, Y: y, W: w - lw, H: 22}
	if show == nil {
		show = func(v int) string { return itoa(v) }
	}
	if nv := u.SpinnerText(id, r, *v, lo, hi, 1, show); nv != *v {
		// (push keeps a copy, the game itself stays the same object)
		e.push()
		*v = nv
	}
	u.Tip(id, r, tip)
	return y + 26
}

// gameMovement: controls, jump, speed, falling, losing a life.
func (a *App) gameMovement(x, y, w int) int {
	e := a.ge
	u := &a.ui
	h := &e.p.Hero
	radio := func(id string, names []string, v *int) {
		for i, n := range names {
			if u.Radio(id+itoa(i), gfx.Rect{X: x, Y: y, W: w, H: 20}, n, *v == i) && *v != i {
				e.push()
				*v = i
			}
			y += 22
		}
		y += 4
	}
	px := func(v int) string { return fmt.Sprintf("%.2f", float64(v)/8) }
	chars := func(v int) string { return fmt.Sprintf(T("%d characters"), v) }
	y = a.panelText(x, y, w, "Controls (joystick port 2):", true)
	radio("ge_ctl", []string{"Up jumps, fire shoots", "Fire jumps (no shots)"}, &h.Control)
	y = a.heroNum(x, y, w, "ge_mjump", "Jump height", &h.Jump, 1, 8, "Holding jumps this high, a tap jumps lower", chars)
	y = a.heroNum(x, y, w, "ge_mspeed", "Speed", &h.Speed, 4, 24, "Pixels per frame", px)
	y = a.heroNum(x, y, w, "ge_mcrawl", "Crawling", &h.Crawl, 2, 16, "Pixels per frame", px)
	y = a.heroNum(x, y, w, "ge_mgrav", "Gravity", &h.Gravity, 24, 96, "How fast he falls: 48 is normal, less floats, more is heavy. The jump height stays.", nil)
	y = a.heroNum(x, y, w, "ge_mstep", "Pixels per picture", &h.Step, 2, 16, "The next picture of running and crawling comes after so many pixels", nil)
	if h.Control == game.CtrlShoot {
		y = a.heroNum(x, y, w, "ge_mrate", "Frames per shot", &h.FireRate, 2, 60, "Holding fire shoots again after so many frames (50 = 1 second)", nil)
	}
	if h.Control == game.CtrlShoot {
		if v := u.Checkbox("ge_ammo", gfx.Rect{X: x, Y: y + 2, W: w, H: 20}, "Shots run out (ammunition)", h.Ammo); v != h.Ammo {
			e.push()
			h.Ammo = v
		}
		y += 28
		if h.Ammo {
			y = a.heroNum(x, y, w, "ge_ast", "At the start", &h.AmmoStart, 0, 99, "Shots at the start of the game; a recharge station fills up to this number", nil)
			y = a.heroNum(x, y, w, "ge_aad", "In a pickup", &h.AmmoAdd, 1, 99, "The action “Ammunition” on the map gives so many", nil)
		}
	}
	if v := u.Checkbox("ge_gren", gfx.Rect{X: x, Y: y + 2, W: w, H: 20}, "Throws grenades (space)", h.Grenades); v != h.Grenades {
		e.push()
		h.Grenades = v
	}
	y += 28
	if h.Grenades {
		if v := u.Checkbox("ge_fire2", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Also with the second fire button", h.Fire2); v != h.Fire2 {
			e.push()
			h.Fire2 = v
		}
		y += 26
		y = a.heroNum(x, y, w, "ge_gst", "At the start", &h.GrenStart, 0, 99, "Grenades at the start of the game", nil)
		y = a.heroNum(x, y, w, "ge_gad", "In a pickup", &h.GrenAdd, 1, 99, "The action “Grenades” on the map gives so many", nil)
		y = a.heroNum(x, y, w, "ge_gth", "Throw", &h.Throw, 4, 32, "How hard: pixels per frame", px)
		y = a.heroNum(x, y, w, "ge_gfu", "Explodes after", &h.GrenFuse, 15, 200, "Frames (50 = 1 second); touching an enemy explodes it at once", nil)
		y = a.heroNum(x, y, w, "ge_ghi", "Hits", &h.GrenHits, 1, 100, "So many hits the explosion counts for every enemy near it", nil)
		y = a.heroNum(x, y, w, "ge_gra", "Range", &h.GrenRange, 8, 80, "Pixels around the explosion", nil)
	}
	y = a.panelText(x, y+2, w, "A fall from high up:", true)
	radio("ge_fall", game.FallNames[:], &h.FallMode)
	if h.FallMode != game.FallNothing {
		y = a.heroNum(x, y, w, "ge_fallc", "From", &h.FallChars, 3, 24, "Counted from the highest point", chars)
	}
	if h.FallMode == game.FallEnergy {
		y = a.heroNum(x, y, w, "ge_falld", "Energy lost", &h.FallDamage, 0, 255, "Every character deeper costs an eighth of the full energy more", nil)
	}
	y = a.panelText(x, y+2, w, "After losing a life he starts again:", true)
	radio("ge_back", game.BackNames[:], &h.Back)
	y = a.panelText(x, y+2, w, "His body in pixels (what touches walls and enemies):", true)
	y = a.heroNum(x, y, w, "ge_mh", "Height standing", &h.Height, 12, 40, "He needs so much room above the ground (8 pixels = 1 character)", nil)
	y = a.heroNum(x, y, w, "ge_ml", "Height ducked", &h.Low, 8, 20, "Up to 16 he fits through a passage of 2 characters", nil)
	wh := h.Width / 2
	old := wh
	y = a.heroNum(x, y, w, "ge_mw", "Body width", &wh, 3, 10, "Of the body, not of the sprite", func(v int) string { return itoa(2 * v) })
	if wh != old {
		h.Width = 2 * wh
	}
	return y + 4
}
