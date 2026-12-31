package game

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"c64jumprun/internal/asm6502"
	"c64jumprun/internal/c64"
	"c64jumprun/internal/c64emu"
)

const (
	up, down, left, right, fire = 1, 2, 4, 8, 16
)

// play runs a game in the emulator and reads the variables of the engine.
type play struct {
	t *testing.T
	m *c64emu.Machine
	n map[string]int
	p *Project
}

func startGame(t *testing.T, p *Project) *play {
	t.Helper()
	src, _, err := p.Source()
	if err != nil {
		t.Fatal(err)
	}
	r, err := asm6502.Assemble(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.PRG(); err != nil {
		t.Fatal(err)
	}
	q := &play{t, c64emu.New(r.PRG(), uint16(r.Labels["start"])), r.Labels, p}
	q.m.Run(20)
	for f := 0; f < 20 && q.b("mode") != 1; f++ { // the title
		q.hold(fire, 3)
		for i := 0; i < 250 && q.b("mode") != 1; i++ { // (it unpacks)
			q.hold(0, 1)
		}
	}
	q.hold(0, 10)
	if q.b("mode") != 1 {
		t.Fatal("the game does not run")
	}
	return q
}

func (p *play) hold(j byte, frames int) {
	p.t.Helper()
	p.m.Joy, p.m.Fire = j&15, j&fire != 0
	p.m.Run(frames)
	if p.m.Stopped {
		p.t.Fatal("the program stopped")
	}
}
func (p *play) b(n string) int {
	a, ok := p.n[n]
	if !ok {
		p.t.Fatalf("no label %s", n)
	}
	return int(p.m.RAM[a])
}
func (p *play) x() int { return int(int16(uint16(p.b("px")) | uint16(p.m.RAM[p.n["px"]+1])<<8)) }
func (p *play) y() int { return p.b("py") - 32 }
func (p *play) set(x, y int) {
	p.m.RAM[p.n["px"]], p.m.RAM[p.n["px"]+1] = byte(x), byte(x>>8)
	p.m.RAM[p.n["py"]] = byte(y + 32)
	for _, n := range []string{"pst", "low", "vxl", "vxh", "vyl", "vyh", "jbuf", "dead"} {
		p.m.RAM[p.n[n]] = 0
	}
}
func (p *play) poke(n string, v int) { p.m.RAM[p.n[n]] = byte(v) }

func (p *play) shot(name string) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		return
	}
	pal := &c64.Palettes[c64.FindPalette(c64.DefaultPalette)]
	im := image.NewRGBA(image.Rect(0, 0, c64emu.ScreenW, c64emu.ScreenH))
	for i, c := range p.m.Pixels {
		v := pal.Colors[c&15]
		im.Set(i%c64emu.ScreenW, i/c64emu.ScreenW, color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255})
	}
	f, _ := os.Create(filepath.Join(dir, name+".png"))
	png.Encode(f, im)
	f.Close()
}

func (p *play) want(what string, got, want int) {
	p.t.Helper()
	if got != want {
		p.t.Errorf("%s: %d, want %d (x %d y %d state %d room %d)", what, got, want, p.x(), p.y(), p.b("pst"), p.b("secn"))
	}
}

const ground = 18 * 8

// level: the demo rooms without enemies and things.
func level(kind int) *Project {
	p := Demo(kind, false, HUDBottom, 2, 2)
	var keep []Action
	for _, a := range p.Actions {
		if a.Kind == ActStart {
			keep = append(keep, a)
		}
	}
	p.Actions = keep
	return p
}

func TestDemoRuns(t *testing.T) {
	for kind := 1; kind < DemoKinds; kind++ {
		for _, mc := range []bool{false, true} {
			for pos := HUDTop; pos <= HUDLeft; pos++ {
				p := Demo(kind, mc, pos, 2, 2)
				q := startGame(t, p)
				q.hold(0, 60)
				_, fh := FieldSize(pos)
				q.want("stands on the ground", q.y(), (fh-2)*8)
				if !mc {
					q.shot("demo" + itoaT(kind) + itoaT(pos))
				}
				for _, pr := range p.Check() {
					if pr.Error {
						t.Errorf("kind %d hud %d: %s", kind, pos, pr)
					}
				}
			}
		}
	}
}

