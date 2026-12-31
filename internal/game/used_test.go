package game

import "testing"

// Only the sprites the game shows go into the program.
func TestUsedSprites(t *testing.T) {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	all, rep, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	before := rep.Sprites
	used := p.UsedSprites()
	if len(used) == 0 || len(used) > len(p.Sprites) {
		t.Fatalf("%d of %d used", len(used), len(p.Sprites))
	}
	for i := 0; i < 50; i++ { // imported, but nobody has them
		s := p.Sprites[0]
		s.Data[0] = byte(i + 1)
		p.Sprites = append(p.Sprites, s)
	}
	if prg, rep, err := p.PRG(); err != nil || rep.Sprites != before || len(prg) != len(all) {
		t.Errorf("unused sprites are exported: %d → %d, %v", before, rep.Sprites, err)
	}
	// an enemy type that is nowhere on the map
	var typ int
	for i := len(p.Actions) - 1; i >= 0; i-- {
		if p.Actions[i].Kind == ActEnemy {
			typ = p.Actions[i].Enemy
			break
		}
	}
	for i := len(p.Actions) - 1; i >= 0; i-- {
		if p.Actions[i].Kind == ActEnemy && p.Actions[i].Enemy == typ {
			p.Actions = append(p.Actions[:i], p.Actions[i+1:]...)
		}
	}
	prg, rep, err := p.PRG()
	if err != nil || rep.Sprites >= before || len(prg) >= len(all) {
		t.Errorf("the sprites of a type that is not there: %d → %d, %d → %d bytes, %v", before, rep.Sprites, len(all), len(prg), err)
	}
	t.Logf("%d of %d sprites, %d → %d", len(used), len(p.Sprites), before, rep.Sprites)
	// no shots: the shot is not there either
	p.Hero.Control = CtrlJump
	if n := len(p.UsedSprites()); n >= len(used) {
		t.Error("shooting poses are exported without shots")
	}
	// all enemy sprites used are those of the types on the map, in both directions
	want := p.needs()
	for i := range p.Enemies {
		if want.dirs[i] == 0 {
			continue
		}
		if f := p.Enemies[i].Frames[DirRight][0]; f >= 0 && !p.UsedSprites()[f] {
			t.Errorf("enemy %d has lost his pictures", i+1)
		}
	}
}

// Blocks of different sizes move in the game, each with its own size.
func TestBlockSizes(t *testing.T) {
	p := level(DemoAction)
	m := p.Map
	mk := func(w, h int, c uint16) int {
		l := make([]uint16, w*h)
		for i := range l {
			l[i] = c
		}
		k := m.AddTileOf(w, h, l)
		m.SetPhases(k, 2)
		m.SetPhaseTime(k, 0, 5)
		m.SetPhaseTime(k, 1, 30)
		for i := range l {
			m.SetPhaseCell(k, 1, i, c+1, 255)
		}
		return k
	}
	m.SetCount(256)
	for c := 240; c < 244; c++ {
		m.Chars[c] = [8]byte{byte(c), 1, 2, 3, 4, 5, 6, 7}
	}
	a, b := mk(5, 2, 240), mk(2, 3, 242)
	m.Stamp(a, 10, 20+2)
	m.Stamp(b, 20, 20+3)
	q := startGame(t, p)
	q.hold(0, 40)
	seen := false
	for f := 0; f < 80 && !seen; f++ {
		q.hold(0, 1)
		at := func(x, y int) byte { return q.m.RAM[0xc000+(y+0)*40+x] }
		full := func(x, y, w, h int) bool {
			c := at(x, y)
			for i := 0; i < w*h; i++ {
				if at(x+i%w, y+i/w) != c {
					return false
				}
			}
			return at(x+w, y) != c && at(x, y+h) != c
		}
		seen = q.obj("blph", 0) == 1 && q.obj("blph", 1) == 1 && full(10, 2, 5, 2) && full(20, 3, 2, 3)
	}
	if !seen {
		t.Error("the blocks do not change with their size")
	}
	q.shot("blocksizes")
}
