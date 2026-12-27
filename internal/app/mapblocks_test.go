package app

import (
	"os"
	"testing"

	"c64jumprun/internal/charmap"
	"c64jumprun/internal/game"
)

// Colours of single cells, the colour brush, blocks with a name, pictures and a door, and the
// property brush of the game editor.
func TestCellColorsAndBlocks(t *testing.T) {
	a := newTestApp(t)
	a.setLang("de")
	defer a.setLang("en")
	a.gameNewGame(false, game.HUDBottom, 2, 2)
	a.gameApplyTemplate(tplAction)
	a.gameEditMap()
	a.Frame()
	m := a.mp
	m.sx, m.sy, m.zoom = 0, 0, 2
	cv := m.canvas
	at := func(x, y int) (int, int) { return cv.X + x*16 + 6, cv.Y + y*16 + 6 }
	c := m.p.At(3, 2)
	a.in.Keys = nil
	m.useColorBrush()
	m.penCol = 11
	x, y := at(3, 2)
	click(a, x, y)
	if m.p.CellColor(3, 2) != 11 || m.p.At(3, 2) != c {
		t.Fatalf("colour brush: %d, character %d", m.p.CellColor(3, 2), m.p.At(3, 2))
	}
	m.tool, m.ch, m.penCol = mapDraw, 70, 15
	x, y = at(4, 2)
	click(a, x, y)
	if m.p.CellColor(4, 2) != 15 || m.p.At(4, 2) != 70 {
		t.Fatal("drawn without its colour")
	}
	// copy and paste keep the colours
	m.sel, m.s0x, m.s0y, m.s1x, m.s1y = true, 3, 2, 4, 2
	m.copySel()
	m.pasteAt(8, 2)
	if m.p.CellColor(8, 2) != 11 || m.p.CellColor(9, 2) != 15 {
		t.Fatal("paste lost the colours")
	}
	// the whole area
	m.penCol = 5
	for i := 0; i < 5; i++ {
		m.p.SetWith(10+i, 4, 70, charmap.NoColor)
	}
	m.colorArea(12, 4, 5)
	if m.p.CellColor(10, 4) != 5 || m.p.CellColor(14, 4) != 5 {
		t.Fatal("area")
	}
	// a door block with three pictures
	m.p.SetTileSize(2, 3)
	m.block = m.p.AddTile([]uint16{70, 71, 70, 71, 70, 71})
	m.p.SetTileInfo(m.block, "Schleuse", 0)
	m.p.SetPhases(m.block, 3)
	m.p.Info(m.block).Door = true
	for i := 0; i < 6; i++ {
		m.p.SetPhaseCell(m.block, 1, i, 80, 7)
		m.p.SetPhaseCell(m.block, 2, i, m.p.Empty, charmap.NoColor)
	}
	m.phase = 1
	m.p.Stamp(m.block, 20, 10)
	openOnly(a, "mp.Pen", "mp.Char", "mp.BlockEd", "mp.Blocks")
	a.Resize(1360, 1000)
	a.Frame()
	a.Frame()
	shotIf(a, "mapblocks")
	a.closeMapEditor()
	p := a.ge.p
	if p.Map.CellColor(3, 2) != 11 || p.DoorBlockAt(21, 11) == nil || p.Map.TileName(m.block) != "Schleuse" {
		t.Fatal("the game did not get the changes")
	}
	// a door action takes the whole block; its settings too
	a.ge.kind, a.ge.tpl = game.ActDoor, game.Action{N: 2}
	a.gamePutAction(21, 11, false)
	n := 0
	for _, ac := range p.Actions {
		if ac.Kind == game.ActDoor && ac.X >= 20 && ac.X < 22 && ac.Y >= 10 && ac.Y < 13 {
			n++
		}
	}
	if n != 6 {
		t.Fatalf("%d door cells", n)
	}
	ac := p.ActionAt(20, 10)
	ac.Until = 5
	a.doorSame(ac, func(o *game.Action) { o.Until = 5 }, true)
	if p.ActionAt(21, 12).Until != 5 {
		t.Fatal("the cells of a door differ")
	}
	// the property brush on the map
	e := a.ge
	e.tool, e.propKind = geProp, game.PropDeath
	e.selX = -1
	a.Frame()
	e.sx, e.sy, e.zoom = 0, 0, 2
	click(a, e.canvas.X+4*16+6, e.canvas.Y+2*16+6)
	if p = e.p; p.Map.Prop(70) != game.PropDeath {
		t.Fatal("property brush")
	}
	e.tool, e.selX, e.selY = geSelect, 20, 10
	openOnly(a, "ge.Props")
	a.Frame()
	a.Frame()
	shotIf(a, "doorpanel")
}

func shotIf(a *App, name string) {
	if d := os.Getenv("SHOTS"); d != "" {
		shotApp(a, d+"/"+name+".png")
	}
}

// The welcome and the new game dialog have room for all of their text in every language.
func TestDialogHeights(t *testing.T) {
	a := newTestApp(t)
	defer a.setLang("en")
	for _, l := range Languages {
		a.setLang(l.Code)
		a.modal = &welcomeDialog{}
		a.Frame()
		shotIf(a, "welcome_"+l.Code)
		a.modal = &newGameDialog{}
		a.Frame()
		shotIf(a, "newgame_"+l.Code)
	}
}
