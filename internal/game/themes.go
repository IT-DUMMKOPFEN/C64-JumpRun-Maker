package game

// theme: another look for the ready-made levels – characters, colours and rooms.
type theme struct {
	base  int // the kind whose figure and rules it takes
	title string
	bg    byte
	chars map[int]gchar
	text  byte // HUD
	digit byte
	line  byte
	bar   byte          // energy and hearts
	spr   map[byte]byte // sprite colours that would not show on this background
	exit  []byte        // colours of the exit
	rooms func() [4]*room
}

var themes = map[int]*theme{
	DemoCave: {base: DemoPlatform, title: "THE LOST CAVE", bg: 11, text: 7, digit: 1, line: 9, bar: 10, spr: map[byte]byte{11: 15},
		exit: []byte{5, 13, 1, 13}, rooms: caveRooms, chars: caveChars},
	DemoStation: {base: DemoAction, title: "STATION ALPHA", bg: 6, text: 3, digit: 1, line: 11, bar: 10, spr: map[byte]byte{6: 12, 11: 15},
		exit: []byte{5, 13, 1, 13}, rooms: stationRooms, chars: stationChars},
}

var caveChars = map[int]gchar{
	chGrass:     {[8]string{".##..##.", "########", "###.####", "########", "######.#", "##.#####", "########", "####.###"}, 8, PropWall},
	chGrass + 1: {[8]string{"...##..#", ".#######", "########", "##.###.#", "########", "########", "#.####.#", "########"}, 8, PropWall},
	chBrick:     {[8]string{"####.###", "##.#####", "######.#", "########", "#.######", "#####.##", "########", "###.####"}, 9, PropWall},
	chBrick + 1: {[8]string{"########", "#.###.##", "########", "###.####", "########", "##.###.#", "########", "#####.##"}, 9, PropWall},
	chBrick + 2: {[8]string{"##.#####", "########", "#####.##", "#.######", "########", "###.####", "########", "######.#"}, 9, PropWall},
	chBrick + 3: {[8]string{"########", "####.###", "########", "##.####.", "########", "#.######", "#####.##", "########"}, 9, PropWall},
	chPlat:      {[8]string{"########", "#.######", "########", "..#...#.", "........", "........", "........", "........"}, 8, PropThru},
	chPlat + 1:  {[8]string{"########", "#####.##", "########", ".#...#..", "........", "........", "........", "........"}, 8, PropThru},
	chLadder:    {[8]string{"..#.....", ".##.....", ".#######", ".##.....", "..#.....", ".##.....", ".#######", ".##....."}, 15, PropLadder},
	chLadder + 1: {[8]string{".....#..", ".....##.", "#######.", ".....##.", ".....#..", ".....##.", "#######.",
		".....##."}, 15, PropLadder},
	chSpike:     {[8]string{"........", ".##...#.", "####.###", "########", "########", "########", "########", "########"}, 2, PropDeath}, // lava
	chCloud:     {[8]string{".##..##.", ".##.###.", "###.####", "########", "########", "####.###", "########", "########"}, 3, 0},         // crystals
	chCloud + 1: {[8]string{"........", "......#.", ".....##.", "....###.", "....###.", ".#..###.", "##..####", "##.#####"}, 3, 0},
	chCloud + 2: {[8]string{"...#....", "..###...", "..###...", ".####...", ".####..#", ".####.##", "#####.##", "#####.##"}, 3, 0},
	chCloud + 3: {[8]string{"........", "........", "..#.....", "..##....", "..##....", "#.##....", "####..#.", "####.##."}, 3, 0},
	chCloud + 4: {[8]string{"........", "...#....", "..##...#", "..##..##", ".###.###", ".###.###", ".#######", "########"}, 3, 0},
	chCloud + 5: {[8]string{"........", "....#...", "#...##..", "##..##..", "##.###..", "######..", "#######.", "########"}, 3, 0},
	chDoor:      {[8]string{"##.##.##", "##.##.##", "##.##.##", "########", "##.##.##", "##.##.##", "##.##.##", "########"}, 10, 0},
	chVent:      {[8]string{".##..##.", "##....##", "###..###", "########", "######.#", "##.#####", "########", "####.###"}, 8, PropWall},
}

