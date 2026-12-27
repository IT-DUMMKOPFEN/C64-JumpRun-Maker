package game

import "testing"

// room puts the player into a room through a save point, as after losing a life.
func (p *play) room(sec, x, y int) {
	p.poke("rcp", 1)
	p.poke("rsec", sec)
	p.poke("rpxl", x&255)
	p.poke("rpxh", x>>8)
	p.poke("rpy", y+32)
	p.poke("lives", 9)
	p.poke("dead", 1)
	p.hold(0, 25)
}

// Defeated enemies stay away until the next game (or come back, by option); the others are there.
func TestGone(t *testing.T) {
	for _, back := range []bool{false, true} {
		p := enemyLevel(DemoAction, Action{X: 25, Y: 17, Enemy: 0, AI: AIWalk, Speed: 1}, Action{X: 33, Y: 17, Enemy: 0, AI: AIWalk, Speed: 1})
		p.SetAction(Action{X: 60, Y: 37, Kind: ActEnemy, Enemy: 0, AI: AIWalk, Speed: 1})
		p.Respawn = back
		q := startGame(t, p)
		q.set(150, ground)
		q.poke("pside", 0)
		q.poke("ohp", 0)
		q.m.RAM[q.n["ohp"]+1] = 1
		for f := 0; f < 200 && q.obj("oact", 1) == 1; f++ {
			q.hold(fire, 1)
		}
		q.want("defeated", q.obj("oact", 1), 0)
		q.hold(0, 20)
		q.room(3, 40, ground)
		q.want("the one of the other room", q.obj("oact", 1), 1)
		q.room(2, 20, ground)
		n := q.obj("oact", 1) + q.obj("oact", 2)
		q.want("enemies when he comes back", n, map[bool]int{false: 1, true: 2}[back])
		if !back {
			if q.ex(1) < 230 {
				t.Errorf("the wrong one is left: x %d", q.ex(1))
			}
		}
	}
}

// While a new room is drawn no figure of the old one is seen, and the picture comes together with
// the figures of the new room.
func TestEnterClean(t *testing.T) {
	q := bossGame(t, func(p *Project) {
		for i := range p.Actions {
			if p.Actions[i].Kind == ActStart {
				p.Actions[i].X = 41
			}
		}
	})
	in, dark := 0, 0
	for f := 0; f < 80 && in < 20; f++ {
		q.hold(left, 1)
		if q.b("secn") != 0 {
			continue
		}
		in++
		on, spr := q.m.VIC[0x11]&0x10 != 0, q.m.VIC[0x15]
		if !on {
			dark++
			q.want("sprites while the room is drawn", int(spr), 0)
		} else if spr&15 != 15 {
			t.Errorf("frame %d: the picture without the boss (sprites %02x)", in, spr)
		}
	}
	if dark == 0 || in < 20 {
		t.Errorf("dark %d, in the room %d", dark, in)
	}
}
