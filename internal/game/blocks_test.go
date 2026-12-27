package game

import (
	"testing"

	"c64jumprun/internal/charmap"
)

// tile makes a block of 1 × 4 characters with n pictures (picture i shows character chars[i]).
func tile(p *Project, door bool, times []int, chars ...uint16) int {
	m := p.Map
	if m.TileW != 1 || m.TileH != 4 {
		m.SetTileSize(1, 4)
	}
	k := m.AddTile(make([]uint16, 4))
	m.SetPhases(k, len(chars))
	for i, c := range chars {
		for j := 0; j < 4; j++ {
			m.SetPhaseCell(k, i, j, c, charmap.NoColor)
		}
		m.SetPhaseTime(k, i, times[i])
	}
	m.Info(k).Door = door
	return k
}

func (p *play) color(x, y int) int {
	fox, foy := FieldOrigin(p.p.HUD.Pos)
	return int(p.m.Color[(foy+y)*40+fox+x]) & 15
}

// The same character in different colours, in every HUD position, hires and multicolour.
func TestCellColors(t *testing.T) {
	for pos := HUDTop; pos <= HUDLeft; pos++ {
		for _, multi := range []bool{false, true} {
			p := Demo(DemoPlatform, multi, pos, 2, 2)
			fw, fh := FieldSize(pos)
			for i := 0; i < 8; i++ {
				p.Map.SetWith(8+i, fh+3, chBrick, byte(i))
				p.Map.Set(8+i, fh+4, chBrick)
			}
			p.Map.SetWith(fw-1, fh, chBrick, 5)
			q := startGame(t, p)
			for i := 0; i < 8; i++ {
				q.want("own colour", q.color(8+i, 3), int(p.Map.ColorAt(8+i, fh+3)))
				q.want("colour of the character", q.color(8+i, 4), int(p.Map.Colors[chBrick]))
			}
			q.want("first cell", q.color(fw-1, 0), int(p.Map.ColorAt(fw-1, fh)))
			for y := 0; y < fh; y++ {
				for x := 0; x < fw; x++ {
					c := p.Map.At(x, y+fh)
					if p.Map.Chars[c] != [8]byte{} && p.Map.ColAnimOf(c) == nil {
						q.want("cell", q.color(x, y), int(p.Map.ColorAt(x, y+fh)))
					}
				}
			}
			if pos == HUDBottom && !multi {
				q.shot("cellcolors")
			}
		}
	}
}

// Steam: the pictures one after the other, each as long as it was set.
func TestBlockLoop(t *testing.T) {
	p := Demo(DemoPlatform, false, HUDBottom, 2, 2)
	k := tile(p, false, []int{10, 20, 300}, chKey, chBolt, chHeart)
	p.Map.Stamp(k, 6, 24)
	p.Map.Stamp(k, 30, 22)
	q := startGame(t, p)
	for i := 0; i < 400 && q.m.RAM[0xb320] != 0; i++ {
		q.hold(0, 1)
	}
	first := q.cell(6, 5)
	n := 0
	for ; q.cell(6, 5) == first && n < 20; n++ {
		q.hold(0, 1)
	}
	second := q.cell(6, 5)
	q.want("both", q.cell(30, 4), second)
	for n = 0; q.cell(6, 5) == second && n < 40; n++ {
		q.hold(0, 1)
	}
	if n < 18 || n > 21 {
		t.Errorf("second picture %d frames", n)
	}
	third := q.cell(6, 5)
	for n = 0; q.cell(6, 5) == third && n < 400; n++ {
		q.hold(0, 1)
	}
	if n < 295 || n > 302 {
		t.Errorf("third picture %d frames", n)
	}
	q.want("round", q.cell(6, 5), first)
}

// A door that opens and closes by itself: solid only while it is not open, never into the player.
func TestBlockDoor(t *testing.T) {
	p := objLevel(DemoAction)
	k := tile(p, true, []int{60, 5, 80}, chBrick, chKey, chBolt)
	p.Map.Stamp(k, 20, 34)
	q := startGame(t, p)
	q.set(17*8, ground)
	q.hold(right, 30)
	if q.x() > 20*8 {
		t.Fatalf("through the closed door: %d", q.x())
	}
	for i := 0; i < 90 && q.cell(20, 15) != q.cell(20, 14) || q.cell(20, 15) == 0; i++ {
		q.hold(0, 1)
	}
	open := q.b("bdn") - 1
	_ = open
	for i := 0; i < 200 && int(q.m.RAM[0xb320]) != 2; i++ {
		q.hold(0, 1)
	}
	q.want("open", int(q.m.RAM[0xb320]), 2)
	for i := 0; i < 60 && q.x() < 20*8+4; i++ {
		q.hold(right, 1)
	}
	q.hold(0, 150)
	q.want("waits for the player", int(q.m.RAM[0xb320]), 2)
	q.hold(right, 20)
	q.hold(0, 100)
	if int(q.m.RAM[0xb320]) == 2 && q.x() < 21*8 {
		t.Errorf("x %d", q.x())
	}
	if q.x() < 21*8 {
		t.Errorf("not through: %d", q.x())
	}
}

