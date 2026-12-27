package jump

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/c64emu"
)

const (
	up, down, left, right, fire = 1, 2, 4, 8, 16
)

type play struct {
	t *testing.T
	m *c64emu.Machine
	n map[string]int
}

func start(t *testing.T) *play {
	prg, l, _, err := PRG(Default())
	if err != nil {
		t.Fatal(err)
	}
	p := &play{t, c64emu.New(prg, uint16(l["start"])), l}
	p.m.Run(30)
	return p
}

func (p *play) hold(j byte, frames int) {
	p.m.Joy, p.m.Fire = j&15, j&fire != 0
	p.m.Run(frames)
	if p.m.Stopped {
		p.t.Fatal("the program stopped")
	}
}

func (p *play) key(row byte) {
	p.m.Keys[0] = 1 << row
	p.hold(0, 3)
	p.m.Keys[0] = 0
	p.hold(0, 2)
}
func (p *play) b(n string) int { return int(p.m.RAM[p.n[n]]) }
func (p *play) x() int         { return int(int16(uint16(p.b("px")) | uint16(p.m.RAM[p.n["px"]+1])<<8)) }
func (p *play) y() int         { return p.b("py") - 64 }
func (p *play) set(room, x, y int) {
	p.m.RAM[p.n["px"]], p.m.RAM[p.n["px"]+1] = byte(x), byte(x>>8)
	p.m.RAM[p.n["py"]] = byte(y + 64)
	for _, n := range []string{"st", "low", "vxl", "vxh", "vyl", "vyh", "jbuf", "dead"} {
		p.m.RAM[p.n[n]] = 0
	}
	if p.b("room") != room {
		p.t.Fatalf("room %d, not %d", p.b("room"), room)
	}
}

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
		p.t.Errorf("%s: %d, want %d (x %d y %d st %d room %d)", what, got, want, p.x(), p.y(), p.b("st"), p.b("room"))
	}
}

const floor = 18 * 8

func TestJumpHeights(t *testing.T) {
	for _, small := range []bool{false, true} {
		for _, scheme := range []int{0, 1} {
			p := start(t)
			j := byte(up)
			if small {
				p.key(5)
			}
			if scheme == 1 {
				p.key(4)
				j = fire
			}
			for i := 0; i < 3; i++ { // 4, 5, 3 characters
				n := []int{4, 5, 3}[i]
				p.set(2, 40, floor)
				p.hold(0, 5)
				top := 200
				for f := 0; f < 60; f++ {
					p.hold(j, 1)
					top = min(top, p.y())
				}
				if h := floor - top; h < n*8+1 || h > n*8+6 {
					t.Errorf("small %v scheme %d: jump of %d characters rises %d pixels", small, scheme, n, h)
				}
				p.want("back on the ground", p.y(), floor) // holding does not jump again
				p.hold(0, 5)
				p.hold(j, 3) // a tap
				top = 200
				for f := 0; f < 40; f++ {
					p.hold(0, 1)
					top = min(top, p.y())
				}
				if h := floor - top; h > 20 || h < 6 {
					t.Errorf("a tap rises %d pixels", h)
				}
				p.key(6)
			}
		}
	}
}

func TestWalkAndWalls(t *testing.T) {
	p := start(t)
	p.want("standing", p.y(), floor)
	p.shot("start")
	x := p.x()
	p.hold(right, 20)
	if p.x() < x+20 {
		t.Errorf("walked %d", p.x()-x)
	}
	p.shot("run")
	p.hold(right, 60)
	p.want("the step stops him", p.x(), 9*8-5)
	p.hold(left, 90)
	p.want("the wall stops him", p.x(), 8+5)
	p.hold(0, 10)
}

