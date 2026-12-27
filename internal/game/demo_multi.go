package game

import "c64jumprun/internal/charmap"

// The ready-made levels in multicolour: characters of 4 × 8 pixels: '.' background, 1 and 2 the two
// multicolours, 3 the colour of the character (0..7).
type mchar struct {
	rows  [8]string
	color byte
}

// mtheme: the multicolour look of a level.
type mtheme struct {
	mc1, mc2 byte
	chars    map[int]mchar
	mixed    []byte // other colours of some wall characters on the map
}

var multiThemes = map[int]*mtheme{
	// grass on brown earth, red bricks, wooden platforms
	DemoPlatform: {mc1: 9, mc2: 8, mixed: []byte{2, 2, 2, 0}, chars: map[int]mchar{
		chGrass:      {[8]string{"3333", "3333", "1331", "2132", "1212", "1121", "2111", "1112"}, 5},
		chGrass + 1:  {[8]string{"3333", "3313", "3132", "1121", "2111", "1211", "1121", "1111"}, 5},
		chBrick:      {[8]string{"2222", "2333", "2333", "1111", "2212", "3312", "3312", "1111"}, 2},
		chBrick + 1:  {[8]string{"2221", "3331", "3331", "1111", "2222", "3333", "3333", "1111"}, 2},
		chBrick + 2:  {[8]string{"2212", "3312", "3312", "1111", "2222", "2333", "2333", "1111"}, 2},
		chBrick + 3:  {[8]string{"2222", "3333", "3333", "1111", "2221", "3331", "3331", "1111"}, 2},
		chPlat:       {[8]string{"3333", "2222", "1221", "1111", ".11.", ".1..", "....", "...."}, 7},
		chPlat + 1:   {[8]string{"3333", "2222", "2212", "1111", ".11.", "..1.", "....", "...."}, 7},
		chLadder:     {[8]string{"32..", "32..", "3222", "3111", "32..", "32..", "32..", "32.."}, 7},
		chLadder + 1: {[8]string{"..31", "..31", "2231", "1131", "..31", "..31", "..31", "..31"}, 7},
		chDoor:       {[8]string{"1111", "1221", "1221", "1221", "1231", "1221", "1221", "1111"}, 7},
		chVent:       {[8]string{"1111", "1..1", "1331", "2132", "1212", "1121", "2111", "1112"}, 5},
	}},
	// grey rock, lava, crystals
	DemoCave: {mc1: 12, mc2: 15, mixed: []byte{0, 0, 0, 6}, chars: map[int]mchar{
		chGrass:      {[8]string{".22.", "2212", "1221", "1112", "1311", "1113", "3111", "1131"}, 0},
		chGrass + 1:  {[8]string{"..22", "2221", "1212", "2111", "1131", "1311", "1113", "1111"}, 0},
		chBrick:      {[8]string{"1121", "1211", "1113", "3111", "1131", "1112", "1311", "1113"}, 0},
		chBrick + 1:  {[8]string{"3111", "1112", "1211", "1131", "1111", "2113", "1131", "1111"}, 0},
		chBrick + 2:  {[8]string{"1311", "1131", "2111", "1113", "1121", "3111", "1211", "1131"}, 0},
		chBrick + 3:  {[8]string{"1113", "2111", "1131", "1311", "1112", "1131", "3111", "1121"}, 0},
		chPlat:       {[8]string{"2222", "1212", "1131", ".11.", ".1..", "....", "....", "...."}, 0},
		chPlat + 1:   {[8]string{"2222", "2121", "1311", ".11.", "..1.", "....", "....", "...."}, 0},
		chLadder:     {[8]string{".31.", ".31.", ".333", ".311", ".31.", ".31.", ".333", ".311"}, 7},
		chLadder + 1: {[8]string{".13.", ".13.", "333.", "113.", ".13.", ".13.", "333.", "113."}, 7},
		chCloud:      {[8]string{".3.2", "33.3", "3323", "3233", "3333", "2333", "3323", "3333"}, 3},
		chCloud + 1:  {[8]string{"....", "...2", "..23", "..23", ".233", ".233", "2333", "2333"}, 3},
		chCloud + 2:  {[8]string{".2..", ".23.", "233.", "233.", "2332", "2333", "3323", "3233"}, 3},
		chCloud + 3:  {[8]string{"....", "....", "2...", "23..", "23..", "233.", "332.", "3332"}, 3},
		chCloud + 4:  {[8]string{"....", ".2..", ".23.", ".232", "2332", "2333", "2333", "3333"}, 3},
		chCloud + 5:  {[8]string{"....", "..2.", "2.23", "2323", "2333", "233.", "3332", "3333"}, 3},
		chDoor:       {[8]string{"3131", "3131", "3131", "2222", "3131", "3131", "3131", "2222"}, 2},
		chVent:       {[8]string{".22.", "2..2", "1..1", "1111", "1311", "1113", "3111", "1131"}, 0},
	}},
	// steel plates with blue light
	DemoStation: {mc1: 11, mc2: 15, mixed: []byte{3, 4, 5, 3}, chars: map[int]mchar{
		chGrass:      {[8]string{"2222", "1111", "1331", "1331", "1111", "1221", "1111", "2222"}, 3},
		chGrass + 1:  {[8]string{"2222", "1111", "1212", "2121", "1212", "2121", "1111", "2222"}, 3},
		chBrick:      {[8]string{"2222", "2111", "2131", "2111", "2111", "2111", "2111", "2111"}, 3},
		chBrick + 1:  {[8]string{"2221", "1111", "1131", "1111", "1111", "1111", "1111", "1111"}, 3},
		chBrick + 2:  {[8]string{"2111", "2111", "2111", "2111", "2111", "2131", "2111", "1111"}, 3},
		chBrick + 3:  {[8]string{"1111", "1111", "1111", "1111", "1111", "1131", "1111", "1111"}, 3},
		chPlat:       {[8]string{"2222", "1313", "1111", ".1..", "..1.", "....", "....", "...."}, 7},
		chPlat + 1:   {[8]string{"2222", "1313", "1111", "..1.", ".1..", "....", "....", "...."}, 7},
		chLadder:     {[8]string{".21.", ".21.", ".222", ".211", ".21.", ".21.", ".222", ".211"}, 3},
		chLadder + 1: {[8]string{".21.", ".21.", "222.", "121.", ".21.", ".21.", "222.", "121."}, 3},
		chDoor:       {[8]string{"2222", "2331", "2331", "2331", "2331", "2331", "2331", "1111"}, 7},
		chVent:       {[8]string{"2222", "1..1", "1331", "1331", "1111", "1221", "1111", "2222"}, 3},
	}},
}

