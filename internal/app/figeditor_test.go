package app

import (
	"testing"

	"c64jumprun/internal/game"
)

// The figure editor: places are chosen and filled one after the other, dragged onto, emptied.
func TestFigureEditor(t *testing.T) {
	a := newTestApp(t)
	defer tr.setLanguage(tr.lang)
	tr.setLanguage("de")
	a.ge.p = game.Demo(game.DemoAction, false, game.HUDBottom, 2, 2)
	a.Resize(1360, 860)
	a.ge.figure = 0
	a.openFigures()
	a.Frame()
	mid := func(id string) (int, int) {
		a.Frame()
		k, ok := a.ui.marks[id]
		if !ok {
			t.Fatal("no", id)
		}
		return k.r.X + k.r.W/2, k.r.Y + k.r.H/2
	}
	tapOn := func(id string) {
		x, y := mid(id)
		click(a, x, y)
	}
	shotTo(a, "fig_player")
	d := a.figs
	p := a.ge.p
	// an enemy: three sprites in a row
	tapOn("fg_f1")
	if a.ge.figure != 1 {
		t.Fatal("figure not chosen")
	}
	ac := &p.Enemies[0]
	tapOn("fg_s0_0")
	for _, id := range []string{"fg_p3", "fg_p4", "fg_p5"} {
		tapOn(id)
	}
	if ac.Frames[game.DirRight] != (game.Frames{3, 4, 5}) {
		t.Fatalf("%v", ac.Frames[game.DirRight])
	}
	shotTo(a, "fig_enemy")
	tapOn("fg_f4")
	shotTo(a, "fig_long")
	tapOn("fg_f5")
	shotTo(a, "fig_boss")
	tapOn("fg_f6")
	shotTo(a, "fig_shot")
	// drag a sprite onto a place of another movement
	tapOn("fg_f1")
	x, y := mid("fg_p7")
	x2, y2 := mid("fg_s1_1")
	a.in.MX, a.in.MY = x, y
	a.in.Pressed[0], a.in.Down[0] = true, true
	a.Frame()
	a.in.Pressed[0] = false
	a.in.MX, a.in.MY = x2, y2
	a.Frame()
	a.in.Down[0] = false
	a.Frame()
	if ac.Frames[game.DirLeft][1] != 7 {
		t.Errorf("dragged: %v", ac.Frames[game.DirLeft])
	}
	// empty it, undo
	d.Key(a, KeyEvent{Key: KeyDelete})
	d.Key(a, KeyEvent{Key: 'Z', Mods: Mods{Ctrl: true}})
	d.Key(a, KeyEvent{Key: 'Z', Mods: Mods{Ctrl: true}})
	if a.ge.p.Enemies[0].Frames[game.DirLeft][1] == 7 {
		t.Error("undo")
	}
	// the sprite editor and back
	d.edit(a)
	a.RunDeferred()
	a.Frame()
	if !a.spr.open || a.modal != nil {
		t.Fatal("the sprite editor is not there")
	}
	a.closeSprites()
	if a.modal != Modal(d) {
		t.Fatal("not back in the figure editor")
	}
	// imported from there, a large figure for the player by clicks
	a.openSheet(a.readPic(sheetData + "heroine2.png"))
	s := a.modal.(*sheetDialog)
	s.back = d
	at := len(a.ge.p.Sprites)
	s.o.KeepMC = false
	s.apply(a)
	if a.modal != Modal(d) {
		t.Fatal("not back after the import")
	}
	a.ge.figure = 0
	d.unused = true
	tapOn("fg_s1_0")
	for k := 0; k < 2; k++ {
		id := "fg_p" + itoa(at+2*k)
		d.pick = 0
		tapOn(id)
	}
	if !a.ge.p.Hero.Pairs(a.ge.p.Sprites) {
		t.Error("no large figure")
	}
	d.unused = false
	shotTo(a, "fig_large")
	a.ge.figure = 2
	tapOn("fg_s0_0")
	d.put(a, 0, 0, at)
	d.put(a, d.row, d.slot, at+2)
	if en := a.ge.p.Enemies[1]; en.Size != game.SizeTall || en.Frames[game.DirRight][1] != at+3 || en.Second[game.DirRight][1] != at+2 {
		t.Errorf("large enemy: size %d %v %v", en.Size, en.Frames[game.DirRight], en.Second[game.DirRight])
	}
	shotTo(a, "fig_large2")
	a.closeModal(true)
	if a.modal != nil {
		t.Error("does not close")
	}
}