func TestLadder(t *testing.T) {
	p := start(t)
	p.set(2, 246, floor)
	p.hold(0, 3)
	p.hold(up, 20)
	p.want("on the ladder", p.b("st"), 2)
	p.want("in its middle", p.x(), 248)
	p.shot("ladder")
	for f := 0; f < 200 && p.b("st") == 2; f++ {
		p.hold(up, 1)
	}
	p.hold(0, 5)
	p.want("room above", p.b("room"), 0)
	p.want("stands at the top", p.y(), floor)
	p.want("on the ground", p.b("st"), 0)
	p.shot("room0")
	p.hold(down, 100)
	p.want("room below", p.b("room"), 2)
	p.hold(down, 60)
	p.want("at the bottom", p.y(), floor)
	p.want("off the ladder", p.b("st"), 0)
	p.hold(0, 5)
	// jump off to the side
	p.hold(up, 40)
	p.hold(0, 2)
	p.hold(right, 2)
	p.hold(right|up, 2)
	p.want("jumps off", p.b("st"), 1)
	p.hold(0, 60)
	// a side alone does not let go where nothing is beside the ladder
	p.set(2, 248, floor)
	p.hold(up, 20)
	y := p.y()
	p.hold(left, 60)
	p.want("stays on it", p.y(), y)
	p.want("on the ladder", p.b("st"), 2)
}

func TestTunnel(t *testing.T) {
	for _, small := range []bool{false, true} {
		p := start(t)
		if small {
			p.key(5)
		}
		p.set(2, 300, floor)
		p.hold(right, 40)
		p.want("next room", p.b("room"), 3)
		p.set(3, 95, floor)
		p.hold(right, 30)
		p.want("too tall for the tunnel", p.x(), 14*8-5)
		p.hold(0, 10)
		p.hold(down, 5)
		p.shot("duck")
		p.hold(down|right, 60)
		p.want("ducked", p.b("low"), 1)
		p.shot("crawl")
		p.hold(right, 10)
		p.want("cannot stand up here", p.b("low"), 1)
		p.hold(up, 30)
		p.want("cannot jump here", p.y(), floor)
		p.hold(right, 120)
		p.want("stands up behind it", p.b("low"), 0)
	}
}

func TestSpikes(t *testing.T) {
	p := start(t)
	p.set(2, 300, floor)
	p.hold(right, 40)
	p.hold(right, 40)
	if p.b("dead") == 0 {
		t.Fatalf("alive at %d %d", p.x(), p.y())
	}
	p.hold(0, 60)
	p.want("alive again", p.b("dead"), 0)
	p.want("room", p.b("room"), 3)
	p.want("on the ground", p.y(), floor)
}

func TestHoleUpAndDown(t *testing.T) {
	for _, small := range []bool{false, true} {
		p := start(t)
		if small {
			p.key(5)
		}
		p.set(2, 300, floor)
		p.hold(right, 40)
		p.set(3, 33*8, 3*8)
		p.hold(0, 5)
		p.want("on the platform", p.y(), 24)
		p.hold(up, 16)
		p.want("the room above", p.b("room"), 1)
		p.hold(up|right, 40)
		p.hold(0, 20)
		p.want("landed beside the hole", p.y(), floor)
		p.want("still above", p.b("room"), 1)
		p.shot("room1")
		// back down, the rooms do not flicker
		changes, last := 0, 1
		p.hold(left, 12)
		for f := 0; f < 90; f++ {
			p.hold(0, 1)
			if r := p.b("room"); r != last {
				changes, last = changes+1, r
			}
		}
		p.want("room changes", changes, 1)
		p.want("caught by the platform", p.y(), 24)
	}
}

func TestAim(t *testing.T) {
	p := start(t)
	for _, c := range []struct {
		j   byte
		aim int
	}{{fire, 2}, {fire | up, 0}, {fire | up | right, 1}, {fire | down | right, 3}, {fire | right, 2}} {
		p.set(2, 40, floor)
		p.hold(0, 15)
		p.hold(fire, 2)
		p.hold(c.j, 12)
		p.want("aim", p.b("aim"), c.aim)
		p.want("no jump", p.y(), floor)
		p.shot("aim" + string(rune('0'+c.aim)))
	}
	p.key(4) // fire jumps: no shots
	p.hold(0, 60)
	p.hold(fire|right, 10)
	p.want("no shot", p.b("bact"), 0)
	p.shot("fire-jump")
}

// The whole frame's work stays inside a frame, everywhere but at a room change.
func TestTime(t *testing.T) {
	p := start(t)
	f0 := p.b("frame")
	p.hold(right|fire, 100)
	if d := (p.b("frame") - f0) & 255; d < 99 {
		t.Errorf("%d of 100 frames", d)
	}
}