// multiArt gives a level its multicolour characters and some walls another colour.
func (p *Project) multiArt(look int) {
	t := multiThemes[look]
	if t == nil {
		t = multiThemes[DemoPlatform]
	}
	m := p.Map
	m.MC1, m.MC2 = t.mc1, t.mc2
	for c, g := range t.chars {
		var b [8]byte
		for y, r := range g.rows {
			for x := range r {
				v := byte(0)
				if r[x] != '.' {
					v = r[x] - '0'
				}
				b[y] |= v << (6 - 2*x)
			}
		}
		m.Chars[c], m.Colors[c] = b, g.color|8
	}
	p.mixColors(t.mixed)
}

// mixColors gives some of the walls another colour: the same characters, coloured on the map.
func (p *Project) mixColors(cols []byte) {
	m := p.Map
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if c := m.At(x, y); c >= chBrick && c < chBrick+4 {
				// stones of 2 × 2 cells in groups
				if v := cols[(x/2*7+y/2*5+x/6*y/4)%len(cols)]; v != m.Colors[c]&^8 {
					m.SetCellColor(x, y, v)
				}
			}
		}
	}
}

// doorBlock makes the doors of a level a block that slides open: two characters high, four pictures.
func (p *Project) doorBlock() {
	m := p.Map
	var cells [][2]int
	for i := range p.Actions {
		if a := &p.Actions[i]; (a.Kind == ActLock || a.Kind == ActDoor) && m.At(a.X, a.Y) == chDoor {
			cells = append(cells, [2]int{a.X, a.Y})
		}
	}
	if len(cells) < 2 {
		return
	}
	// two more pictures: the leaf goes to the side
	d := m.Chars[chDoor]
	for i, sh := range []uint{3, 6} {
		if m.IsMC(chDoor) {
			sh = []uint{2, 6}[i]
		}
		c := uint16(chDoorMove + i)
		for y := range d {
			m.Chars[c][y] = d[y] << sh
		}
		m.Colors[c] = m.Colors[chDoor]
	}
	m.SetTileSize(1, 2)
	k := m.AddTile([]uint16{chDoor, chDoor})
	m.SetTileInfo(k, "Door", 0)
	m.SetPhases(k, 4)
	for i, c := range []uint16{chDoor, chDoorMove, chDoorMove + 1, m.Empty} {
		for j := 0; j < 2; j++ {
			m.SetPhaseCell(k, i, j, c, charmap.NoColor)
		}
		m.SetPhaseTime(k, i, 5)
	}
	m.Info(k).Door = true
}
