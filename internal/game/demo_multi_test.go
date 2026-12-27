package game

import "testing"

// The multicolour levels look multicolour, and their doors are blocks.
func TestMultiDemos(t *testing.T) {
	for kind := 1; kind < DemoKinds; kind++ {
		for _, multi := range []bool{false, true} {
			p := Demo(kind, multi, HUDBottom, 2, 2)
			if multi != p.Map.IsMC(chBrick) {
				t.Errorf("level %d: multicolour %v", kind, multi)
			}
			if (kind == DemoAdventure || kind == DemoCave) != (len(p.Map.PlacedTiles()) > 0) {
				t.Errorf("level %d: %d door blocks", kind, len(p.Map.PlacedTiles()))
			}
			for _, q := range p.Check() {
				if q.Error {
					t.Errorf("level %d: %s", kind, q)
				}
			}
			for r := 0; r < 4; r++ {
				g := startGame(t, p)
				g.room(r, 60, ground)
				g.hold(0, 5)
				g.shot("demo_" + map[bool]string{false: "h", true: "m"}[multi] + string(rune('0'+kind)) + string(rune('0'+r)))
			}
		}
	}
}
