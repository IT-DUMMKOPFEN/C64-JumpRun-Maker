package game

import "testing"

// bossGame: the player beside the boss in the upper left room.
func bossGame(t *testing.T, change func(p *Project)) *play {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	for i := range p.Actions {
		if a := &p.Actions[i]; a.Kind == ActStart {
			a.X, a.Y = 28, 17
		}
	}
	if change != nil {
		change(p)
	}
	return startGame(t, p)
}

// The boss: four sprites side by side and on top of each other, his energy in the HUD; defeated he
// counts as a story point and does not come back.
func TestBoss(t *testing.T) {
	q := bossGame(t, nil)
	ty := 5
	q.want("the boss", q.obj("otyp", 1), ty)
	q.poke("invul", 200)
	q.hold(0, 4)
	q.want("stands on the ground", q.efeet(1), ground)
	if w, h := q.obj("tbx1", ty)-q.obj("tbx0", ty), q.obj("tby1", ty)-int(int8(q.obj("tby0", ty))); w < 36 || h < 38 {
		t.Errorf("his body: %d × %d", w, h)
	}
	n := 0
	for i := 0; i < q.b("nvis"); i++ {
		if q.obj("vo", i)&63 == 1 {
			n++
		}
	}
	q.want("sprites of the boss", n, 4)
	bar := func() int { // pixels
		s := 0
		for x := 0; x < 8; x++ {
			s += int(q.m.RAM[0xc000+24*40+11+x]) - 0xf0
		}
		return s
	}
	q.want("the bar is full", bar(), 64)
	q.shot("boss")
	for f := 0; f < 60; f++ {
		q.poke("invul", 200)
		q.hold(0, 1)
	}
	q.shot("boss2")
	q.set(12, ground) // far away, looking at him
	for q.obj("ohp", 1) > 10 {
		q.m.RAM[q.n["ohp"]+1]--
	}
	q.poke("hdirty", 1)
	q.poke("invul", 200)
	q.hold(0, 3)
	q.want("half the bar", bar(), 32)
	// shots
	q.m.RAM[q.n["ohp"]+1] = 2
	for f := 0; f < 900 && q.obj("oact", 1) == 1; f++ {
		q.poke("invul", 200)
		q.poke("ammo", 50)
		if f%40 == 0 {
			q.set(16*8, ground)
			q.poke("pside", 0)
		}
		if f%40 > 5 {
			q.hold(fire, 1)
		} else {
			q.hold(0, 1)
		}
	}
	q.want("defeated", q.obj("oact", 1), 0)
	q.hold(0, 20)
	q.want("counts as story point", q.b("story"), 1)
	q.want("its dialog", q.b("dlg"), 1)
	q.closeDialog()
	q.want("score", int(q.m.RAM[q.n["score"]+1]), 0x20)
	q.set(230, ground) // out and in again
	q.poke("rcp", 1)
	q.poke("rsec", 0)
	q.poke("rpxl", 100)
	q.poke("rpxh", 0)
	q.poke("rpy", ground+32)
	q.poke("lives", 5)
	q.poke("dead", 1)
	q.hold(0, 30)
	q.want("he does not come back", q.obj("oact", 1), 0)
	q.shot("boss3")
}

// Mirrored, the halves of a 2 × 2 figure change places.
func TestBossMirror(t *testing.T) {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	g := &gen{p: p, rep: &Report{}, local: map[uint16]byte{}, sprIdx: map[int]int{}}
	f, s := g.enemyFrames(&p.Enemies[4], allDirs)
	r, l := DirRight*4, DirLeft*4
	for _, c := range [][2]int{{f[l], s[0][r]}, {s[0][l], f[r]}, {s[1][l], s[2][r]}, {s[2][l], s[1][r]}} {
		a, b := g.sprList[c[0]-ptr0], g.sprList[c[1]-ptr0]
		b.FlipH()
		if a.Data != b.Data {
			t.Error("not the mirrored half")
		}
	}
}

// Colours that change: in their cells, not where something else is by now.
func TestColorAnim(t *testing.T) {
	for _, multi := range []bool{false, true} {
		p := Demo(DemoPlatform, multi, HUDBottom, 2, 2)
		p.Map.Set(5, 25, chKey)
		p.Map.Set(7, 25, chKey)
		p.Map.SetColAnim(chKey, []byte{2, 5, 7}, 10)
		q := startGame(t, p)
		col := func(x int) int { return int(q.m.Color[5*40+x]) & 15 }
		seen := map[int]int{}
		for f := 0; f < 90; f++ {
			q.hold(0, 1)
			seen[col(5)]++
			if f == 50 {
				q.m.RAM[0xc000+5*40+7] = 0
				q.m.Color[5*40+7] = 1
			}
			if f < 50 {
				q.want("both cells", col(5), col(7))
			} else {
				q.want("another character keeps its colour", col(7), 1)
			}
		}
		if len(seen) != 3 || seen[2] < 20 || seen[5] < 20 || seen[7] < 20 {
			t.Errorf("colours seen: %v", seen)
		}
	}
}

// A room full of changing colours and the boss: the game keeps its speed (nearly).
func TestBossSpeed(t *testing.T) {
	q := bossGame(t, func(p *Project) {
		for i := 0; i < MaxColorCells; i++ {
			p.Map.Set(8+i%30, 2+i/30, chKey)
		}
		p.Map.SetColAnim(chKey, []byte{2, 7}, 5)
	})
	late := 0
	for f := 0; f < 200; f++ {
		q.poke("invul", 200)
		q.poke("ammo", 90)
		q.poke("energy", 60)
		q.m.Joy, q.m.Fire = []byte{right, 0, up | left, left}[f/50], f/10%2 == 0
		for q.m.Line() != 245 {
			q.m.CPU.Step()
		}
		if q.b("ready") == 0 {
			late++
		}
		for q.m.Line() == 245 {
			q.m.CPU.Step()
		}
	}
	t.Logf("%d of 200 frames late", late)
	if late > 20 {
		t.Error("too slow")
	}
}
