package game

// The rooms of the demo level: 2 × 2 rooms of 40 × 20 characters. Letters of the drawing:
//
//	# solid   = platform (from below through it)   H ladder   ^ deadly   . empty   c cloud
const (
	demoW, demoH = 40, 20 // a room with the HUD above or below
)

type room [demoH][demoW]byte

func (r *room) fill(x, y, w, h int, c byte) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			r[j][i] = c
		}
	}
}

func newRoom() *room {
	r := &room{}
	r.fill(0, 0, demoW, demoH, '.')
	return r
}

func (r *room) cloud(x, y int) { r.fill(x+1, y, 3, 1, 'c'); r.fill(x, y+1, 5, 1, 'c') }

// testRooms: upper left, upper right, lower left (start), lower right.
func testRooms() [4]*room {
	var o [4]*room
	// ---- start: steps, platforms, the ladder up, open to the right
	r := newRoom()
	r.cloud(5, 4)
	r.cloud(15, 6)
	r.fill(0, 0, 40, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(9, 16, 7, 2, '#')
	r.fill(12, 14, 4, 2, '#')
	r.fill(18, 12, 5, 1, '=')
	r.fill(24, 9, 14, 1, '=')
	r.fill(30, 0, 2, 18, 'H')
	o[2] = r
	// ---- lower right: spikes, the low tunnel, platforms up to the hole in the ceiling
	r = newRoom()
	r.cloud(3, 5)
	r.fill(0, 0, 40, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(6, 18, 4, 1, '^')
	r.fill(14, 10, 10, 6, '#')
	r.fill(27, 15, 5, 1, '=')
	r.fill(34, 12, 5, 1, '=')
	r.fill(26, 9, 6, 1, '=')
	r.fill(33, 6, 6, 1, '=')
	r.fill(31, 0, 6, 1, '.')
	r.fill(31, 3, 5, 1, '=')
	o[3] = r
	// ---- upper left: the ladder arrives, a low passage, platforms
	r = newRoom()
	r.cloud(20, 3)
	r.cloud(31, 6)
	r.fill(0, 0, 40, 1, '#')
	r.fill(0, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(30, 18, 2, 2, 'H')
	r.fill(22, 15, 5, 1, '=')
	r.fill(15, 12, 5, 1, '=')
	r.fill(8, 9, 5, 1, '=')
	r.fill(1, 6, 5, 1, '=')
	r.fill(5, 14, 8, 2, '#')
	r.fill(2, 6, 2, 12, 'H')
	o[0] = r
	// ---- upper right: comes up through the hole, back to the left
	r = newRoom()
	r.cloud(8, 4)
	r.cloud(24, 7)
	r.fill(0, 0, 40, 1, '#')
	r.fill(39, 0, 1, 20, '#')
	r.fill(0, 18, 40, 2, '#')
	r.fill(31, 18, 6, 2, '.')
	r.fill(18, 16, 8, 2, '#')
	r.fill(20, 14, 4, 2, '#')
	r.fill(8, 15, 6, 1, '=')
	r.fill(12, 17, 2, 1, '^')
	r.fill(24, 11, 9, 1, '=')
	o[1] = r
	return o
}

// Characters of the demo (from 64 on) with their colour and property.
type gchar struct {
	rows  [8]string
	color byte
	prop  byte
}

const (
	chGrass  = 64 // 2 characters
	chBrick  = 66 // 2 × 2
	chPlat   = 70 // 2 characters
	chLadder = 72 // left, right
	chSpike  = 74
	chCloud  = 75 // body, top left, top, top right, left, right
	chHeart  = 81
	chBolt   = 82
	chKey    = 83
	chDoor   = 84 // left, right
	chSwitch = 86
	chFlag   = 87
	chGoal   = 88
	chBomb   = 89
)

var gchars = []gchar{
	{[8]string{"########", "########", "########", "##.#####", "#...##.#", "....#...", ".#......", "....#..."}, 5, PropWall},
	{[8]string{"########", "########", "########", "####.###", ".##...##", ".#.....#", "......#.", "..#....."}, 5, PropWall},
	{[8]string{"#######.", "#######.", "#######.", "........", "###.####", "###.####", "###.####", "........"}, 2, PropWall},
	{[8]string{"########", "########", "########", "........", "###.####", "###.####", "###.####", "........"}, 2, PropWall},
	{[8]string{"###.####", "###.####", "###.####", "........", "#######.", "#######.", "#######.", "........"}, 2, PropWall},
	{[8]string{"###.####", "###.####", "###.####", "........", "########", "########", "########", "........"}, 2, PropWall},
	{[8]string{"########", "########", ".#....#.", "..#..#..", "...##...", "........", "........", "........"}, 2, PropThru},
	{[8]string{"########", "########", ".#....#.", "..#..#..", "...##...", "........", "........", "........"}, 2, PropThru},
	{[8]string{".##.....", ".##.....", ".#######", ".#######", ".##.....", ".##.....", ".##.....", ".##....."}, 7, PropLadder},
	{[8]string{".....##.", ".....##.", "#######.", "#######.", ".....##.", ".....##.", ".....##.", ".....##."}, 7, PropLadder},
	{[8]string{"...#....", "...#....", "..###...", "..###...", ".#####..", ".#####..", "#######.", "########"}, 2, PropDeath},
	{[8]string{"########", "########", "########", "########", "########", "########", "########", "########"}, 1, 0},
	{[8]string{"........", "........", ".....###", "...#####", "..######", ".#######", ".#######", "########"}, 1, 0},
	{[8]string{"..####..", ".######.", "########", "########", "########", "########", "########", "########"}, 1, 0},
	{[8]string{"........", "........", "###.....", "#####...", "######..", "#######.", "#######.", "########"}, 1, 0},
	{[8]string{"..######", ".#######", "########", "########", "########", "########", ".#######", "...#####"}, 1, 0},
	{[8]string{"######..", "#######.", "########", "########", "########", "########", "#######.", "#####..."}, 1, 0},
	{[8]string{"........", ".##.##..", "#######.", "#######.", ".#####..", "..###...", "...#....", "........"}, 2, 0},
	{[8]string{"....##..", "...##...", "..##....", ".######.", "....##..", "...##...", "..##....", "........"}, 7, 0},
	{[8]string{"..##....", ".#..#...", ".#..#...", "..##....", "...#....", "...##...", "...#....", "...##..."}, 2, 0},
	{[8]string{"########", "#......#", "#.####.#", "#.####.#", "#.####.#", "#.####.#", "#......#", "########"}, 2, 0},
	{[8]string{"########", "#......#", "#.####.#", "#.##...#", "#.##...#", "#.####.#", "#......#", "########"}, 2, 0},
	{[8]string{".....##.", "....##..", "...##...", "..##....", ".######.", ".######.", ".######.", "########"}, 7, 0},
	{[8]string{".#......", ".####...", ".######.", ".####...", ".#......", ".#......", ".#......", "###....."}, 1, 0},
	{[8]string{"...##...", "..####..", ".######.", "##.##.##", "...##...", "...##...", "...##...", "...##..."}, 6, 0},
	{[8]string{"....##..", "...#..#.", "..###...", ".#####..", "#######.", "#######.", ".#####..", "..###..."}, 0, 0},
}

// chars: the drawing as characters.
func (r *room) chars() []byte {
	out := make([]byte, 0, demoW*demoH)
	at := func(x, y int) byte {
		if x < 0 || y < 0 || x >= demoW || y >= demoH {
			return 0
		}
		return r[y][x]
	}
	for y := 0; y < demoH; y++ {
		for x := 0; x < demoW; x++ {
			c := 32
			switch r[y][x] {
			case '#':
				c = chBrick + x&1 + y&1*2
				if up := at(x, y-1); up != '#' && up != 0 {
					c = chGrass + x&1
				}
			case '=':
				c = chPlat + x&1
			case 'H':
				c = chLadder
				if at(x-1, y) == 'H' {
					c++
				}
			case '^':
				c = chSpike
			case 'c':
				top := at(x, y+1) == 'c'
				l, rr := at(x-1, y) != 'c', at(x+1, y) != 'c'
				switch {
				case top && l:
					c = chCloud + 1
				case top && rr:
					c = chCloud + 3
				case top:
					c = chCloud + 2
				case l:
					c = chCloud + 4
				case rr:
					c = chCloud + 5
				default:
					c = chCloud
				}
			}
			out = append(out, byte(c))
		}
	}
	return out
}
