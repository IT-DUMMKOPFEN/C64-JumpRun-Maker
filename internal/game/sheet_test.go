package game

import (
	"image/png"
	"os"
	"testing"

	"c64jumprun/internal/c64"
	psheet "c64jumprun/internal/sheet"
)

// useSheet puts a sheet behind the sprites of a game.
func useSheet(t *testing.T, p *Project, name string, layout int) []int {
	t.Helper()
	f, err := os.Open("../sheet/testdata/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	pal := &c64.Palettes[c64.FindPalette(c64.DefaultPalette)]
	pic := psheet.Load(name, img, pal)
	o := psheet.Options{Layout: layout, Multi: -1}
	fs := psheet.Figures(pic, o, nil)
	r := psheet.Convert(pic, fs, o, psheet.PalDist(pal))
	at := len(p.Sprites)
	p.Sprites = append(p.Sprites, r.Sprites...)
	p.SprMC1, p.SprMC2 = r.MC1, r.MC2
	for i := range r.First {
		if r.First[i] >= 0 {
			r.First[i] += at
		}
	}
	return r.First
}

func pairGame(t *testing.T, name string) *Project {
	p := Howto(false, "ladder")
	p.BG = 6
	p.Map.BG = 6
	first := useSheet(t, p, name, psheet.Double)
	p.SheetHero(first)
	return p
}

// A figure of two sprites: the pictures of all movements, to both sides, put together as drawn.
func TestPairFigure(t *testing.T) {
	p := pairGame(t, "robot2")
	if !p.Hero.Pairs(p.Sprites) {
		t.Fatal("no figures of two sprites")
	}
	q := startGame(t, p)
	q.hold(0, 30)
	q.shot("pair_stand_r")
	pic := func() [2]int { return [2]int{q.b("pspr0"), q.b("pspr1")} }
	pr := pic()
	q.hold(left, 3)
	q.hold(0, 40)
	q.shot("pair_stand_l")
	buf := ptr0 + maxSpr - 4
	if l := pic(); l[0] < buf || l[1] != l[0]+1 {
		t.Errorf("to the left: %v", l)
	}
	// the mirrored sprites are the ones to the right, mirrored
	mem := func(ptr int) (s c64.Sprite) {
		copy(s.Data[:], q.m.RAM[0xc000+ptr*64:0xc000+ptr*64+63])
		s.Multi = true
		return
	}
	for i, r := range pr {
		if r >= buf {
			t.Fatalf("to the right: %v", pr)
		}
		b, ok := mem(pic()[i]), false
		b.FlipH()
		for ptr := ptr0; ptr < buf && !ok; ptr++ {
			ok = mem(ptr).Data == b.Data
		}
		if !ok || b.Data == [63]byte{} {
			t.Errorf("sprite %d is not mirrored", i)
		}
	}
	for i := 0; i < 6; i++ {
		q.hold(right2(i), 7)
		q.shot("pair_run" + string(rune('0'+i)))
	}
	q.hold(0, 20)
	q.hold(down, 20)
	q.shot("pair_duck")
	q.hold(down|right, 30)
	q.shot("pair_crawl_r")
	if q.b("oact") != 1 || q.m.RAM[q.n["oact"]+15] == 0 {
		t.Error("crawling: not two sprites")
	}
	q.hold(down|left, 30)
	q.shot("pair_crawl_l")
	q.hold(0, 10)
	q.hold(fire, 6)
	q.shot("pair_shoot_l")
	q.hold(right, 20)
	q.hold(right|fire, 8)
	q.shot("pair_runshoot_r")
	q.hold(0, 20)
	q.hold(up, 14)
	q.shot("pair_jump")
	q.hold(0, 60)
	q.poke("dead", 45)
	for i := 0; i < 4; i++ {
		q.hold(0, 9)
		q.shot("pair_dead" + string(rune('0'+i)))
	}
}

func right2(i int) byte {
	if i < 3 {
		return right
	}
	return left
}

// Mirroring while running costs no frames, also with enemies around: he is as fast to the left as to the right.
func TestPairSpeed(t *testing.T) {
	p := pairGame(t, "worker2")
	first := make([]int, SheetRows*SheetCols)
	for i := range first {
		first[i] = -1
	}
	for k := 0; k < 4; k++ {
		first[rowRun*SheetCols+k] = p.Hero.Poses[PoseRun][k]
	}
	p.SheetEnemy(0, first)
	for x := 24; x < 36; x += 3 {
		p.SetAction(Action{X: x, Y: 17, Kind: ActEnemy, N: 1, AI: AIWalk})
	}
	p.God = true
	q := startGame(t, p)
	q.set(60, ground)
	q.hold(right, 20)
	a := q.x()
	q.hold(right, 60)
	r := q.x() - a
	q.hold(left, 20)
	a = q.x()
	q.hold(left, 60)
	l := a - q.x()
	q.shot("pair_enemies")
	if l < r-2 || l > r+2 {
		t.Errorf("%d pixels to the right, %d to the left", r, l)
	}
	if e := &p.Enemies[0]; e.Size != SizeTall || e.Second[DirRight][0] < 0 {
		t.Error("the enemy is not two sprites high")
	}
}
