package app

import (
	"os"
	"strings"
	"testing"
	"time"

	"c64jumprun/internal/c64"

	"c64jumprun/internal/game"
)

// click: a left click at (x, y) as the host sends it (press, then release in the next frame).
func click(a *App, x, y int) {
	a.in.MX, a.in.MY = x, y
	a.Frame()
	a.in.Pressed[0], a.in.Down[0] = true, true
	a.Frame()
	a.in.Down[0], a.in.Released[0] = false, true
	a.Frame()
	a.RunDeferred()
	a.Frame()
}

func openOnly(a *App, sections ...string) {
	a.collapsed = map[string]bool{}
	for _, s := range []string{"ge.Game", "ge.Memory", "ge.Props", "ge.Sprites", "ge.CharProps", "ge.Move", "ge.Figures", "ge.Story", "ge.Dialog", "ge.Pick", "ge.Sounds", "ge.Media", "ge.Build", "ge.HUDPos", "ge.HUDFields", "ge.HUDChars"} {
		a.collapsed[s] = true
	}
	for _, s := range sections {
		a.collapsed[s] = false
	}
	a.Frame()
	a.Frame()
}

// Sprites for the figures: sprite first, then the place – and the place first, then the sprite.
func TestFigureSprites(t *testing.T) {
	a := newTestApp(t)
	a.gameApplyTemplate(tplAction)
	a.ge.p.Hero.Poses[game.PoseStand] = nil
	openOnly(a, "ge.Figures")
	pick, ok := a.ui.marks["ge_sprpick"]
	if !ok {
		t.Fatal("no sprite picker")
	}
	slot := a.ui.marks["ge_ps0_0"].r // standing, picture 1
	if slot.W < 48 {
		t.Fatalf("places too small: %+v", slot)
	}
	pose := func(k int) int {
		if l := a.ge.p.Hero.Poses[game.PoseStand]; k < len(l) {
			return l[k]
		}
		return -1
	}
	// the place first
	click(a, slot.X+10, slot.Y+10)
	click(a, pick.r.X+30*3+10, pick.r.Y+10) // sprite 3
	if got := pose(0); got != 3 {
		t.Fatalf("place first: frame = %d, want 3", got)
	}
	// the sprite first
	click(a, pick.r.X+30+10, pick.r.Y+10) // sprite 1
	s2 := a.ui.marks["ge_ps0_1"].r
	click(a, s2.X+10, s2.Y+10)
	if got := pose(1); got != 1 {
		t.Fatalf("sprite first: frame = %d, want 1", got)
	}
}

// A replacement character takes the colour of the character on the map and is shown.
func TestPickupChar(t *testing.T) {
	a := newTestApp(t)
	a.gameApplyTemplate(tplAction)
	openOnly(a, "ge.Pick")
	r := a.ui.marks["ge_pickchars"].r
	cell := r.W / 10
	click(a, r.X+5*cell+cell/2, r.Y+cell/2) // character 5
	p := a.ge.p
	if p.EnergyChar != 5 || p.EnergyColor != p.Map.Colors[5]&15 {
		t.Fatalf("energy char %d colour %d, want 5 / %d", p.EnergyChar, p.EnergyColor, p.Map.Colors[5]&15)
	}
}

// Changes in the linked character editor reach the map at once.
func TestCharsLive(t *testing.T) {
	a := newTestApp(t)
	a.gameApplyTemplate(tplAction)
	a.Frame()
	c := int(a.ge.p.Map.Map[0])
	a.gameEditChars()
	a.fnt.cur = c
	a.Frame()
	cv := a.fnt.canvas
	before := a.ge.p.Map.Chars[c]
	click(a, cv.X+cv.W/2+3, cv.Y+cv.H/2+3)
	if !a.fnt.open {
		t.Fatal("editor closed")
	}
	if a.ge.p.Map.Chars[c] == before {
		t.Fatal("the map did not get the change while the editor is open")
	}
	a.closeFontEditor()
	if a.ge.p.Map.Chars[c] == before || a.status != T("Changes taken into the game (undo: Ctrl+Z)") {
		t.Fatalf("after closing: %q", a.status)
	}
}

type askHost struct {
	nullHost
	asks *int
}

func (h askHost) Ask(string, string) int { *h.asks++; return 1 }

