package game

import "testing"

// objLevel: things in the start room (rows counted there).
func objLevel(kind int, as ...Action) *Project {
	p := level(kind)
	for _, a := range as {
		a.Y += 20
		p.SetAction(a)
	}
	return p
}

// closeDialog presses fire until the dialog is gone.
func (p *play) closeDialog() {
	p.t.Helper()
	for i := 0; i < 10 && p.b("dlg") != 0; i++ {
		p.hold(0, 4)
		p.hold(fire, 3)
	}
	p.hold(0, 4)
	if p.b("dlg") != 0 {
		p.t.Fatal("the dialog stays open")
	}
}

// screen character of a cell of the room
func (p *play) cell(x, y int) int {
	fox, foy := FieldOrigin(p.p.HUD.Pos)
	return int(p.m.RAM[0xc000+(foy+y)*40+fox+x])
}

// A computer: touching does nothing, down uses it (without ducking), only when it is its turn; a
// hint says what comes first; afterwards it looks different.
func TestUseStory(t *testing.T) {
	for _, kind := range []int{DemoAction, DemoPlatform, DemoAdventure} {
		p := objLevel(kind,
			Action{X: 5, Y: 17, Kind: ActStory, N: 1, Use: true, Change: true, After: chKey},
			Action{X: 20, Y: 17, Kind: ActStory, N: 2, Use: true},
			Action{X: 24, Y: 17, Kind: ActDoor, N: 2})
		p.Story[0], p.Story[1] = "THE FIRST", "THE SECOND"
		p.Hints[0], p.Hint = "THE COMPUTER ON THE LEFT COMES FIRST", "NOT YET"
		q := startGame(t, p)
		q.set(20*8+4, ground)
		q.hold(0, 5)
		q.want("touch: no dialog", q.b("dlg"), 0)
		q.hold(down, 3)
		q.want("not its turn: a hint", q.b("dlg"), 1)
		q.want("story", q.b("story"), 0)
		q.want("the hint of story point 1", q.b("dlgq"), 0)
		if kind == DemoAdventure {
			q.hold(down, 3)
			q.shot("hint")
		}
		q.closeDialog()
		q.set(5*8+4, ground)
		q.hold(0, 5)
		before := q.cell(5, 17)
		q.hold(down, 12) // (the room is drawn again)
		q.want("dialog", q.b("dlg"), 1)
		q.want("story", q.b("story"), 1)
		q.m.Joy, q.m.Fire = down&15, false
		for i := 0; i < 6 && q.b("dlg") != 0; i++ { // down stays pressed: he does not duck
			q.hold(down|fire, 3)
			q.hold(down, 4)
		}
		q.want("closed", q.b("dlg"), 0)
		q.want("does not duck while down is held", q.b("low"), 0)
		if q.cell(5, 17) == before {
			t.Error("the computer looks as before")
		}
		q.hold(0, 5)
		q.hold(down, 3) // again: the dialog once more
		q.want("again", q.b("dlg"), 1)
		q.closeDialog()
		q.set(12, ground) // elsewhere down ducks
		q.hold(0, 5)
		q.hold(down, 5)
		q.want("ducks elsewhere", q.b("low"), 1)
		q.hold(0, 5)
		q.set(20*8+4, ground)
		q.hold(0, 5)
		q.hold(down, 12)
		q.want("the second", q.b("story"), 2)
		q.closeDialog()
		q.hold(right, 60)
		if q.x() < 26*8 {
			t.Errorf("the door is still closed: x %d", q.x())
		}
	}
}

// Without a hint nothing happens, as before.
func TestNoHint(t *testing.T) {
	p := objLevel(DemoAction, Action{X: 5, Y: 17, Kind: ActStory, N: 2, Use: true}, Action{X: 7, Y: 17, Kind: ActStory, N: 1})
	p.Hint = ""
	q := startGame(t, p)
	q.set(5*8-6, ground)
	q.hold(0, 5)
	q.hold(down, 3)
	q.want("nothing", q.b("dlg"), 0)
	q.want("story", q.b("story"), 0)
}

// A touch hint of a wide object comes once, not over and over while he stands there.
func TestTouchHintOnce(t *testing.T) {
	p := objLevel(DemoAction,
		Action{X: 18, Y: 17, Kind: ActSwitch, N: 3, Need: 1}, Action{X: 19, Y: 17, Kind: ActSwitch, N: 3, Need: 1},
		Action{X: 5, Y: 17, Kind: ActStory, N: 1})
	p.Hint = "NOT YET"
	q := startGame(t, p)
	q.set(18*8, ground)
	q.hold(0, 5)
	q.want("a hint", q.b("dlg"), 1)
	q.closeDialog()
	q.hold(0, 60)
	q.want("not again", q.b("dlg"), 0)
	q.hold(right, 6)
	q.want("not again in the next cell", q.b("dlg"), 0)
	q.want("switch", q.b("swon"), 0)
	q.set(230, ground)
	q.hold(0, 30)
	q.poke("story", 1)
	q.set(18*8, ground)
	q.hold(0, 5)
	q.want("switch on", q.b("swon"), 4)
	q.want("no hint", q.b("dlg"), 0)
}

