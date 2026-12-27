package game

import "testing"

// reach: the cells where the figure can stand, by a simple (careful) model of walking, jumping
// (4 characters up, a few across), falling and climbing.
func reach(p *Project, x, y int) map[[2]int]bool {
	k := p.CellKinds()
	at := func(x, y int) int {
		if x < 0 || x >= p.Map.W || y < 0 || y >= p.Map.H {
			return ActWall
		}
		return int(k[y*p.Map.W+x])
	}
	high := (p.Hero.Height + 7) / 8
	body := func(x, y int) bool { // room for the figure with the feet in cell y
		for d := 0; d < high; d++ {
			if c := at(x, y-d); c == ActWall || c == ActDeath {
				return false
			}
		}
		return true
	}
	carries := func(x, y int) bool { c := at(x, y); return c == ActWall || c == ActThru || c == ActLadder }
	seen := map[[2]int]bool{}
	var todo [][2]int
	add := func(x, y int) {
		if x >= 0 && y >= 0 && x < p.Map.W && y < p.Map.H && body(x, y) && carries(x, y+1) && !seen[[2]int{x, y}] {
			seen[[2]int{x, y}] = true
			todo = append(todo, [2]int{x, y})
		}
	}
	fall := func(x, y int) {
		for ; y < p.Map.H && body(x, y); y++ {
			if carries(x, y+1) {
				add(x, y)
				return
			}
		}
	}
	add(x, y)
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		x, y := c[0], c[1]
		if at(x, y+1) == ActLadder || at(x, y) == ActLadder {
			add(x, y+1)
			add(x, y-1)
		}
		for _, s := range []int{-1, 1} {
			fall(x+s, y)
			for up := 0; up <= 4 && body(x, y-up); up++ {
				far := 5 - up/2
				for d := 1; d <= far && body(x+s*d, y-up); d++ {
					fall(x+s*d, y-up)
				}
			}
		}
	}
	return seen
}

// Everything in the ready-made levels can be reached (doors open).
func TestReach(t *testing.T) {
	for kind := 1; kind < DemoKinds; kind++ {
		for pos := HUDTop; pos <= HUDLeft; pos++ {
			p := Demo(kind, false, pos, 2, 2)
			var s *Action
			for i := range p.Actions {
				if p.Actions[i].Kind == ActStart {
					s = &p.Actions[i]
				}
			}
			r := reach(p, s.X, s.Y)
			high := (p.Hero.Height + 7) / 8
			for _, a := range p.Actions {
				switch a.Kind {
				case ActGoal, ActKey, ActEnergy, ActLife, ActCheck, ActStation, ActStory, ActGren, ActAmmo:
					ok := false
					for d := 0; d < high; d++ {
						ok = ok || r[[2]int{a.X, a.Y + d}]
					}
					if !ok {
						t.Errorf("kind %d hud %d: %s at %d,%d cannot be reached", kind, pos, ActNames[a.Kind], a.X, a.Y)
					}
				}
			}
		}
	}
}
