package app

import (
	"fmt"
	"math"

	"c64jumprun/internal/font"
	"c64jumprun/internal/game"
	"c64jumprun/internal/gfx"
)

// --- The interactive tutorial ---------------------------------------------------------------------
//
// A window over the map leads step by step through making a first jump and run of two rooms
// (game.Tutorial) and through the functions of the program (steps: tutsteps.go). Each step says what to do, marks the place on the
// screen (a button, a section, map cells), ticks itself off when it is done and can do the work
// itself ("Show me"). The step reached is kept in the settings, so the tutorial can go on later.

type tutStep struct {
	title, text [2]string // English, German
	target      string    // widget to mark ("" none)
	targetFn    func(a *App) string
	section     string   // side panel section to open
	cells       [][2]int // map cells to mark
	view        int      // 1: game editor view "map", 2: "screen with HUD" (0: leave)
	figure      int      // figure to choose in "Player, enemies, shots" (0: leave, 1 player, 2… enemies, 7 shot)
	story       int      // story point to choose in "Story and dialogs" (0: leave)
	pick        int      // replacement character to choose (0: leave, 1 energy, 2 life, 3 door)
	enter       func(a *App)
	done        func(a *App) bool
	show        func(a *App)
	noAuto      bool // not done by itself when skipped (test, editors, save, export)
}

type tutorial struct {
	steps  []tutStep
	cur    int
	rect   gfx.Rect // the window (last frame)
	off    [2]int   // moved by the user
	drag   bool
	grabX  int
	grabY  int
	min    bool // folded to the title bar
	flags  map[string]bool
	tests0 int // tests and exports when the step began
	expo0  int
	start  int64
}

func lang() int {
	if tr.lang == "de" {
		return 1
	}
	return 0
}

// startTutorial starts the tutorial (goes on where it stopped, else in the mode of the game).
func (a *App) startTutorial() {
	if a.tut != nil {
		return
	}
	mc := a.ge.p.Map.Multi
	if a.set.TutorialStep > 0 {
		mc = a.set.TutorialMC
	}
	a.startTutorialMode(mc, false)
}

// startTutorialMode: the tutorial of a hires or multicolour game (fresh: from the beginning).
func (a *App) startTutorialMode(mc, fresh bool) {
	if fresh {
		a.tut = nil
		a.set.TutorialStep = 0
	}
	if a.tut != nil {
		return
	}
	if mc != a.set.TutorialMC {
		a.set.TutorialStep = 0
	}
	a.set.TutorialMC = mc
	cont := a.set.TutorialStep > 0 && a.tutIsMap()
	if !cont {
		if !a.gameAskSave() {
			return
		}
		e := a.ge
		e.p, e.path, e.dirty, e.selX = game.TutorialStart(mc, lang() == 1), "", false, -1
		e.storyFor, e.hintFor, e.nameFor = -1, -1, -1
		e.view, e.tool, e.zoom, e.sx, e.sy = 0, gePaint, 2, 0, 0
		e.undo, e.redo = nil, nil
		e.gen++
		a.set.TutorialStep = 0
	}
	a.tut = &tutorial{steps: tutSteps(), flags: map[string]bool{}}
	a.tutGo(clampI(a.set.TutorialStep, 0, len(a.tut.steps)-1))
}

func (a *App) stopTutorial() {
	if a.tut == nil {
		return
	}
	a.set.TutorialStep = a.tut.cur
	if a.tut.cur >= len(a.tut.steps)-1 {
		a.set.TutorialStep = 0
	}
	a.saveSettings()
	a.tut = nil
	a.setStatus(T("Tutorial closed – Help → Tutorial goes on where you stopped"))
}

