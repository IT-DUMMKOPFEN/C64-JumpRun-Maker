package game

import "testing"

// The tutorial level from the start to the exit (put next to each thing, the player does the rest).
func TestTutorialLevel(t *testing.T) {
	for _, multi := range []bool{false, true} {
		p := Tutorial(multi, multi)
		for _, pr := range p.Check() {
			t.Errorf("%s", pr)
		}
		q := startGame(t, p)
		q.want("starts", q.x(), TutStart[0]*8+4)
		q.hold(0, 20)
		if !multi {
			q.shot("tut1")
		}
		q.set(37*8, ground)
		q.hold(right, 30)
		q.want("the door is closed", q.b("secn"), 0)
		q.set(24*8+8, ground)
		q.hold(up, 75) // the ladder to the platform
		q.want("on the platform", q.y(), 9*8)
		q.hold(0, 10)
		q.hold(right, 24)
		q.hold(0, 4)
		q.hold(down, 14)
		q.want("the computer", q.b("story"), 1)
		q.closeDialog()
		q.set(36*8, ground)
		q.hold(right, 50)
		q.want("through the door", q.b("secn"), 1)
		q.hold(0, 20)
		if !multi {
			q.shot("tut2")
		}
		q.set((TutExit[0]-40)*8+4, 12*8)
		q.hold(0, 5)
		q.want("the exit: a hint", q.b("dlg"), 1)
		q.closeDialog()
		q.set(20, ground)
		q.want("the boss", q.obj("otyp", 1), 5)
		q.m.RAM[q.n["ohp"]+1] = 1
		for f := 0; f < 400 && q.obj("oact", 1) == 1; f++ {
			q.poke("invul", 90)
			q.poke("pside", 0)
			q.hold(fire, 1)
		}
		q.hold(0, 20)
		q.want("the boss counts", q.b("story"), 2)
		q.closeDialog()
		q.set((TutExit[0]-40)*8-10, 12*8)
		q.hold(0, 5)
		q.hold(right, 12)
		q.want("won", q.b("gstate"), 2)
	}
}