// The editors always work on the game: opening one again after changes asks nothing, and the
// game keeps the changes. The game editor's Tools menu has one entry per editor.
func TestEditorsNoQuestions(t *testing.T) {
	a := newTestApp(t)
	n := 0
	a.host = askHost{asks: &n}
	a.gameApplyTemplate(tplAction)
	n0 := len(a.ge.p.Sprites)
	for round := 0; round < 3; round++ {
		a.gameEditSprites()
		a.spr.edit(func(s *c64.Sprite) { s.Invert() })
		a.spr.addSprite(false)
		a.closeSprites()
		a.gameEditChars()
		a.fnt.push()
		a.fnt.f.Data[8] ^= 0xFF
		a.closeFontEditor()
	}
	if n != 0 {
		t.Fatalf("%d questions", n)
	}
	if len(a.ge.p.Sprites) != n0+3 {
		t.Fatalf("%d sprites in the game", len(a.ge.p.Sprites))
	}
	for _, mn := range a.gameMenus() {
		for _, it := range mn.Items {
			if strings.Contains(it.Label, "own files") {
				t.Errorf("menu item %q", it.Label)
			}
		}
	}
}

// Every template makes a game that builds and starts, in all HUD positions and both modes.
func TestTemplates(t *testing.T) {
	for _, mc := range []bool{false, true} {
		for pos := 0; pos < 4; pos++ {
			for tpl := 1; tpl < tplCount; tpl++ {
				a := newTestApp(t)
				a.gameNewGame(mc, pos, 2, 2)
				a.gameApplyTemplate(tpl)
				p := a.ge.p
				if len(p.Sprites) == 0 || len(p.Hero.Poses[game.PoseStand]) == 0 {
					t.Fatalf("template %d: no figures", tpl)
				}
				if _, _, err := p.PRG(); err != nil {
					t.Fatalf("mc %v hud %d template %s: %v", mc, pos, tplNames[tpl], err)
				}
				if p.Map.Multi != mc || p.HUD.Pos != pos {
					t.Fatal("mode or HUD changed by the template")
				}
			}
		}
	}
}

// The check lists the problems of a new game, a click on a problem shows its place.
func TestCheckDialog(t *testing.T) {
	a := newTestApp(t)
	a.gameNewGame(false, game.HUDBottom, 2, 2)
	a.ge.p.Actions = append(a.ge.p.Actions, game.Action{X: 50, Y: 5, Kind: game.ActLock, N: 2})
	a.gameCheck("prg")
	d, ok := a.modal.(*checkDialog)
	if !ok || len(d.probs) == 0 {
		t.Fatal("no check dialog")
	}
	a.Frame()
	a.closeModal(false)
	a.gameShowCell(50, 5)
	if a.ge.selX != 50 || a.ge.section != 1 {
		t.Fatalf("cell not shown: sel %d section %d", a.ge.selX, a.ge.section)
	}
	for _, q := range d.probs {
		if s := problemText(q); s == "" || strings.Contains(s, "%!") {
			t.Errorf("bad text %q", s)
		}
	}
}

// The templates make games without serious problems.
func TestTemplatesCheck(t *testing.T) {
	for tpl := 1; tpl < tplCount; tpl++ {
		a := newTestApp(t)
		a.gameNewGame(false, game.HUDBottom, 3, 2)
		a.gameApplyTemplate(tpl)
		for _, q := range a.ge.p.Check() {
			if q.Error {
				t.Errorf("%s: %s", tplNames[tpl], q.String())
			}
			t.Logf("%s: %s", tplNames[tpl], q.String())
		}
	}
}

// A character becomes a ladder with one click, for all its cells.
func TestCharProps(t *testing.T) {
	a := newTestApp(t)
	a.gameApplyTemplate(tplPlatform)
	openOnly(a, "ge.CharProps")
	e := a.ge
	e.tool, e.selX, e.selY = geSelect, 5, 18+20 // the grass of the start room
	a.Frame()
	c := e.p.Map.At(5, 38)
	if e.propChar != int(c) || e.p.Map.Prop(c) != game.PropWall {
		t.Fatalf("character %d (cell %d) property %d", e.propChar, c, e.p.Map.Prop(c))
	}
	r := a.ui.marks["ge_prop3"].r
	click(a, r.X+30, r.Y+8)
	if a.ge.p.Map.Prop(c) != game.PropLadder || a.ge.p.CellKind(7, 38) != game.ActLadder {
		t.Fatal("no ladder")
	}
	e.doUndo()
	if a.ge.p.Map.Prop(c) != game.PropWall {
		t.Fatal("undo")
	}
}