func (p *play) walkTo(x int) {
	for f := 0; f < 400 && (p.x() < x-2 || p.x() > x+2); f++ {
		if p.x() < x {
			p.hold(right, 1)
		} else {
			p.hold(left, 1)
		}
	}
	p.hold(0, 8)
}

func (p *play) jumpTo(x, row int) {
	p.t.Helper()
	for f := 0; f < 90; f++ {
		j := byte(up)
		if p.x() < x-1 {
			j |= right
		} else if p.x() > x+1 {
			j |= left
		}
		p.hold(j, 1)
		if f > 5 && p.b("st") == 0 {
			break
		}
	}
	p.hold(0, 8)
	if y := p.y(); y != row*8 && (y > row*8 || p.b("jset") == 0) { // high jumps may skip a step
		p.want("landed", y, row*8)
	}
}

// All rooms can be crossed with every jump height and both figures.
func TestTour(t *testing.T) {
	for jset := 0; jset < 3; jset++ {
		for size := 0; size < 2; size++ {
			p := start(t)
			for p.b("jset") != jset {
				p.key(6)
			}
			if size == 1 {
				p.key(5)
			}
			// start room: steps, platforms, down again, to the right
			p.walkTo(64)
			p.jumpTo(84, 16)
			p.jumpTo(108, 14)
			p.walkTo(120)
			p.jumpTo(152, 12)
			p.walkTo(178)
			p.jumpTo(204, 9)
			p.shot("tour")
			p.walkTo(316)
			p.hold(0, 40)
			p.hold(right, 10)
			p.want("lower right", p.b("room"), 3)
			// over the spikes, through the tunnel, up
			p.walkTo(40)
			p.jumpTo(92, 18)
			p.hold(down, 5)
			for p.x() < 200 {
				p.hold(down|right, 1)
			}
			p.walkTo(232)
			p.jumpTo(238, 15)
			p.walkTo(252)
			p.jumpTo(282, 12)
			p.jumpTo(246, 9)
			p.walkTo(248)
			p.jumpTo(276, 6)
			p.jumpTo(266, 3)
			p.walkTo(272)
			p.jumpTo(238, 18)
			p.want("upper right", p.b("room"), 1)
			p.jumpTo(202, 16)
			p.jumpTo(180, 14)
			p.walkTo(126)
			p.jumpTo(102, 15)
			p.walkTo(20)
			p.hold(left, 40)
			p.want("upper left", p.b("room"), 0)
			// up to the ladder on the left, down the ladder on the right
			p.walkTo(222)
			p.jumpTo(206, 15)
			p.walkTo(182)
			p.jumpTo(150, 12)
			p.walkTo(126)
			p.jumpTo(96, 9)
			p.walkTo(70)
			p.jumpTo(40, 6)
			p.walkTo(24)
			p.hold(down, 80)
			p.want("down the ladder", p.y(), floor)
			for f := 0; f < 200 && p.x() < 125; f++ { // the low passage
				p.hold(down|right, 1)
			}
			p.walkTo(248)
			p.hold(down, 200)
			p.want("back at the start", p.b("room"), 2)
			p.want("on the ground", p.y(), floor)
			if t.Failed() {
				t.Fatalf("jump %d size %d", jset, size)
			}
		}
	}
}

