package game

import (
	"encoding/json"
	"testing"
)

func (p *play) obj(n string, i int) int { return int(p.m.RAM[p.n[n]+i]) }
func (p *play) ex(i int) int            { return p.obj("oxl", i) | p.obj("oxh", i)<<8 }

// feet of enemy i (pixels in the field)
func (p *play) efeet(i int) int {
	ty := p.obj("otyp", i)
	return p.obj("oy", i) + int(int8(p.obj("tby1", ty))) + 1 - 32
}

func enemyLevel(kind int, as ...Action) *Project {
	p := level(kind)
	for _, a := range as {
		a.Kind = ActEnemy
		a.Y += 20 // the start room
		p.SetAction(a)
	}
	return p
}

// He walks on his platform, turns at its ends and at walls, never falls – all sizes.
func TestWalker(t *testing.T) {
	for _, ty := range []int{0, 2, 3} {
		p := enemyLevel(DemoAction, Action{X: 27, Y: 8, Enemy: ty, AI: AIWalk, Speed: 6})
		q := startGame(t, p)
		q.poke("invul", 200)
		lo, hi, turns, last := 999, 0, 0, q.obj("eface", 1)
		for f := 0; f < 500; f++ {
			q.hold(0, 1)
			if q.efeet(1) != 72 {
				t.Fatalf("type %d: feet at %d, x %d", ty, q.efeet(1), q.ex(1))
			}
			lo, hi = min(lo, q.ex(1)), max(hi, q.ex(1))
			if n := q.obj("eface", 1); n != last {
				turns, last = turns+1, n
			}
		}
		q.shot("walker" + itoaT(ty))
		if turns < 2 || hi-lo < 50 {
			t.Errorf("type %d: %d turns, x %d … %d", ty, turns, lo, hi)
		}
	}
}

func TestEnemyFalls(t *testing.T) {
	q := startGame(t, enemyLevel(DemoAction, Action{X: 5, Y: 5, Enemy: 0, AI: AIWalk}))
	q.set(200, ground)
	q.hold(0, 70)
	q.want("on the ground", q.efeet(1), ground)
}

// The guard notices the player only in front of him, near enough and without a wall between; he
// follows, and forgets him after a while.
func TestGuard(t *testing.T) {
	p := enemyLevel(DemoAction, Action{X: 33, Y: 17, Enemy: 0, AI: AIGuard, Speed: 1})
	p.Enemies[0].Memory, p.Enemies[0].Jump = 2, 0
	q := startGame(t, p)
	q.set(40, ground) // behind the steps, too far
	q.hold(0, 60)
	q.want("too far: nothing", q.obj("ealert", 1), 0)
	q.m.RAM[q.n["eface"]+1] = 0 // looks away
	q.set(200, ground)
	q.hold(0, 12)
	q.want("behind him: nothing", q.obj("ealert", 1), 0)
	q.m.RAM[q.n["eface"]+1] = 1
	q.set(200, ground)
	x := q.ex(1)
	q.hold(0, 12)
	if q.obj("ealert", 1) == 0 {
		t.Fatal("he does not notice the player")
	}
	q.hold(0, 10)
	if q.ex(1) >= x-8 {
		t.Errorf("he does not come: x %d → %d", x, q.ex(1))
	}
	q.shot("guard")
	q.set(40, 8*8) // away
	q.poke("pst", 2)
	q.poke("lcol", 1)
	for f := 0; f < 140; f++ {
		q.set(20, ground)
		q.hold(0, 1)
	}
	q.want("he has forgotten him", q.obj("ealert", 1), 0)
}

func TestSentry(t *testing.T) {
	p := enemyLevel(DemoAction, Action{X: 35, Y: 17, Enemy: 2, AI: AISentry, Speed: 4})
	p.Enemies[2].Shoots = false
	p.Enemies[2].Memory = 1
	q := startGame(t, p)
	home := q.ex(1)
	q.hold(0, 30)
	q.want("stands", q.ex(1), home)
	q.set(220, ground)
	q.hold(0, 30)
	if q.ex(1) >= home-10 {
		t.Fatalf("does not follow: %d, home %d", q.ex(1), home)
	}
	q.shot("soldier")
	for f := 0; f < 260; f++ {
		q.set(20, ground)
		q.hold(0, 1)
	}
	if d := q.ex(1) - home; d < -3 || d > 3 {
		t.Errorf("not back: %d, home %d", q.ex(1), home)
	}
	q.want("stands again", q.obj("ewalk", 1), 0)
}

// Behind the player he jumps onto steps; without a jump he waits in front of them.
func TestEnemyJumps(t *testing.T) {
	for _, jump := range []int{0, 5} {
		p := enemyLevel(DemoAction, Action{X: 22, Y: 17, Enemy: 0, AI: AIGuard})
		p.Enemies[0].Jump = jump
		p.Enemies[0].Memory = 5
		p.God = true
		q := startGame(t, p)
		q.set(170, ground)
		q.m.RAM[q.n["eface"]+1] = 1
		q.hold(0, 12)
		high := ground
		for f := 0; f < 150; f++ {
			q.set(76, 16*8)
			q.m.RAM[q.n["ealert"]+1] = 50
			q.hold(0, 1)
			high = min(high, q.efeet(1))
		}
		if (high <= 14*8) != (jump > 0) {
			t.Errorf("jump %d: highest feet %d (x %d)", jump, high, q.ex(1))
		}
	}
}