func itoaT(n int) string { return string(rune('0' + n)) }

func TestJumpHeights(t *testing.T) {
	for _, kind := range []int{DemoPlatform, DemoAction} {
		for _, n := range []int{2, 4, 6} {
			p := level(kind)
			p.Hero.Jump = n
			q := startGame(t, p)
			j := byte(fire)
			if kind == DemoAction {
				j = up
			}
			q.set(40, ground)
			q.hold(0, 5)
			top := 999
			for f := 0; f < 70; f++ {
				q.hold(j, 1)
				top = min(top, q.y())
			}
			if h := ground - top; h < n*8+1 || h > n*8+7 {
				t.Errorf("a jump of %d characters rises %d pixels", n, h)
			}
			q.want("back on the ground, no second jump", q.y(), ground)
		}
	}
}

func TestWalls(t *testing.T) {
	q := startGame(t, level(DemoAction))
	q.set(20, ground)
	q.hold(right, 60)
	q.want("the step stops him", q.x(), 9*8-5)
	q.shot("run")
	q.hold(left, 90)
	q.want("the wall stops him", q.x(), 8+5)
}

func TestLadders(t *testing.T) {
	for _, kind := range []int{DemoAction, DemoPlatform} {
		p := level(kind)
		p.Hero.FallMode = FallDeath
		q := startGame(t, p)
		q.set(241, ground)
		q.hold(0, 3)
		q.hold(up, 20)
		q.want("on the ladder", q.b("pst"), 2)
		q.want("in its middle", q.x(), 248)
		q.shot("ladder")
		q.hold(0, 5)
		q.hold(left, 40)
		q.want("does not fall off", q.b("pst"), 2)
		for x := 215; x < 230; x += 3 { // over the ladder in the platform
			q.set(x, 72)
			for f := 0; f < 40; f++ {
				q.hold(right, 1)
				q.want("walks over the ladder", q.y(), 72)
			}
		}
		q.set(248, 72)
		for f := 0; f < 200 && q.b("secn") == 2; f++ {
			q.hold(up, 1)
		}
		for f := 0; f < 60 && q.b("pst") == 2; f++ {
			q.hold(up, 1)
		}
		q.hold(0, 5)
		q.want("the room above", q.b("secn"), 0)
		q.want("stands", q.y(), ground)
		q.hold(down, 60)
		q.want("the room below", q.b("secn"), 2)
		q.hold(down, 90)
		q.want("at the bottom", q.y(), ground)
		q.want("on the ground", q.b("pst"), 0)
		// caught in a jump
		q.set(205, ground)
		j := byte(up)
		if kind == DemoPlatform {
			j = fire
		}
		q.hold(right, 8)
		for f := 0; f < 40 && q.b("pst") != 2; f++ {
			q.hold(right|j, 1)
		}
		q.want("caught the ladder", q.b("pst"), 2)
		q.want("alive", q.b("dead"), 0)
	}
}

func TestTunnelAndSpikes(t *testing.T) {
	q := startGame(t, level(DemoAction))
	q.set(300, ground)
	q.hold(right, 40)
	q.want("next room", q.b("secn"), 3)
	q.set(95, ground)
	q.hold(right, 30)
	q.want("too tall", q.x(), 14*8-5)
	q.hold(down|right, 70)
	q.want("ducked", q.b("low"), 1)
	q.shot("crawl")
	q.hold(up, 20)
	q.want("no room to jump", q.y(), ground)
	q.hold(right, 130)
	q.want("stands up", q.b("low"), 0)
	lives := q.b("lives")
	q.set(40, ground)
	q.hold(right, 25)
	q.hold(0, 90)
	q.want("a life less", q.b("lives"), lives-1)
	q.want("alive", q.b("dead"), 0)
	q.want("back at the start", q.b("secn"), 2)
}