var stationChars = map[int]gchar{
	chGrass:     {[8]string{"########", "........", "########", "#......#", "#.####.#", "#.####.#", "#......#", "########"}, 15, PropWall},
	chGrass + 1: {[8]string{"########", "........", "########", "#.#.#.#.", ".#.#.#.#", "#.#.#.#.", ".#.#.#.#", "########"}, 15, PropWall},
	chBrick:     {[8]string{"########", "#.......", "#.#.....", "#.......", "#.......", "#.......", "#.......", "#......."}, 12, PropWall},
	chBrick + 1: {[8]string{"########", ".......#", ".....#.#", ".......#", ".......#", ".......#", ".......#", ".......#"}, 12, PropWall},
	chBrick + 2: {[8]string{"#.......", "#.......", "#.......", "#.......", "#.......", "#.#.....", "#.......", "########"}, 12, PropWall},
	chBrick + 3: {[8]string{".......#", ".......#", ".......#", ".......#", ".......#", ".....#.#", ".......#", "########"}, 12, PropWall},
	chPlat:      {[8]string{"########", "#.#.#.#.", "########", "..#.....", "...#....", "........", "........", "........"}, 15, PropThru},
	chPlat + 1:  {[8]string{"########", "#.#.#.#.", "########", ".....#..", "....#...", "........", "........", "........"}, 15, PropThru},
	chLadder:    {[8]string{".##.....", ".##.....", ".##.....", ".#######", ".##.....", ".##.....", ".##.....", ".#######"}, 3, PropLadder},
	chLadder + 1: {[8]string{".....##.", ".....##.", ".....##.", "#######.", ".....##.", ".....##.", ".....##.",
		"#######."}, 3, PropLadder},
	chSpike:     {[8]string{"........", "..#...#.", ".###.###", "########", "########", "########", "########", "########"}, 5, PropDeath}, // acid
	chCloud:     {[8]string{"........", "........", "...#....", "........", "........", "......#.", "........", "........"}, 1, 0},         // stars behind a window
	chCloud + 1: {[8]string{"########", "#.......", "#...#...", "#.......", "#.......", "#.....#.", "#.......", "#......."}, 1, 0},
	chCloud + 2: {[8]string{"########", "........", ".#......", "........", ".....#..", "........", "..#.....", "........"}, 1, 0},
	chCloud + 3: {[8]string{"########", ".......#", "..#....#", ".......#", ".......#", ".....#.#", ".......#", ".......#"}, 1, 0},
	chCloud + 4: {[8]string{"#.......", "#..#....", "#.......", "#.......", "#....#..", "#.......", "#.......", "########"}, 1, 0},
	chCloud + 5: {[8]string{".......#", "...#...#", ".......#", ".......#", ".#.....#", ".......#", ".......#", "########"}, 1, 0},
	chDoor:      {[8]string{"########", "#..##..#", "#..##..#", "#..##..#", "#..##..#", "#..##..#", "#..##..#", "########"}, 7, 0},
	chVent:      {[8]string{"########", "#.#.#.##", "########", "#......#", "#.####.#", "#.####.#", "#......#", "########"}, 15, PropWall},
}