// A door block that follows the story: open from point 1, closed again from point 2.
func TestBlockStoryDoor(t *testing.T) {
	for _, block := range []bool{true, false} {
		p := objLevel(DemoAction, Action{X: 20, Y: 17, Kind: ActDoor, N: 1, Until: 2}, Action{X: 20, Y: 16, Kind: ActDoor, N: 1, Until: 2},
			Action{X: 20, Y: 15, Kind: ActDoor, N: 1, Until: 2}, Action{X: 20, Y: 14, Kind: ActDoor, N: 1, Until: 2},
			Action{X: 5, Y: 17, Kind: ActStory, N: 1}, Action{X: 28, Y: 17, Kind: ActStory, N: 2})
		if block {
			p.Map.Stamp(tile(p, true, []int{8, 8, 8}, chBrick, chKey, chBolt), 20, 34)
		}
		q := startGame(t, p)
		q.set(17*8, ground)
		q.hold(right, 40)
		if q.x() > 20*8 {
			t.Fatalf("through the closed door: %d", q.x())
		}
		q.set(5*8+4, ground)
		q.hold(0, 20)
		q.closeDialog()
		q.hold(0, 40)
		q.want("story", q.b("story"), 1)
		q.set(17*8, ground)
		q.hold(right, 45)
		if q.x() < 22*8 {
			t.Fatalf("block %v: still closed: %d", block, q.x())
		}
		q.set(28*8+4, ground)
		q.hold(0, 60)
		q.want("story", q.b("story"), 2)
		q.set(25*8, ground)
		q.hold(left, 60)
		if q.x() < 20*8 {
			t.Errorf("block %v: open again: %d", block, q.x())
		}
	}
	// open from the start, closed from point 1 on
	p := objLevel(DemoAction, Action{X: 20, Y: 17, Kind: ActDoor, N: 0, Until: 1}, Action{X: 20, Y: 16, Kind: ActDoor, N: 0, Until: 1}, Action{X: 20, Y: 15, Kind: ActDoor, N: 0, Until: 1})
	q := startGame(t, p)
	q.set(17*8, ground)
	q.hold(right, 45)
	if q.x() < 22*8 {
		t.Errorf("open from the start: %d", q.x())
	}
}

// Enemies that follow are always slower than the player; standing ones stand; a boss keeps the
// energy he has lost.
func TestEnemySpeeds(t *testing.T) {
	p := New()
	for sp := 4; sp <= 24; sp++ {
		p.Hero.Speed = sp
		if v := p.EnemySpeed(&Action{AI: AIGuard, Speed: 16}); v*2 >= sp && sp > 4 {
			t.Errorf("player %d/8, guard %d/4", sp, v)
		}
	}
	if v := p.EnemySpeed(&Action{AI: AIWalk, Speed: SpeedStand}); v != 0 {
		t.Error("does not stand")
	}
	p = enemyLevel(DemoAction, Action{X: 30, Y: 17, Enemy: 0, AI: AIGuard, Speed: SpeedStand})
	q := startGame(t, p)
	x := q.ex(1)
	q.hold(0, 60)
	q.want("stands", q.ex(1), x)
	b := bossGame(t, nil)
	b.m.RAM[b.n["ohp"]+1] = 12
	b.set(16*8, ground)
	for f := 0; f < 300 && b.obj("ohp", 1) > 9; f++ {
		b.poke("invul", 200)
		b.poke("ammo", 50)
		b.poke("pside", 0)
		if f%30 == 0 {
			b.set(b.ex(1)-40, ground)
		}
		b.hold(fire, 1)
	}
	hp := b.obj("ohp", 1)
	if hp >= 12 || hp == 0 {
		t.Fatalf("no hit: %d", hp)
	}
	b.room(2, 60, ground)
	b.room(0, 40, ground)
	b.want("the energy of the boss", b.obj("ohp", 1), hp)
}
