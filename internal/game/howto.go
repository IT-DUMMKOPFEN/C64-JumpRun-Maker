package game

// Characters of the examples (short guides and templates).
const (
	ChrGrass, ChrBrick, ChrPlat, ChrLadder, ChrSpike = chGrass, chBrick, chPlat, chLadder, chSpike
	ChrHeart, ChrBolt, ChrKey, ChrDoor, ChrSwitch    = chHeart, chBolt, chKey, chDoor, chSwitch
	ChrFlag, ChrGoal, ChrBomb, ChrComp, ChrStat      = chFlag, chGoal, chBomb, chComp, chStat
	ChrSteam, ChrVent, ChrDoorMove, ChrCloud         = chSteam, chVent, chDoorMove, chCloud
)

// HowtoDoor: the cells of the door in the example room.
var HowtoDoor = [][2]int{{24, 14}, {24, 15}, {24, 16}, {24, 17}}

// HowtoComputer: … and those of the computer (and of the station).
var HowtoComputer = [][2]int{{13, 16}, {14, 16}, {13, 17}, {14, 17}}

// Howto makes the example of the short guides: two rooms of flat ground with the pictures of the
// objects asked for, but without their actions.
//
//	door computer station key switch bolt heart goal flag spike plat ladder steam
func Howto(german bool, objects ...string) *Project {
	p := Tutorial(true, german)
	p.Actions, p.Map.ColAnims = nil, nil
	q := New()
	p.Story, p.Hints, p.Hint = q.Story, q.Hints, ""
	p.Title = "MY C64 GAME"
	if german {
		p.Title = "MEIN C64 SPIEL"
	}
	m := p.Map
	for i, sh := range []uint{2, 6} { // the leaf of the door on its way
		for y, v := range m.Chars[chDoor] {
			m.Chars[chDoorMove+i][y] = v << sh
		}
		m.Colors[chDoorMove+i] = m.Colors[chDoor]
	}
	a, b := newRoom(), newRoom()
	for _, r := range []*room{a, b} {
		r.fill(0, 0, 40, 1, '#')
		r.fill(0, 18, 40, 2, '#')
	}
	a.cloud(5, 5)
	a.cloud(16, 8)
	a.cloud(30, 5)
	b.cloud(9, 6)
	b.cloud(26, 8)
	a.fill(0, 0, 1, 20, '#')
	b.fill(39, 0, 1, 20, '#')
	b.fill(14, 14, 6, 1, '=')
	has := map[string]bool{}
	for _, o := range objects {
		has[o] = true
	}
	if has["door"] {
		a.fill(24, 1, 1, 13, '#')
	}
	if has["plat"] {
		a.fill(12, 14, 6, 1, '=')
	}
	if has["ladder"] {
		a.fill(19, 11, 12, 1, '=')
		a.fill(20, 11, 2, 7, 'H')
	}
	if has["spike"] {
		a.fill(16, 18, 3, 1, '^')
	}
	for i, r := range [2]*room{a, b} {
		for j, c := range r.chars() {
			m.Set(i*demoW+j%demoW, j/demoW, uint16(c))
		}
	}
	put := func(x, y, c int) { m.Set(x, y, uint16(c)) }
	one := map[string][3]int{"key": {10, 17, chKey}, "switch": {13, 17, chSwitch}, "bolt": {11, 17, chBolt},
		"heart": {15, 17, chHeart}, "goal": {33, 17, chGoal}, "flag": {14, 17, chFlag}}
	for o, v := range one {
		if has[o] {
			put(v[0], v[1], v[2])
		}
	}
	if has["door"] {
		for _, c := range HowtoDoor {
			put(c[0], c[1], chDoor)
		}
	}
	for i, c := range HowtoComputer {
		if has["computer"] {
			put(c[0], c[1], chComp+i)
		}
		if has["station"] {
			put(c[0], c[1], chStat+i)
		}
	}
	if has["steam"] {
		put(12, 18, chVent)
		put(12, 17, chSteam)
		put(12, 16, chSteam+3)
	}
	p.SetAction(Action{X: 4, Y: 17, Kind: ActStart, N: 1})
	return p
}