func TestGrenades(t *testing.T) {
	p := enemyLevel(DemoAction, Action{X: 28, Y: 17, Enemy: 2, AI: AISentry})
	p.Enemies[2].Shoots = false
	p.Enemies[2].Sight = 1
	q := startGame(t, p)
	throw := func() (top int) {
		q.m.Space = true
		q.hold(0, 2)
		q.m.Space = false
		top = 999
		for f := 0; f < 90; f++ {
			q.hold(0, 1)
			if q.obj("oact", 9) != 0 && q.obj("otyp", 9) == 8 {
				top = min(top, q.obj("oy", 9)-32)
			}
			if f == 12 {
				q.shot("grenade")
			}
			if q.obj("oact", 9) != 0 && q.obj("otyp", 9) == 9 && q.obj("otim", 9) == 6 {
				q.shot("blast")
			}
		}
		return top
	}
	q.set(150, ground)
	q.hold(0, 5)
	q.want("three grenades", q.b("grenn"), 3)
	hits := q.obj("ohp", 1)
	high := throw()
	q.want("two left", q.b("grenn"), 2)
	if q.obj("oact", 1) != 0 && q.obj("ohp", 1) == hits {
		t.Error("the explosion does not hit")
	}
	q.want("score", q.b("score")+int(q.m.RAM[q.n["score"]+1]), 3) // 300
	q.set(230, ground)
	q.hold(0, 5)
	q.m.Joy = 2
	q.m.Run(5)
	q.m.Space = true
	q.hold(down, 2)
	q.m.Space = false
	low := 999
	for f := 0; f < 90; f++ {
		q.hold(down, 1)
		if q.obj("oact", 9) != 0 && q.obj("otyp", 9) == 8 {
			low = min(low, q.obj("oy", 9)-32)
		}
	}
	if low <= high+10 {
		t.Errorf("ducked: highest %d, standing %d", low, high)
	}
	q.want("one left", q.b("grenn"), 1)
	q.m.Fire2 = true // the second button (or a mouse, a paddle) does nothing and does not stop space
	q.hold(0, 40)
	q.want("still one", q.b("grenn"), 1)
	throw()
	q.m.Fire2 = false
	q.want("none left", q.b("grenn"), 0)
	q.hold(0, 60)
	throw()
	q.want("still none", q.b("grenn"), 0)
}

// A story figure is only shot where it is allowed.
func TestMortalFigure(t *testing.T) {
	for _, mortal := range []bool{false, true} {
		p := enemyLevel(DemoAction, Action{X: 25, Y: 17, Enemy: 4, AI: AIStory, N: 1, Mortal: mortal})
		p.Enemies[4].Hits = 1
		q := startGame(t, p)
		q.set(150, ground)
		q.poke("pside", 0)
		q.hold(fire, 40)
		if (q.obj("oact", 1) == 0) != mortal {
			t.Errorf("mortal %v: there %d", mortal, q.obj("oact", 1))
		}
	}
}

// Four big enemies that follow him, shots, grenades: the frames stay in time.
func TestBigFight(t *testing.T) {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	p.God = true
	p.HUD.Fields = nil
	for i := len(p.Actions) - 1; i >= 0; i-- {
		if p.Actions[i].Kind == ActEnemy {
			p.Actions = append(p.Actions[:i], p.Actions[i+1:]...)
		}
	}
	for i := 0; i < 4; i++ {
		p.SetAction(Action{X: 18 + 3*i, Y: 20 + 17, Kind: ActEnemy, Enemy: 2 + i%2, AI: []int{AIGuard, AISentry, AIWalk}[i%3]})
	}
	for i := range p.Enemies {
		p.Enemies[i].Hits = 200
	}
	q := startGame(t, p)
	q.set(140, ground)
	q.hold(0, 5)
	late := 0
	for f := 0; f < 200; f++ {
		q.m.Space = f%50 < 5
		q.m.Joy, q.m.Fire = []byte{right, 0, up | right, left}[f/50], f/10%2 == 0
		for q.m.Line() != 245 {
			q.m.CPU.Step()
		}
		if q.b("ready") == 0 {
			late++
			if late < 6 {
				t.Logf("late: frame %d, x %d y %d room %d mode %d state %d pc %04x", f, q.x(), q.y(), q.b("secn"), q.b("mode"), q.b("gstate"), q.m.CPU.PC)
			}
		}
		for q.m.Line() == 245 {
			q.m.CPU.Step()
		}
	}
	q.shot("fight")
	t.Logf("%d of 200 frames late", late)
	if late > 36 {
		t.Errorf("%d of 200 frames late", late)
	}
}

// Files of version 0.1 get the values of the new enemies and sounds.
func TestOldFile(t *testing.T) {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	b, _ := p.Marshal()
	var m map[string]any
	json.Unmarshal(b, &m)
	m["version"] = 1
	m["sounds"] = m["sounds"].([]any)[:16]
	delete(m, "grenade")
	for _, e := range m["enemies"].([]any) {
		for _, k := range []string{"second", "sight", "memory", "rush", "jump"} {
			delete(e.(map[string]any), k)
		}
	}
	b, _ = json.Marshal(m)
	q, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if q.Sounds[SndBoom] != defaultSound[SndBoom] || q.Enemies[0].Sight != 12 || q.Enemies[0].Second[DirRight][0] != -1 || q.Grenade.Frames[0] != -1 {
		t.Fatalf("sounds %v, enemy %+v", q.Sounds, q.Enemies[0])
	}
}
