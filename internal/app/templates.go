package app

import "c64jumprun/internal/game"

// --- templates for a new game: rooms, a figure with all poses, enemies and things to collect --------

const (
	tplEmpty = iota
	tplPlatform
	tplAction
	tplAdventure
	tplCave
	tplStation
	tplCount
)

var tplNames = [tplCount]string{"Empty", "Platforms", "Action", "Adventure", "Cave", "Space station"}
var tplTips = [tplCount]string{
	"An empty map, no figures – everything from the beginning",
	"A small figure (1 sprite), fire jumps: rooms with platforms, ladders and a guard",
	"A tall figure (2 sprites) that shoots in all directions: guards and drones, high scores",
	"A tall figure without a gun: somebody to talk to, a key and a locked door",
	"A small figure in a cave with glowing lava, a key and a door to the exit",
	"A tall figure on a space station: acid, soldiers, ammunition, a recharge station and a boss",
}

// tplDemo: the ready-made level of each template.
var tplDemo = [tplCount]int{0, game.DemoPlatform, game.DemoAction, game.DemoAdventure, game.DemoCave, game.DemoStation}

// gameApplyTemplate fills the new game with a ready-made level (own graphics, free to use) in the
// mode, the HUD position and the size of the game.
func (a *App) gameApplyTemplate(t int) {
	if t <= tplEmpty || t >= tplCount {
		return
	}
	e := a.ge
	nsx, nsy := e.p.Sections()
	e.p = game.Demo(tplDemo[t], e.p.Map.Multi, e.p.HUD.Pos, nsx, nsy)
	_, fh := game.FieldSize(e.p.HUD.Pos)
	e.sx, e.sy = 0, (nsy-1)*fh*8 // the start: the lower left room
	e.undo, e.redo, e.dirty = nil, nil, false
	e.storyFor, e.hintFor, e.nameFor = -1, -1, -1
	e.gen++
}