func TestBackRoom(t *testing.T) {
	p := level(DemoAction)
	p.Hero.Back = BackRoom
	q := startGame(t, p)
	q.set(300, ground)
	q.hold(right, 30)
	q.hold(right, 40)
	q.hold(0, 90)
	q.want("in the same room", q.b("secn"), 3)
	q.want("a life less", q.b("lives"), 2)
	if x := q.x(); x > 30 {
		t.Errorf("x %d", x)
	}
}

func TestFalls(t *testing.T) {
	for mode := 0; mode < FallModes; mode++ {
		p := level(DemoPlatform)
		p.Hero.FallMode = mode
		q := startGame(t, p)
		q.set(300, 72)
		q.hold(right, 12)
		q.hold(0, 40)
		want := map[int]int{FallNothing: 64, FallEnergy: 64 - 16 - 8, FallDeath: 64}[mode]
		q.want("energy", q.b("energy"), want)
		if (q.b("dead") != 0) != (mode == FallDeath) {
			t.Errorf("mode %d: dead %d", mode, q.b("dead"))
		}
	}
}

func TestVoid(t *testing.T) { // a pit without a room below: a life; with a closed edge: a floor
	for _, closed := range []bool{false, true} {
		p := level(DemoPlatform)
		for x := 17; x < 23; x++ {
			p.Map.Set(x, 20+18, 32)
			p.Map.Set(x, 20+19, 32)
		}
		if closed {
			p.Edges[2] |= 4
		}
		q := startGame(t, p)
		q.set(20*8, 140)
		q.hold(0, 40)
		if closed {
			q.want("stands on the edge", q.y(), 160)
			q.want("alive", q.b("dead"), 0)
			continue
		}
		q.hold(0, 70)
		q.want("a life less", q.b("lives"), 2)
	}
}

func TestAimAndShots(t *testing.T) {
	q := startGame(t, level(DemoAction))
	for _, c := range []struct {
		j   byte
		aim int
	}{{fire, 2}, {fire | up, 0}, {fire | up | right, 1}, {fire | down | right, 3}} {
		q.set(40, ground)
		q.hold(0, 40)
		q.hold(fire, 2)
		n := 0
		for f := 0; f < 12; f++ {
			q.hold(c.j, 1)
			for k := 7; k < 10; k++ {
				n |= int(q.m.RAM[q.n["oact"]+k])
			}
		}
		q.want("aim", q.b("aim"), c.aim)
		q.want("no jump", q.y(), ground)
		q.want("a shot", n, 1)
		q.shot("aim" + itoaT(c.aim))
	}
	q.set(100, ground-40)
	q.poke("pst", 1)
	q.hold(fire|down, 3)
	q.want("down in the air", q.b("aim"), 4)
}

// Nothing of the figure shows in the HUD while it changes the rooms – above and below.
func TestHUDClean(t *testing.T) {
	for _, pos := range []int{HUDTop, HUDBottom} {
		for _, kind := range []int{DemoAction, DemoPlatform} {
			p := Demo(kind, false, pos, 2, 2)
			var keep []Action
			for _, a := range p.Actions {
				if a.Kind == ActStart {
					keep = append(keep, a)
				}
			}
			p.Actions = keep
			p.HUD.Fields = nil
			q := startGame(t, p)
			_, foy := FieldOrigin(pos)
			first, n := (35+160)*c64emu.ScreenW, 40*c64emu.ScreenW
			if pos == HUDTop {
				first = 35 * c64emu.ScreenW
			}
			_ = foy
			hud := append([]byte(nil), q.m.Pixels[first:first+n]...)
			bad := 0
			sec, calm := q.b("secn"), 0
			check := func(j byte, frames int) {
				for f := 0; f < frames; f++ {
					q.hold(j, 1)
					calm--
					if n := q.b("secn"); n != sec {
						sec, calm = n, 8 // (the picture is off while a room is built)
					}
					if calm > 0 {
						continue
					}
					for i, c := range q.m.Pixels[first : first+n] {
						if c != hud[i] {
							bad++
							if bad < 4 {
								t.Errorf("hud %d kind %d: pixel %d,%d (x %d y %d room %d)", pos, kind, i%c64emu.ScreenW, i/c64emu.ScreenW, q.x(), q.y(), q.b("secn"))
								q.shot("bad" + itoaT(pos) + itoaT(bad))
							}
							break
						}
					}
				}
			}
			q.set(248, ground)
			check(up, 130)
			q.want("room above", q.b("secn"), 0)
			check(down, 140)
			q.want("room below", q.b("secn"), 2)
		}
	}
}

