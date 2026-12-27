package game

import "strings"

// CountsShots: the shots of the player run out.
func (h *Hero) CountsShots() bool { return h.Ammo && h.Control == CtrlShoot }

// hasObjects: something on the map needs the code of the objects (use, story point needed, change,
// station).
func (p *Project) hasObjects() bool {
	for i := range p.Actions {
		a := &p.Actions[i]
		if a.Kind == ActStation || a.Use && CanUse(a) || a.Need > 0 && CanNeed(a.Kind) || a.Change && CanChange(a) {
			return true
		}
	}
	return false
}

func (p *Project) hasHints() bool {
	if strings.TrimSpace(p.Hint) != "" {
		return true
	}
	for _, t := range p.Hints {
		if strings.TrimSpace(t) != "" {
			return true
		}
	}
	return false
}

// stationCells gives all cells of a station (side by side or on top of each other) the number id.
func (p *Project) stationCells(x, y, id int, ids map[[2]int]int) {
	a := p.ActionAt(x, y)
	if a == nil || a.Kind != ActStation || !a.Once {
		return
	}
	if _, ok := ids[[2]int{x, y}]; ok {
		return
	}
	ids[[2]int{x, y}] = id
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		p.stationCells(x+d[0], y+d[1], id, ids)
	}
}