// The rooms of the cave: upper left, upper right, lower left (start), lower right.
func caveRooms() [4]*room {
	var o [4]*room
	r := newRoom()
	r.cloud(22, 16)
	r.cloud(27, 11)
	r.fill(0, 0, 40, 2, '#')
	r.fill(6, 2, 5, 1, '#')
	r.fill(18, 2, 8, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(10, 15, 4, 3, '#')
	r.fill(18, 18, 4, 1, '^')
	r.fill(17, 14, 5, 1, '=')
	r.fill(26, 13, 7, 2, '#')
	r.fill(35, 0, 2, 18, 'H')
	o[2] = r
	r = newRoom()
	r.cloud(2, 16)
	r.fill(0, 0, 40, 1, '#')
	r.fill(8, 1, 9, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(12, 14, 6, 4, '#')
	r.fill(20, 18, 5, 1, '^')
	r.fill(27, 11, 5, 1, '=')
	r.fill(20, 14, 5, 1, '=')
	r.fill(33, 7, 6, 1, '=')
	r.fill(28, 0, 6, 1, '.')
	r.fill(27, 3, 5, 1, '=')
	o[3] = r
	r = newRoom()
	r.cloud(16, 16)
	r.cloud(30, 16)
	r.fill(0, 0, 40, 2, '#')
	r.fill(22, 2, 10, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(35, 18, 2, 2, 'H')
	r.fill(23, 18, 7, 1, '^')
	r.fill(25, 16, 3, 1, '=')
	r.fill(10, 15, 6, 3, '#')
	r.fill(3, 11, 6, 1, '=')
	o[0] = r
	r = newRoom()
	r.cloud(7, 16)
	r.fill(0, 0, 40, 2, '#')
	r.fill(26, 2, 9, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(28, 18, 6, 2, '.')
	r.fill(13, 15, 6, 3, '#')
	r.fill(5, 14, 5, 1, '=')
	r.fill(20, 12, 5, 1, '=')
	r.fill(26, 9, 9, 1, '=')
	o[1] = r
	return o
}

func stationRooms() [4]*room {
	var o [4]*room
	r := newRoom()
	r.fill(4, 5, 5, 2, 'c')
	r.fill(17, 5, 5, 2, 'c')
	r.fill(0, 0, 40, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(9, 16, 4, 2, '#')
	r.fill(14, 13, 7, 1, '=')
	r.fill(23, 10, 6, 1, '=')
	r.fill(31, 0, 2, 18, 'H')
	o[2] = r
	r = newRoom()
	r.fill(3, 4, 5, 2, 'c')
	r.fill(0, 0, 40, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(6, 18, 3, 1, '^')
	r.fill(12, 9, 10, 7, '#')
	r.fill(25, 14, 5, 1, '=')
	r.fill(32, 11, 7, 1, '=')
	r.fill(25, 7, 6, 1, '=')
	r.fill(31, 0, 6, 1, '.')
	r.fill(32, 3, 5, 1, '=')
	o[3] = r
	r = newRoom()
	r.fill(17, 3, 5, 2, 'c')
	r.fill(30, 3, 5, 2, 'c')
	r.fill(0, 0, 40, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(31, 18, 2, 2, 'H')
	r.fill(1, 6, 12, 1, '=')
	r.fill(9, 6, 2, 12, 'H')
	r.fill(18, 13, 8, 1, '=')
	r.fill(26, 15, 4, 1, '=')
	o[0] = r
	r = newRoom()
	r.fill(4, 4, 5, 2, 'c')
	r.fill(32, 4, 5, 2, 'c')
	r.fill(0, 0, 40, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(31, 18, 6, 2, '.')
	r.fill(18, 16, 4, 2, '#')
	r.fill(6, 15, 6, 1, '=')
	r.fill(12, 12, 8, 1, '=')
	r.fill(23, 9, 8, 1, '=')
	o[1] = r
	return o
}

// lowColor: the nearest of the colours 0 … 7, which stay hires in a multicolour map.
func lowColor(c byte) byte {
	if c < 8 {
		return c
	}
	return [8]byte{2, 0, 2, 0, 3, 5, 3, 1}[c-8]
}

// themeColors: figures and HUD that show on the background of the theme.
func (p *Project) themeColors(t *theme) {
	for i := range p.Sprites {
		if c, ok := t.spr[p.Sprites[i].Color]; ok {
			p.Sprites[i].Color = c
		}
	}
	for i, c := range p.HUD.Colors {
		switch {
		case p.HUD.Pos < HUDRight && p.HUD.Chars[i] == 0xa0:
			p.HUD.Colors[i] = t.line
		case c == 2 && p.HUD.Pos >= HUDRight && p.HUD.Chars[i] >= chBrick && p.HUD.Chars[i] < chBrick+4:
			p.HUD.Colors[i] = p.Map.Colors[chBrick]
		case c == 2:
			p.HUD.Colors[i] = t.bar
		case c == 6:
			p.HUD.Colors[i] = t.text
		case c == 0:
			p.HUD.Colors[i] = t.digit
		}
		if p.Map.Multi {
			p.HUD.Colors[i] = lowColor(p.HUD.Colors[i])
		}
	}
}