// Ladders: taken when near, walked over, caught in a jump, never fallen off.
func TestLadderRules(t *testing.T) {
	for _, small := range []bool{false, true} {
		p := start(t)
		if small {
			p.key(5)
		}
		p.key(1)                                      // falling: deadly, so a fall shows
		for _, x := range []int{230, 234, 241, 255, 262, 266} { // not quite in front of it
			p.set(2, x, floor)
			p.hold(0, 2)
			p.hold(up, 14)
			want := 2
			if x == 230 || x == 266 {
				want = 1 // too far: a jump
			}
			p.want("up beside the ladder", p.b("st"), want)
			p.hold(0, 60)
		}
		// the platform in row 9 with the ladder through it
		for _, j := range []byte{right, left} {
			x := 215
			if j == left {
				x = 285
			}
			p.set(2, x, 72)
			for f := 0; f < 30; f++ {
				p.hold(j, 1)
				p.want("walks over the ladder", p.y(), 72)
			}
			p.hold(0, 10)
		}
		for x := 232; x <= 264; x++ { // stops anywhere
			p.set(2, x, 72)
			p.hold(0, 6)
			p.want("stands at the ladder", p.y(), 72)
			p.want("on the ground", p.b("st"), 0)
		}
		p.set(2, 242, 72) // down and up from there
		p.hold(down, 20)
		p.want("climbs down", p.b("st"), 2)
		p.hold(up, 14)
		// off to the side at the platform
		for f := 0; f < 60 && p.b("st") == 2; f++ {
			p.hold(up, 1)
			p.hold(right, 1)
		}
		p.want("steps off", p.y(), 72)
		p.hold(right, 10)
		p.want("walks on", p.y(), 72)
		// jumping in front of the ladder with fire: back on the platform
		p.key(4)
		p.set(2, 248, 72)
		p.hold(0, 3)
		p.hold(fire, 10)
		p.want("jumps", p.b("st"), 1)
		p.hold(0, 50)
		p.want("lands", p.y(), 72)
		p.want("stands", p.b("st"), 0)
		p.key(4)
		// jump onto the ladder from both sides
		for _, c := range [][2]int{{205, right}, {292, left}} {
			p.set(2, c[0], floor)
			p.hold(0, 3)
			p.hold(byte(c[1]), 8)
			for f := 0; f < 40 && p.b("st") != 2; f++ {
				p.hold(byte(c[1])|up, 1)
			}
			p.want("caught the ladder", p.b("st"), 2)
			if p.y() >= floor {
				t.Error("caught it only on the ground")
			}
			p.hold(0, 30)
			p.want("holds on", p.b("st"), 2)
		}
		p.shot("caught")
		// off with a jump: it does not catch him again at once
		p.hold(right, 2)
		p.hold(right|up, 25)
		if p.x() < 262 {
			t.Errorf("not off the ladder: x %d", p.x())
		}
	}
}

func TestFalling(t *testing.T) {
	fall := func(p *play) { // from the platform in row 9: 9 characters
		p.set(2, 300, 72)
		p.hold(right, 12)
		p.hold(0, 60)
	}
	p := start(t)
	fall(p)
	p.want("energy", p.b("energy"), 64-16-8)
	p.want("alive", p.b("dead"), 0)
	p.shot("fall")
	fall(p)
	fall(p)
	p.hold(0, 40)
	p.want("used up: he starts again with all", p.b("energy"), 64)
	p.key(0) // from 10 characters on
	fall(p)
	p.want("not deep enough", p.b("energy"), 64)
	p.key(0)
	p.key(0)
	p.key(0)
	p.key(1) // deadly
	p.set(2, 300, 72)
	p.hold(right, 12)
	p.hold(0, 30)
	if p.b("dead") == 0 {
		t.Error("alive after a deadly fall")
	}
	p.hold(0, 60)
	p.key(1) // nothing
	p.want("mode", p.b("fmode"), 0)
	fall(p)
	p.want("no harm", p.b("energy"), 64)
	p.want("alive", p.b("dead"), 0)
}

// Nothing of the figure shows in the panel, on the way down and up between the rooms.
func TestPanelClean(t *testing.T) {
	for _, small := range []bool{false, true} {
		p := start(t)
		if small {
			p.key(5)
		}
		p.key(1)
		p.key(1) // falling does nothing: the energy bar stays
		const first = (51 + 160 - 16) * c64emu.ScreenW
		panel := append([]byte(nil), p.m.Pixels[first:]...)
		check := func(j byte, frames int) {
			for f := 0; f < frames; f++ {
				p.hold(j, 1)
				for i, c := range p.m.Pixels[first:] {
					if c != panel[i] {
						t.Fatalf("small %v: pixel %d,%d of the panel (x %d y %d)", small, i%c64emu.ScreenW, i/c64emu.ScreenW, p.x(), p.y())
					}
				}
				if p.b("room") == 0 && p.y() == 166 {
					p.shot("panel")
				}
			}
		}
		p.set(2, 248, floor)
		check(up, 130)
		p.want("room above", p.b("room"), 0)
		check(0, 5)
		check(down, 130)
		p.want("room below", p.b("room"), 2)
		p.set(2, 300, floor)
		check(right, 40)
		p.set(3, 264, 24)
		check(up, 20)
		p.want("through the hole", p.b("room"), 1)
		check(0, 60) // and falls back
		p.want("fallen back", p.b("room"), 3)
	}
}
