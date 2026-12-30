package app

import (
	"os"
	"testing"

	"c64jumprun/internal/charmap"
	"c64jumprun/internal/game"
)

const sheetData = "../sheet/testdata/"

func shotTo(a *App, name string) {
	if d := os.Getenv("SHOTS"); d != "" {
		a.Frame()
		a.Frame()
		shotApp(a, d+"/"+name+".png")
	}
}

// openOnly folds all sections of the game editor but one.
func (a *App) openOnly(keys ...string) {
	if a.collapsed == nil {
		a.collapsed = map[string]bool{}
	}
	for _, s := range filmSections {
		a.collapsed[s] = true
	}
	for _, k := range keys {
		a.collapsed[k] = false
	}
}

func TestImportSheets(t *testing.T) {
	a := newTestApp(t)
	defer tr.setLanguage(tr.lang)
	tr.setLanguage("de")
	p := a.ge.p
	was := len(p.Sprites)
	for i, f := range []struct {
		name string
		use  int
	}{{"heroine2", 1}, {"worker2", 2}, {"robot2", 3}, {"robot1", 4}, {"hires", 0}} {
		pic := a.readPic(sheetData + f.name + ".png")
		if pic == nil {
			t.Fatal(f.name)
		}
		at := len(p.Sprites)
		a.openSheet(pic)
		d := a.modal.(*sheetDialog)
		a.Frame()
		if !d.tool() {
			t.Fatalf("%s: rows not recognised, layout %d", f.name, d.o.Layout)
		}
		d.use = f.use
		if i == 0 && d.o.KeepMC {
			d.o.KeepMC = false
		}
		shotTo(a, "imp_"+f.name)
		d.apply(a)
		if a.modal != nil || len(p.Sprites) <= at || a.ge.sprSel != at {
			t.Fatalf("%s: not imported behind the others", f.name)
		}
		t.Log(f.name, at, len(p.Sprites))
	}
	if !p.Hero.Pairs(p.Sprites) || p.Hero.Poses[game.PoseRun][0] < was {
		t.Error("the player has not got his pictures")
	}
	for i, size := range []int{int(game.SizeTall), int(game.SizeTall), int(game.SizeOne)} {
		if int(p.Enemies[i].Size) != size || p.Enemies[i].Frames[game.DirRight][0] < was {
			t.Errorf("enemy %d: size %v", i+1, p.Enemies[i].Size)
		}
	}
	a.openOnly("ge.Figures")
	a.ge.figure = 0
	shotTo(a, "after_hero")
	a.ge.figure = 1
	shotTo(a, "after_enemy")
	a.ge.sprSel = p.Hero.Poses[game.PoseRun][0]
	a.gameEditSprites()
	if !a.spr.groupActive() || a.spr.dirty {
		t.Error("the figure is not edited as one picture")
	}
	shotTo(a, "after_edit")
	a.closeSprites()
	a.ge.doUndo()
}

func TestImportTiles(t *testing.T) {
	a := newTestApp(t)
	defer tr.setLanguage(tr.lang)
	tr.setLanguage("de")
	var d *tileDialog
	for i, n := range []string{"stone", "wood", "ladder", "barrel", "terrain"} {
		pic := a.readPic(sheetData + n + ".png")
		if i == 0 {
			a.openTiles(pic)
			d = a.modal.(*tileDialog)
			d.keep = false
		} else {
			d.add(a, pic)
		}
	}
	shotTo(a, "tiles")
	if !d.toMC || !d.blocksOK(a) || !d.block {
		t.Error("no multicolour or no blocks")
	}
	d.apply(a)
	if !a.mp.p.Multi || !a.mp.open || !a.mp.pasting || a.mp.clip == nil {
		t.Fatal("nothing to stamp")
	}
	n := len(d.plan.fresh)
	t.Log("new", n, "miss", d.plan.miss)
	a.mp.pasteAt(4, 4)
	shotTo(a, "tiles_map")
	// once more: all is there
	a.openTiles(a.readPic(sheetData + "stone.png"))
	d = a.modal.(*tileDialog)
	d.keep = true
	d.update(a)
	if len(d.plan.fresh) != 0 {
		t.Errorf("%d characters twice", len(d.plan.fresh))
	}
	a.modal = nil
	a.openTiles(a.readPic(sheetData + "fan.png"))
	d = a.modal.(*tileDialog)
	if d.frames[0] != 4 {
		t.Errorf("fan: %d pictures", d.frames[0])
	}
	shotTo(a, "fan")
	d.apply(a)
	shotTo(a, "fan_map")
	if d.blocksOK(a) != true || !a.mp.p.Alive(len(a.mp.p.Tiles)-1) {
		t.Error("the fan is not a moving block")
	}
	a.mp.pasteAt(10, 4)
	shotTo(a, "fan_stamped")
	a.closeMapEditor()
	if m := a.ge.p.Map; !m.Multi || len(m.Tiles) != 6+6 {
		t.Errorf("not in the game: %v, %d blocks", m.Multi, len(m.Tiles))
	}
	for c := 0; c < charmap.FontChars; c++ {
		if _, ok := d.plan.fresh[uint16(c)]; ok {
			t.Error("a letter was overwritten")
		}
	}
}