func (a *App) tutGo(i int) {
	t := a.tut
	i = clampI(i, 0, len(t.steps)-1)
	a.tutCatchUp(i)
	t.cur = i
	a.set.TutorialStep = t.cur
	a.saveSettings()
	s := &t.steps[t.cur]
	e := a.ge
	t.tests0, t.expo0, t.start = e.tests, e.exports, a.now
	if s.view > 0 && !a.otherEditorOpen() {
		e.view = s.view - 1
	}
	if s.section != "" {
		if a.collapsed == nil {
			a.collapsed = map[string]bool{}
		}
		a.collapsed[s.section] = false
	}
	if s.figure > 0 {
		e.figure = s.figure - 1
	}
	if s.story > 0 {
		e.storyN, e.storyFor, e.hintFor = s.story-1, -1, -1
	}
	if s.pick > 0 {
		e.pickFor = s.pick - 1
	}
	if len(s.cells) > 0 {
		a.tutShowCells(s.cells)
	}
	if s.enter != nil {
		s.enter(a)
	}
}

// tutCatchUp does the work of the steps before step i that were skipped ("Next" without doing
// them), so the game is always complete up to the current step: the map, the sprites, the
// figures … Without it a skipped "Load the map" left every later step without graphics.
func (a *App) tutCatchUp(i int) {
	t := a.tut
	n := 0
	for j := 0; j < i && j < len(t.steps); j++ {
		s := &t.steps[j]
		if s.noAuto || s.show == nil || s.done == nil || s.done(a) {
			continue
		}
		s.show(a)
		n++
	}
	if n > 0 {
		a.ge.gen++
		a.ge.storyFor, a.ge.hintFor, a.ge.nameFor = -1, -1, -1
		a.setStatus(fmt.Sprintf(T("The tutorial has done %d skipped steps for you"), n))
	}
}

// tutShowCells moves the map view so that the cells are visible.
func (a *App) tutShowCells(cells [][2]int) {
	e := a.ge
	x0, y0, x1, y1 := cells[0][0], cells[0][1], cells[0][0], cells[0][1]
	for _, c := range cells {
		x0, y0 = min(x0, c[0]), min(y0, c[1])
		x1, y1 = max(x1, c[0]), max(y1, c[1])
	}
	if e.zoom < 2 {
		e.zoom = 2 // marked cells must be easy to hit
	}
	z := e.zoom
	vw, vh := e.canvas.W/z, e.canvas.H/z
	if vw <= 0 {
		return
	}
	cx, cy := (x0+x1+1)*4, (y0+y1+1)*4
	if x0*8 < e.sx || (x1+1)*8 > e.sx+vw || y0*8 < e.sy || (y1+1)*8 > e.sy+vh-140/z {
		e.sx, e.sy = cx-vw/2, cy-(vh-140/z)/2
		e.clampView()
	}
}

// tutBlocks reports whether the mouse is over the tutorial window (the editors then ignore it).
func (a *App) tutBlocks() bool {
	return a.tut != nil && a.modal == nil && a.tut.rect.Contains(a.in.MX, a.in.MY)
}

// tutorialFrame draws the marks and the window of the tutorial (after the editor).
func (a *App) tutorialFrame() {
	t := a.tut
	if t == nil {
		return
	}
	a.needAnim = true
	s := &t.steps[t.cur]
	done := s.done != nil && s.done(a)
	if s.done != nil && !t.flags[fmt.Sprint("done", t.cur)] && done {
		t.flags[fmt.Sprint("done", t.cur)] = true
	}
	if a.modal != nil {
		return // dialogs (the game test, the help …) come first
	}
	a.tutMarks(s)
	a.tutWindow(s, done)
}

// tutPulse: 0..1, for the blinking marks.
func (a *App) tutPulse() float64 {
	return 0.5 + 0.5*math.Sin(float64(a.now%1200)/1200*2*math.Pi)
}

