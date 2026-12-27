package game

import "testing"

// A story point by touch over two cells shows its dialog once, not again while the player walks on;
// a question may be the last page after "//".
func TestTouchDialogOnce(t *testing.T) {
	p := Howto(false, "flag", "door")
	for _, y := range []int{16, 17} {
		p.SetAction(Action{X: 14, Y: y, Kind: ActStory, N: 1})
	}
	for _, c := range HowtoDoor {
		p.SetAction(Action{X: c[0], Y: c[1], Kind: ActDoor, N: 1})
	}
	p.Story[0] = "THE DOOR IS LOCKED. // ?SHALL I OPEN IT"
	q := startGame(t, p)
	open := func() {
		for i := 0; i < 200 && q.b("dlg") == 0; i++ {
			q.hold(right, 1)
		}
		q.want("the dialog", q.b("dlg"), 1)
		q.hold(0, 60)
		q.hold(fire, 4) // page 2
		q.hold(0, 60)
		q.want("a question", q.b("dlgq"), 1)
	}
	open()
	q.hold(right, 4) // NO
	q.hold(0, 10)
	q.hold(fire, 4)
	q.hold(0, 20)
	q.want("closed", q.b("dlg"), 0)
	q.want("not counted", q.b("story"), 0)
	q.set(60, ground) // away and back: it asks again
	q.hold(0, 10)
	open()
	q.hold(fire, 4) // YES
	q.hold(0, 20)
	q.want("counted", q.b("story"), 1)
	q.hold(right, 40)
	q.want("not again on the way", q.b("dlg"), 0)
	q.set(60, ground)
	q.hold(0, 10)
	q.hold(right, 60)
	q.want("not again later", q.b("dlg"), 0)
}