func TestKeyAndDoor(t *testing.T) {
	p := level(DemoAction)
	for y := 0; y < 6; y++ {
		p.SetAction(Action{X: 20, Y: 20 + 17 - y, Kind: ActLock, N: 1})
	}
	p.SetAction(Action{X: 24, Y: 20 + 17, Kind: ActKey, N: 1})
	p.SetAction(Action{X: 26, Y: 20 + 17, Kind: ActEnergy})
	q := startGame(t, p)
	q.set(140, ground)
	q.hold(right, 40)
	q.want("the door is closed", q.x(), 20*8-5)
	q.set(190, ground)
	q.hold(right, 20)
	q.want("has the key", q.b("keys"), 1)
	q.set(140, ground)
	q.hold(right, 20)
	q.hold(right, 40)
	q.want("used up", q.b("keys"), 0)
	if q.x() < 180 {
		t.Errorf("the door stays closed: x %d", q.x())
	}
}

func TestStoryAndGoal(t *testing.T) {
	p := level(DemoPlatform)
	p.Story[0] = "HELLO THERE"
	p.SetAction(Action{X: 8, Y: 20 + 17, Kind: ActEnemy, Enemy: 4, AI: AIStory, N: 1})
	p.SetAction(Action{X: 5, Y: 20 + 17, Kind: ActGoal, N: 1})
	q := startGame(t, p)
	q.want("his feet are on the ground", int(q.m.RAM[q.n["oy"]+1])-32+21, ground)
	q.set(20, ground)
	q.hold(0, 3)
	for f := 0; f < 40 && q.b("dlg") == 0 && q.b("gstate") == 0; f++ {
		q.hold(right, 1)
	}
	q.want("the goal", q.b("gstate"), 2)
	p.SetAction(Action{X: 5, Y: 20 + 17, Kind: ActNone})
	q = startGame(t, p)
	q.set(20, ground)
	for f := 0; f < 40 && q.b("dlg") == 0; f++ {
		q.hold(right, 1)
	}
	q.hold(0, 3)
	q.want("the dialog", q.b("dlg"), 1)
	q.shot("dialog")
	q.hold(fire, 3)
	q.hold(0, 20)
	q.want("closed", q.b("dlg"), 0)
	q.want("story", q.b("story"), 1)
	q.want("still there", q.y(), ground)
}

// The work of a frame fits into it, with enemies and shots.
func TestTime(t *testing.T) {
	p := Demo(DemoAction, false, HUDBottom, 2, 2)
	p.God = true
	for i := 0; i < 5; i++ {
		p.SetAction(Action{X: 18 + 2*i, Y: 20 + 17, Kind: ActEnemy, Enemy: i % 2, AI: i % 4})
	}
	q := startGame(t, p)
	q.set(60, ground)
	n := 0
	for f := 0; f < 200; f++ {
		q.poke("ready", q.b("ready"))
		q.hold([]byte{right | fire, right | up | fire, up, left | fire}[f/50], 1)
		if q.b("ready") == 1 || true {
			n++
		}
	}
	late := 0
	for f := 0; f < 100; f++ { // the list of the next frame is ready before the end of the picture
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
	if late > 2 {
		t.Errorf("%d of 100 frames late", late)
	}
}

func TestSheet(t *testing.T) {
	for kind := 1; kind < DemoKinds; kind++ {
		_, rep, err := Demo(kind, false, HUDBottom, 2, 2).PRG()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("kind %d: %d sprites, engine %d, free %d", kind, rep.Sprites, rep.Engine, rep.Free)
	}
}