func (a *App) tutMarks(s *tutStep) {
	m := a.img
	col := uint32(0xFF3070)
	alpha := 120 + int(120*a.tutPulse())
	ring := func(r gfx.Rect) {
		for i := 0; i < 3; i++ {
			m.FrameA(r.Inset(-2-i), col, alpha)
		}
	}
	target := s.target
	if s.targetFn != nil {
		target = s.targetFn(a)
	}
	if target != "" {
		if mk, ok := a.ui.marks[target]; ok {
			r := mk.r
			// a widget scrolled out of its side panel: scroll it into view
			if mk.panel != "" && !mk.clip.Contains(r.X, r.Y) || mk.panel != "" && !mk.clip.Contains(r.X, r.Bottom()-1) {
				a.edScroll[mk.panel] += r.Y - mk.clip.Y - mk.clip.H/3
			} else {
				old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
				ring(r)
				m.SetClip(old)
			}
		}
	}
	e := a.ge
	if len(s.cells) > 0 && !a.otherEditorOpen() && e.view == 0 {
		z := e.zoom
		old := m.SetClip(e.canvas)
		for _, c := range s.cells {
			r := gfx.Rect{X: e.canvas.X + (c[0]*8-e.sx)*z, Y: e.canvas.Y + (c[1]*8-e.sy)*z, W: 8 * z, H: 8 * z}
			m.FillA(r, col, alpha/2)
			m.Frame(r, col)
			// a ring around each place, easy to find on a big map
			for k := 0; k < 2; k++ {
				m.FrameA(r.Inset(-4-k-int(4*a.tutPulse())), col, alpha)
			}
		}
		m.SetClip(old)
	}
}