// Every number and choice of the movement keeps what is set.
func TestMovementPanel(t *testing.T) {
	a := newTestApp(t)
	a.gameApplyTemplate(tplAction)
	openOnly(a, "ge.Move")
	shotApp(a, os.Getenv("MV_SHOT"))
	for _, id := range []string{"ge_ctl1", "ge_fall1", "ge_back1"} {
		r := a.ui.marks[id].r
		if r.W == 0 {
			t.Fatalf("no %s", id)
		}
		click(a, r.X+8, r.Y+8)
	}
	h := a.ge.p.Hero
	if h.Control != game.CtrlJump || h.FallMode != game.FallEnergy || h.Back != game.BackRoom {
		t.Fatalf("%+v", h)
	}
	if _, _, err := a.ge.p.PRG(); err != nil {
		t.Fatal(err)
	}
	data, _ := a.ge.p.Marshal()
	q, err := game.Load(data)
	if err != nil || q.Hero.Back != game.BackRoom || q.Map.Prop(64) != game.PropWall {
		t.Fatalf("saved and loaded: %v", err)
	}
}

// Pictures of the program (SHOTS=<folder>).
func TestAppShots(t *testing.T) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		t.Skip()
	}
	a := newTestApp(t)
	for _, lang := range []string{"de", "en"} {
		a.setLang(lang)
		a.gameNewGame(false, game.HUDBottom, 2, 2)
		a.gameApplyTemplate(tplAction)
		openOnly(a, "ge.CharProps", "ge.Move")
		a.ge.tool, a.ge.selX, a.ge.selY = geSelect, 30, 25
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_map.png")
		openOnly(a, "ge.CharProps", "ge.Figures")
		a.ge.figure = 0
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_hero.png")
		a.ge.figure = 3
		a.ge.tpl.Kind, a.ge.kind = game.ActEnemy, game.ActEnemy
		a.ge.tool = gePaint
		openOnly(a, "ge.Props", "ge.Figures")
		a.collapsed["ge.Act"], a.collapsed["ge.CharProps"] = true, true
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_enemy.png")
		save := a.ge.p
		a.ge.p = game.Demo(game.DemoAdventure, false, game.HUDBottom, 2, 2)
		for _, ac := range a.ge.p.Actions {
			if ac.Kind == game.ActStory {
				a.ge.selX, a.ge.selY, a.ge.storyN = ac.X, ac.Y, 1
				break
			}
		}
		a.ge.tool, a.ge.storyFor, a.ge.hintFor = geSelect, -1, -1
		a.ge.sx, a.ge.sy = 320, 160
		openOnly(a, "ge.Props", "ge.Story")
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_object.png")
		a.ge.selX, a.ge.kind, a.ge.tool = -1, game.ActStation, gePaint
		a.gameTplDefaults()
		openOnly(a, "ge.Props", "ge.Move")
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_station.png")
		a.ge.p, a.ge.tool = save, geSelect
		for _, ac := range a.ge.p.Actions {
			if ac.Kind == game.ActEnemy && ac.Beaten > 0 {
				a.ge.selX, a.ge.selY = ac.X, ac.Y
			}
		}
		a.ge.sx, a.ge.sy, a.ge.figure, a.ge.nameFor = 0, 0, 5, -1
		openOnly(a, "ge.Props", "ge.Figures")
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_boss.png")
		a.ge.propChar, a.ge.selX = 88, -1 // the sign of the exit
		openOnly(a, "ge.CharProps", "ge.Game")
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_anim.png")
		a.ge.tool = gePaint
		a.gameTest()
		d := a.modal.(*emuDialog)
		for i := 0; i < 80; i++ {
			d.last = d.last.Add(-40 * time.Millisecond)
			if i == 40 {
				a.KeyDown(KeyEnter, Mods{})
			}
			if i == 42 {
				a.KeyUp(KeyEnter, Mods{})
			}
			a.Frame()
		}
		shotApp(a, dir+"/app_"+lang+"_test.png")
		a.closeModal(false)
		a.modal = &newGameDialog{}
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_new.png")
		a.modal = &welcomeDialog{}
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_welcome.png")
		a.modal = nil
		a.openHelp("start")
		a.Frame()
		shotApp(a, dir+"/app_"+lang+"_help.png")
		a.closeModal(false)
	}
}