func TestStation(t *testing.T) {
	st := func(x, y int) Action {
		return Action{X: x, Y: y, Kind: ActStation, Fill: FillEnergy | FillGrenades | FillAmmo, Once: true, Change: true, After: chSpike}
	}
	p := objLevel(DemoAction, st(18, 17), st(18, 16), st(19, 17), st(19, 16),
		Action{X: 5, Y: 17, Kind: ActStation, Fill: FillEnergy, Use: true}, Action{X: 24, Y: 17, Kind: ActAmmo})
	p.Hero.Ammo, p.Hero.AmmoStart, p.Hero.AmmoAdd = true, 5, 7
	q := startGame(t, p)
	q.set(100-60, ground)
	q.hold(0, 20)
	q.want("ammunition at the start", q.b("ammo"), 5)
	for i := 0; i < 9; i++ { // straight up into the air
		q.hold(fire, 2)
		q.hold(0, 25)
	}
	q.want("all shots gone", q.b("ammo"), 0)
	q.want("no more shots", q.obj("oact", 7), 0)
	q.poke("energy", 10)
	q.poke("grenn", 0)
	q.set(5*8+4, ground)
	q.hold(0, 5)
	q.want("waits for down", q.b("energy"), 10)
	q.hold(down, 3)
	q.want("full", q.b("energy"), p.Energy)
	q.want("only energy", q.b("ammo"), 0)
	q.poke("energy", 9)
	q.hold(0, 3)
	q.hold(down, 3)
	q.want("again and again", q.b("energy"), p.Energy)
	q.hold(0, 5)
	q.set(18*8+4, ground)
	q.hold(0, 5)
	q.want("ammunition (at least a pickup)", q.b("ammo"), 7)
	q.want("grenades", q.b("grenn"), p.Hero.GrenStart)
	if a, b := q.cell(18, 16), q.cell(19, 17); a != b {
		t.Errorf("the station looks %d, %d", a, b)
	}
	q.shot("station")
	q.poke("ammo", 1)
	q.hold(right, 10)
	q.want("works once, all its cells together", q.b("ammo"), 1)
	q.set(24*8+4, ground)
	q.hold(0, 5)
	q.want("picked up", q.b("ammo"), 8)
}

// The storyline of the adventure template from the first hint to the end.
func TestAdventureStory(t *testing.T) {
	for pos := HUDTop; pos <= HUDLeft; pos++ {
		p := Demo(DemoAdventure, false, pos, 2, 2)
		fw, fh := FieldSize(pos)
		q := startGame(t, p)
		goTo := func(k, n int) {
			t.Helper()
			for _, a := range p.Actions {
				if a.Kind != k || n > 0 && a.N != n {
					continue
				}
				sx, sy := p.SectionOf(a.X, a.Y)
				q.poke("secn", sy*2+sx)
				q.m.RAM[q.n["secx"]], q.m.RAM[q.n["secy"]] = byte(sx), byte(sy)
				x, y := (a.X-sx*fw)*8+4, (a.Y-sy*fh)*8+8
				if k == ActStory { // the upper cell of the computer
					y += 8
				}
				// through a save point: the engine draws the room
				q.poke("rcp", 1)
				q.poke("rsec", sy*2+sx)
				q.m.RAM[q.n["rpxl"]], q.m.RAM[q.n["rpxh"]] = byte(x), byte(x>>8)
				q.poke("rpy", y+32)
				q.poke("lives", 9)
				q.poke("dead", 1)
				q.hold(0, 25)
				return
			}
			t.Fatal("not on the map")
		}
		goTo(ActGoal, 0)
		q.hold(down, 12)
		q.want("the exit: a hint", q.b("dlg"), 1)
		q.shot("exit" + itoaT(pos))
		q.closeDialog()
		q.poke("story", 1) // (the stranger)
		goTo(ActStory, 2)
		q.shot("computer" + itoaT(pos))
		q.hold(down, 14)
		q.want("the computer", q.b("story"), 2)
		q.closeDialog()
		q.hold(0, 10)
		q.shot("computer_on" + itoaT(pos))
		goTo(ActGoal, 0)
		q.hold(down, 3)
		q.want("won", q.b("gstate"), 2)
	}
}

// A door to enter: down at the goal leads to the start, down there back.
func TestUseDoor(t *testing.T) {
	p := objLevel(DemoAdventure, Action{X: 5, Y: 17, Kind: ActGoal, N: 2, Target: 2, Use: true, Need: 1},
		Action{X: 20, Y: 17, Kind: ActStory, N: 1})
	p.Hint = "LOCKED"
	p.SetAction(Action{X: 50, Y: 37, Kind: ActStart, N: 2, Target: 2, Use: true})
	q := startGame(t, p)
	q.set(5*8+4, ground)
	q.hold(0, 5)
	q.hold(down, 3)
	q.want("locked", q.b("dlg"), 1)
	q.closeDialog()
	q.want("room", q.b("secn"), 2)
	q.poke("story", 1)
	q.hold(down, 3)
	q.want("through the door", q.b("secn"), 3)
	q.hold(down, 20)
	q.want("stays there", q.b("secn"), 3)
	q.hold(0, 5)
	q.hold(down, 3)
	q.want("and back", q.b("secn"), 2)
}