func (a *App) tutWindow(s *tutStep, done bool) {
	t := a.tut
	m := a.img
	th := a.th
	u := &a.ui
	l := lang()
	w := min(470, a.W-40)
	tr.off++
	text := wrapText(font.UI, s.text[l], w-28)
	tr.off--
	h := 38 + 30 + len(text)*(font.UI.Height+3) + 26 + 42
	if t.min {
		h = 30
	}
	// below in the map area, to the left; can be moved by its title bar
	x := edLeftW + 16 + t.off[0]
	if a.mp != nil && a.mp.open {
		x += a.mapLeftW() - edLeftW
	}
	y := a.H - edStatusH - h - 16 + t.off[1]
	if a.ge.view == 1 && a.ge.p.HUD.Pos == game.HUDBottom && !a.otherEditorOpen() {
		y = edMenuH + 16 + t.off[1] // the screen view: keep the HUD below free
	}
	x = clampI(x, 0, a.W-w)
	y = clampI(y, edMenuH, a.H-h)
	r := gfx.Rect{X: x, Y: y, W: w, H: h}
	t.rect = r
	old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
	defer m.SetClip(old)
	// shadow and frame
	m.FillA(gfx.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W, H: r.H}, 0, 70)
	m.Fill(r, th.Panel)
	m.Frame(r, th.Accent)
	m.Frame(r.Inset(1), th.Accent)
	bar := gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 28}
	m.Fill(bar, th.Accent)
	head := fmt.Sprintf("%s  %d / %d", T("Tutorial"), t.cur+1, len(t.steps))
	m.TextL(font.UIB, gfx.Rect{X: bar.X + 10, Y: bar.Y, W: bar.W - 80, H: bar.H}, head, th.AccentText)
	// fold and close
	fr := gfx.Rect{X: bar.Right() - 56, Y: bar.Y + 3, W: 24, H: 22}
	cr := gfx.Rect{X: bar.Right() - 28, Y: bar.Y + 3, W: 24, H: 22}
	sym := "–"
	if t.min {
		sym = "+"
	}
	if c, _ := u.press("tut_min", fr, 0); c {
		t.min = !t.min
	}
	m.TextC(font.UIB, fr, sym, th.AccentText)
	u.Tip("tut_min", fr, "Fold / unfold the tutorial")
	if c, _ := u.press("tut_close", cr, 0); c {
		a.later(a.stopTutorial)
	}
	m.TextC(font.UIB, cr, "×", th.AccentText)
	u.Tip("tut_close", cr, "Close the tutorial (it goes on later from here)")
	// moving the window
	if a.in.Pressed[0] && bar.Contains(a.in.MX, a.in.MY) && !fr.Contains(a.in.MX, a.in.MY) && !cr.Contains(a.in.MX, a.in.MY) {
		t.drag, t.grabX, t.grabY = true, a.in.MX-t.off[0], a.in.MY-t.off[1]
	}
	if t.drag {
		if a.in.Down[0] {
			t.off = [2]int{a.in.MX - t.grabX, a.in.MY - t.grabY}
		} else {
			t.drag = false
		}
	}
	if t.min {
		return
	}
	// progress
	pr := gfx.Rect{X: r.X + 12, Y: bar.Bottom() + 8, W: r.W - 24, H: 4}
	m.Fill(pr, th.Track)
	m.Fill(gfx.Rect{X: pr.X, Y: pr.Y, W: pr.W * (t.cur + 1) / len(t.steps), H: pr.H}, th.Accent)
	ty := pr.Bottom() + 8
	tr.off++ // the step texts exist in both languages
	m.Text(font.UIB, r.X+14, ty, s.title[l], th.Text)
	ty += font.UIB.Height + 8
	for _, ln := range text {
		m.Text(font.UI, r.X+14, ty, ln, th.Text)
		ty += font.UI.Height + 3
	}
	tr.off--
	ty += 4
	// state of the step
	state, sc := "", th.TextDim
	switch {
	case s.done == nil:
		state = T("Read, then go on with “Next”.")
	case done:
		state, sc = "✓ "+T("Done! Go on with “Next”."), 0x2E9E4F
	default:
		state = T("Do it yourself – or let the program do it: “Show me”.")
	}
	m.Text(font.UI, r.X+14, ty, state, sc)
	// buttons
	by := r.Bottom() - 38
	bw := (r.W - 28 - 12) / 3
	if u.ButtonEx("tut_back", gfx.Rect{X: r.X + 14, Y: by, W: bw, H: 28}, T("◀ Back"), false, t.cur > 0) {
		a.later(func() { a.tutGo(t.cur - 1) })
	}
	if s.show != nil {
		if u.ButtonEx("tut_show", gfx.Rect{X: r.X + 14 + bw + 6, Y: by, W: bw, H: 28}, T("Show me"), false, !done) {
			step := s
			a.later(func() {
				step.show(a)
				a.ge.gen++
			})
		}
	}
	last := t.cur == len(t.steps)-1
	label := T("Next ▶")
	if last {
		label = T("Finish")
	}
	hot := done || s.done == nil
	if hot && a.tutPulse() > 0.5 && !last {
		m.Frame(gfx.Rect{X: r.Right() - 14 - bw - 2, Y: by - 2, W: bw + 4, H: 32}, th.Accent)
	}
	if u.ButtonEx("tut_next", gfx.Rect{X: r.Right() - 14 - bw, Y: by, W: bw, H: 28}, label, hot, true) {
		if last {
			a.later(func() {
				a.set.TutorialStep = 0
				a.saveSettings()
				a.tut = nil
				a.openHelp("start")
			})
		} else {
			a.later(func() { a.tutGo(t.cur + 1) })
		}
	}
}

// --- helpers for the steps ----------------------------------------------------------------------

func tx(en, de string) [2]string { return [2]string{en, de} }

func (a *App) tutAct(x, y int) *game.Action { return a.ge.p.ActionAt(x, y) }

// tutHas: every cell has an action of this kind (and passes ok, when given).
func (a *App) tutHas(cells [][2]int, kind int, ok func(ac *game.Action) bool) bool {
	for _, c := range cells {
		ac := a.tutAct(c[0], c[1])
		if ac == nil || ac.Kind != kind || (ok != nil && !ok(ac)) {
			return false
		}
	}
	return true
}

// tutPut sets actions (one undo step).
func (a *App) tutPut(acts ...game.Action) {
	e := a.ge
	e.push()
	for _, ac := range acts {
		e.p.SetAction(ac)
	}
}
