package game

import (
	"strings"

	"c64jumprun/internal/c64"
)

// The kinds of ready-made levels (File → New game).
const (
	DemoPlatform  = 1 // small figure, fire jumps
	DemoAction    = 2 // tall figure that shoots
	DemoAdventure = 3 // tall figure, story, key and door
	DemoCave      = 4 // a cave: small figure, lava, key and door
	DemoStation   = 5 // a space station: tall figure that shoots, computer, boss
	DemoKinds     = 6
)

// Demo makes a small level with own graphics in the mode and HUD position: rooms with steps, platforms,
// ladders and a low passage, a figure with all poses, enemies and things to collect.
func Demo(kind int, multi bool, hudPos, roomsX, roomsY int) *Project {
	th := themes[kind]
	look := kind
	if th != nil {
		kind = th.base
	}
	p := NewGame(multi, hudPos, max(1, roomsX), max(1, roomsY))
	fw, fh := FieldSize(p.HUD.Pos)
	nsx, nsy := p.Sections()
	m := p.Map
	m.BG, p.BG, m.Border, p.Border = 14, 14, 0, 0
	if th != nil {
		m.BG, p.BG = th.bg, th.bg
	}
	for i, g := range gchars {
		c := uint16(64 + i)
		if th != nil {
			if own, ok := th.chars[int(c)]; ok {
				g = own
			} else if g.color == 0 || g.color == 6 { // dark things on a dark background
				g.color = 15
			}
		}
		if th != nil && multi { // (colours from 8 on would make multicolour characters)
			g.color = lowColor(g.color)
		}
		var b [8]byte
		for y, r := range g.rows {
			for x := range r {
				if r[x] == '#' {
					b[y] |= 0x80 >> x
				}
			}
		}
		m.Chars[c], m.Colors[c] = b, g.color
		m.SetProp(c, g.prop)
	}
	m.Chars[32], m.Colors[32] = [8]byte{}, 0
	// rooms
	demo := testRooms()
	if th != nil {
		demo = th.rooms()
	}
	for ry := 0; ry < nsy; ry++ {
		for rx := 0; rx < nsx; rx++ {
			var r *room
			if fw == demoW && fh == demoH && nsx == 2 && nsy == 2 {
				r = demo[ry*2+rx]
				ch := r.chars()
				for y := 0; y < fh; y++ {
					for x := 0; x < fw; x++ {
						m.Set(rx*fw+x, ry*fh+y, uint16(ch[y*fw+x]))
					}
				}
				continue
			}
			p.plainRoom(rx, ry, nsx, nsy, fw, fh)
		}
	}
	p.demoHero(kind)
	p.demoThings(look)
	if th != nil {
		p.Title = th.title
		p.themeColors(th)
		p.Map.SetColAnim(chGoal, th.exit, 8)
		if look == DemoCave {
			p.Map.SetColAnim(chSpike, []byte{2, 10, 7, 10}, 10)
		} else {
			p.Map.SetColAnim(chSpike, []byte{5, 13}, 14)
		}
	}
	switch {
	case multi:
		p.multiArt(look)
	case look == DemoCave:
		p.mixColors([]byte{9, 9, 8, 9, 12})
	case look == DemoStation:
		p.mixColors([]byte{12, 12, 15, 11, 12})
	}
	p.doorBlock()
	return p
}

// plainRoom: ground, a step, platforms, and a ladder to the room above.
func (p *Project) plainRoom(rx, ry, nsx, nsy, fw, fh int) {
	m := p.Map
	x0, y0 := rx*fw, ry*fh
	fill := func(x, y, w, h int, c func(x, y int) int) {
		for j := y; j < y+h; j++ {
			for i := x; i < x+w; i++ {
				if i >= 0 && j >= 0 && i < fw && j < fh {
					m.Set(x0+i, y0+j, uint16(c(i, j)))
				}
			}
		}
	}
	brick := func(x, y int) int { return chBrick + x&1 + y&1*2 }
	grass := func(x, y int) int { return chGrass + x&1 }
	plat := func(x, y int) int { return chPlat + x&1 }
	fill(0, fh-2, fw, 1, grass)
	fill(0, fh-1, fw, 1, brick)
	if ry == 0 {
		fill(0, 0, fw, 1, brick)
	}
	if rx == 0 {
		fill(0, 0, 1, fh, brick)
	}
	if rx == nsx-1 {
		fill(fw-1, 0, 1, fh, brick)
	}
	fill(6, fh-4, 5, 1, grass)
	fill(6, fh-3, 5, 1, brick)
	fill(13, fh-6, 5, 1, plat)
	fill(19, fh-9, 7, 1, plat)
	fill(9, fh-12, 8, 1, plat)
	lad := func(x, y int) int { return chLadder + x - 21 }
	if ry > 0 { // the ladder goes on up
		fill(21, 0, 2, fh-2, lad)
	}
	if ry < nsy-1 { // … and comes from below
		fill(21, fh-2, 2, 2, lad)
	}
}

// demoHero: the sprites and poses of the player, the enemies and the shots.
func (p *Project) demoHero(kind int) {
	sh := makeSheet()
	p.SprMC1, p.SprMC2 = 10, 0
	add := func(q pic, col byte) int {
		s := c64.Sprite{Multi: true, Color: col}
		copy(s.Data[:], q.bytes())
		p.Sprites = append(p.Sprites, s)
		return len(p.Sprites) - 1
	}
	h := NewHero()
	h.SetTall(kind != DemoPlatform)
	if kind != DemoAction {
		h.Control = CtrlJump
	}
	pose := func(ps int, group string, from, n int, col byte) {
		var l []int
		for i := 0; i < n; i++ {
			l = append(l, add(sh.pics[sh.first[group]+from+i], col))
		}
		h.Poses[ps] = l
	}
	const shirt, legsCol = 2, 6
	gun := h.Control == CtrlShoot
	duck, duckSh := 1, 0
	if h.Tall {
		pose(PoseStand, "L_STAND", 0, 1, legsCol)
		pose(PoseRun, "L_RUN", 0, bigRun, legsCol)
		pose(PoseJump, "L_JUMP", 0, 1, legsCol)
		pose(PoseFall, "L_FALL", 0, 1, legsCol)
		pose(PoseClimb, "C_LOW", 0, 2, legsCol)
		pose(PoseClimbUpper, "C_UP", 0, 2, shirt)
		pose(PoseUpperStand, "T_FREE", 0, 1, shirt)
		f := h.Poses[PoseUpperStand][0]
		b, c := add(sh.pics[sh.first["T_FREE"]+2], shirt), add(sh.pics[sh.first["T_FREE"]+1], shirt)
		h.Poses[PoseUpperRun] = []int{f, b, b, f, c, c}
		h.Poses[PoseUpperAir] = []int{c}
		if gun {
			for i, ps := range []int{PoseAim, PoseAimUpSide, PoseAimSide, PoseAimDownSide, PoseAimDown} {
				pose(ps, "T_AIM", i, 1, shirt)
			}
		}
	} else {
		pose(PoseStand, "S_FREE", 0, 1, shirt)
		pose(PoseRun, "S_FRUN", 0, smallRun, shirt)
		pose(PoseJump, "S_FAIR", 0, 1, shirt)
		pose(PoseClimb, "C_SMALL", 0, 2, shirt)
	}
	pose(PoseDuck, "DUCK", duck, 1, shirt)
	pose(PoseCrawl, "CRAWL", 0, 2, shirt)
	if gun {
		pose(PoseDuckShoot, "DUCK", duckSh, 1, shirt)
	}
	if kind == DemoAction {
		h.Grenades = true
		h.Poses[PoseThrow] = []int{add(throwing(19, 1), shirt)}
		h.Poses[PoseDuckThrow] = []int{add(duckThrow(), shirt)}
		g0, g1 := add(grenade(0), 5), add(grenade(1), 5)
		p.Grenade.Frames = [4]int{g0, g1, -1, -1}
		for f := 0; f < 4; f++ {
			p.Blast.Frames[f] = add(blast(f), []byte{1, 7, 8, 8}[f])
		}
	}
	p.Hero = h
	// enemies: a guard that walks, a drone, somebody to talk to
	w0, w1 := add(walker(0), 5), add(walker(1), 5)
	d0, d1 := add(drone(0), 11), add(drone(1), 11)
	e := &p.Enemies[0]
	e.Name, e.Mirror, e.Speed, e.Hits, e.Damage = "Guard", true, SpeedWalk, 2, 12
	e.Frames[DirRight] = Frames{w0, w1, -1}
	e = &p.Enemies[1]
	e.Name, e.Mirror, e.Speed, e.Hits, e.Damage, e.Points = "Drone", true, SpeedWalk, 1, 8, 200
	e.Frames[DirRight], e.Frames[DirStand] = Frames{d0, d1, -1}, Frames{d0, d1, -1}
	if kind == DemoAction { // the big ones
		e = &p.Enemies[2]
		e.Name, e.Mirror, e.Speed, e.Hits, e.Damage, e.Points, e.Size, e.Shoots = "Soldier", true, SpeedWalk, 3, 16, 300, SizeTall, true
		for i, f := range []int{0, 2, 5} {
			a, b := soldier(sh, f)
			e.Frames[DirRight][i], e.Second[DirRight][i] = add(a, 4), add(b, 4)
		}
		e = &p.Enemies[3]
		e.Name, e.Mirror, e.Speed, e.Hits, e.Damage, e.Points, e.Size, e.Rush, e.Drop = "Hound", true, SpeedWalk, 2, 16, 250, SizeLong, 8, true
		for i := 0; i < 2; i++ {
			a, b := hound(i)
			e.Frames[DirRight][i], e.Second[DirRight][i] = add(a, 11), add(b, 11)
		}
	}
	e = &p.Enemies[4]
	if kind == DemoAction { // the boss of 2 × 2 sprites
		e.Name, e.Mirror, e.Speed, e.Hits, e.Damage, e.Points = "Colossus", true, SpeedSlow, 20, 20, 2000
		e.Size, e.Boss, e.Shoots, e.Shots, e.Rush, e.Jump, e.Sight, e.Memory = SizeBig, true, true, ShotSpread, 3, 0, 20, 8
		e.Angry = SpeedWalk
		for i := 0; i < 2; i++ {
			o := colossus(i)
			for k, f := range []*Frames{&e.Frames[DirRight], &e.Second[DirRight], &e.Third[DirRight], &e.Fourth[DirRight]} {
				f[i] = add(o[k], 9)
			}
		}
	} else {
		e.Name = "Stranger"
		e.Frames[DirStand] = Frames{add(stranger(), 4), -1, -1}
	}
	b := add(bullet(), 7)
	p.Shot = Shot{Frames: [4]int{b, -1, -1, -1}, Speed: 5}
	p.EShot = Shot{Frames: [4]int{b, -1, -1, -1}, Speed: 2}
}

// demoThings: start, goal, enemies, pickups and the HUD.
func (p *Project) demoThings(look int) {
	kind := look
	if t := themes[look]; t != nil {
		kind = t.base
	}
	fw, fh := FieldSize(p.HUD.Pos)
	nsx, nsy := p.Sections()
	kinds := p.CellKinds()
	// put places an action standing on the ground near a cell of a room
	put := func(rx, ry, x, y int, a Action, ch int) {
		if rx >= nsx || ry >= nsy {
			rx, ry = min(rx, nsx-1), min(ry, nsy-1)
		}
		solid := func(x, y int) bool {
			if x < 0 || y < 0 || x >= p.Map.W || y >= p.Map.H {
				return true
			}
			k := kinds[y*p.Map.W+x]
			return k == ActWall || k == ActThru
		}
		free := func(x, y int) bool { return !solid(x, y) && kinds[y*p.Map.W+x] == ActNone && p.ActionAt(x, y) == nil }
		x0, y0 := rx*fw, ry*fh
		for r := 0; r < fw; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					xx, yy := x0+x+dx, y0+y+dy
					if xx > x0 && yy > y0+3 && xx < x0+fw-1 && yy < y0+fh-1 && free(xx, yy) && free(xx, yy-1) && solid(xx, yy+1) {
						a.X, a.Y = xx, yy
						p.SetAction(a)
						if ch > 0 {
							p.Map.Set(xx, yy, uint16(ch))
						}
						return
					}
				}
			}
		}
	}
	last := nsy - 1 // the start: the lower left room
	put(0, last, 4, fh-3, Action{Kind: ActStart, N: 1}, 0)
	p.EnergyChar, p.LifeChar, p.DoorChar = 32, 32, 32
	put(nsx-1, last, fw-8, fh-3, Action{Kind: ActEnergy}, chBolt)
	put(nsx-1, 0, 5, fh-6, Action{Kind: ActLife}, chHeart)
	put(0, 0, fw-20, fh-8, Action{Kind: ActCheck}, chFlag)
	goal := Action{Kind: ActGoal, N: 1}
	if kind == DemoAdventure { // the exit has no power until the computer is used
		goal.Use, goal.Need = true, 2
	}
	if kind == DemoAction { // … or until the boss is defeated
		goal.Need = 1
	}
	put(0, 0, 5, fh-15, goal, chGoal)
	// big places a thing of 2 × 2 characters on the ground
	big := func(rx, ry, x int, a Action, ch int, top bool) {
		rx, ry = min(rx, nsx-1), min(ry, nsy-1)
		ok := func(x, y int) bool {
			for i := 0; i < 2; i++ {
				if x < 1 || x > fw-3 || p.CellKind(rx*fw+x+i, ry*fh+y+1) != ActWall {
					return false
				}
				for j := 0; j < 2; j++ {
					if xx, yy := rx*fw+x+i, ry*fh+y-j; p.CellKind(xx, yy) != ActNone || p.ActionAt(xx, yy) != nil {
						return false
					}
				}
			}
			return true
		}
		for d := 0; d < fw; d++ {
			for _, xx := range []int{x - d, x + d} {
				if !ok(xx, fh-3) {
					continue
				}
				for i := 0; i < 4; i++ {
					b := a
					b.X, b.Y = rx*fw+xx+i&1, ry*fh+fh-4+i/2
					if top && i < 2 { // its upper half changes
						b.Change, b.After = true, uint16(ch+4+i)
					}
					p.SetAction(b)
					p.Map.Set(b.X, b.Y, uint16(ch+i))
				}
				return
			}
		}
	}
	switch kind {
	case DemoAdventure:
		p.Title = "MY ADVENTURE"
		p.Story[0] = "WELCOME! THE WAY OUT IS ABOVE ON THE LEFT, BUT IT HAS NO POWER. // USE THE COMPUTER ON THE LOWER RIGHT: STAND IN FRONT OF IT AND PRESS DOWN. // AND I LOST A RED KEY ON THE UPPER RIGHT."
		p.Story[1] = "POWER ON. THE EXIT WORKS NOW: STAND IN FRONT OF IT AND PRESS DOWN."
		p.Hints[0] = "THE SCREEN STAYS DARK. MAYBE THE STRANGER AT THE START KNOWS MORE."
		p.Hints[1] = "NO POWER. FIND THE COMPUTER ON THE LOWER RIGHT."
		big(nsx-1, last, 35, Action{Kind: ActStory, N: 2, Use: true}, chComp, true)
		big(nsx-1, 0, 5, Action{Kind: ActStation, Fill: FillEnergy, Use: true}, chStat, false)
		put(0, last, fw-12, fh-3, Action{Kind: ActEnemy, Enemy: 4, AI: AIStory, N: 1}, 0)
		put(nsx-1, 0, 28, fh-10, Action{Kind: ActKey, N: 1}, chKey)
		p.Map.Chars[chDoor+1] = p.Map.Chars[chDoor]
		for y := 0; y < fh-3; y++ { // a door from the ground to the ceiling on the way to the goal
			x := 14
			if fw < demoW {
				x = 12
			}
			if yy := fh - 3 - y; p.CellKind(x, yy) == ActNone && p.ActionAt(x, yy) == nil {
				p.SetAction(Action{X: x, Y: yy, Kind: ActLock, N: 1})
				p.Map.Set(x, yy, chDoor)
			}
		}
		put(nsx-1, last, 18, fh-11, Action{Kind: ActEnemy, Enemy: 0, AI: AIWalk, Speed: 3}, 0)
	case DemoAction:
		p.Title = "MY ACTION GAME"
		p.Highscores = true
		p.Hero.Ammo = true
		big(nsx-1, last, 2, Action{Kind: ActStation, Fill: FillEnergy | FillGrenades | FillAmmo, Use: true}, chStat, false)
		put(nsx-1, 0, 21, fh-7, Action{Kind: ActAmmo}, chAmmo)
		put(0, 0, 24, fh-3, Action{Kind: ActAmmo}, chAmmo)
		put(0, last, 25, fh-3, Action{Kind: ActEnemy, Enemy: 0, AI: AIGuard}, 0)
		put(nsx-1, last, 34, fh-3, Action{Kind: ActEnemy, Enemy: 2, AI: AISentry}, 0)
		put(nsx-1, 0, 5, fh-3, Action{Kind: ActEnemy, Enemy: 3, AI: AIGuard}, 0)
		put(nsx-1, 0, 30, 8, Action{Kind: ActEnemy, Enemy: 1, AI: AIRandom, Speed: 2}, 0)
		put(0, 0, 19, fh-3, Action{Kind: ActEnemy, Enemy: 4, AI: AIGuard, Beaten: 1}, 0)
		p.Story[0] = "THE COLOSSUS IS SCRAP METAL. THE EXIT IS OPEN!"
		p.Hints[0] = "THE EXIT IS LOCKED. DEFEAT THE COLOSSUS FIRST."
		put(nsx-1, last, 27, fh-3, Action{Kind: ActGren}, chBomb)
	default:
		p.Title = "MY JUMP AND RUN"
		if look == DemoCave { // a key for the way to the exit
			put(nsx-1, 0, 30, fh-12, Action{Kind: ActKey, N: 1}, chKey)
			x := 18
			if fw < demoW {
				x = 12
			}
			for yy := fh - 3; yy > 0; yy-- {
				if p.CellKind(x, yy) == ActNone && p.ActionAt(x, yy) == nil {
					p.SetAction(Action{X: x, Y: yy, Kind: ActLock, N: 1})
					p.Map.Set(x, yy, chDoor)
				}
			}
			put(nsx-1, last, 6, fh-3, Action{Kind: ActEnemy, Enemy: 1, AI: AIPatrolH, Speed: 3}, 0)
		}
		put(0, last, 26, fh-3, Action{Kind: ActEnemy, Enemy: 0, AI: AIWalk, Speed: 3}, 0)
		put(nsx-1, 0, 8, fh-3, Action{Kind: ActEnemy, Enemy: 0, AI: AIWalk, Speed: 3}, 0)
	}
	// steam from the ground, the sign of the exit and the screens change their colours
	for i := 0; i < 2; i++ {
		p.Map.SetAnim(uint16(chSteam+3*i), 3, 7)
	}
	p.Map.SetColAnim(chGoal, []byte{6, 14, 1, 14}, 8)
	for i := 0; i < 2; i++ {
		p.Map.SetColAnim(uint16(chComp+4+i), []byte{1, 13}, 25)
	}
	for _, x := range []int{12, 25} {
		for d := 0; d < fw/2; d++ {
			xx, yy := (nsx-1)*fw+(x+d)%fw, last*fh+fh-3
			if p.CellKind(xx, yy) == ActNone && p.CellKind(xx, yy-1) == ActNone && p.CellKind(xx, yy+1) == ActWall &&
				p.ActionAt(xx, yy) == nil && p.Map.At(xx, yy) == 32 && p.Map.At(xx, yy-1) == 32 {
				p.Map.Set(xx, yy+1, chVent)
				p.Map.Set(xx, yy, chSteam)
				p.Map.Set(xx, yy-1, chSteam+3)
				break
			}
		}
	}
	p.demoHUD(kind)
}

func (p *Project) demoHUD(kind int) {
	hw, hh := HUDSize(p.HUD.Pos)
	if p.HUD.Pos >= HUDRight { // beside the field: the characters of the map
		for i := range p.HUD.Chars {
			p.HUD.Chars[i], p.HUD.Colors[i] = 32, 0
		}
		for y := 0; y < hh; y++ {
			x := 0
			if p.HUD.Pos == HUDLeft {
				x = hw - 1
			}
			p.HUD.Chars[y*hw+x], p.HUD.Colors[y*hw+x] = byte(chBrick+x&1+y&1*2), 2
		}
		p.HUD.Fields = []HUDField{{Kind: FieldEnergy, X: 1, Y: 3, Len: 8}, {Kind: FieldHearts, X: 2, Y: 6, Len: 5},
			{Kind: FieldScore, X: 2, Y: 9}, {Kind: FieldKeys, X: 3, Y: 12}}
		if kind == DemoAction {
			p.HUD.Fields[3] = HUDField{Kind: FieldGren, X: 4, Y: 12}
			p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldAmmo, X: 4, Y: 14})
			p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldBoss, X: 1, Y: 18, Len: 8})
			p.HUD.Chars[12*hw+2], p.HUD.Chars[14*hw+2], p.HUD.Colors[14*hw+2] = chBomb, chAmmo, 7
		}
		return
	}
	put := func(x, y int, s string, c byte) {
		for i, r := range []byte(strings.ToUpper(s)) {
			if r >= 64 && r < 96 {
				r -= 64
			}
			p.HUD.Chars[y*hw+x+i], p.HUD.Colors[y*hw+x+i] = r, c
		}
	}
	line := 0
	if p.HUD.Pos == HUDTop {
		line = hh - 1
	}
	for x := 0; x < hw; x++ {
		p.HUD.Chars[line*hw+x], p.HUD.Colors[line*hw+x] = 0xa0, 6
	}
	put(2, 1, "ENERGY", 6)
	put(20, 1, "SCORE", 6)
	put(30, 1, "LIVES", 6)
	for i := 9; i < 17; i++ {
		p.HUD.Colors[1*hw+i] = 2
	}
	for i := 30; i < 35; i++ {
		p.HUD.Colors[2*hw+i] = 2
	}
	for i := 20; i < 26; i++ {
		p.HUD.Colors[2*hw+i] = 0
	}
	p.HUD.Fields = []HUDField{{Kind: FieldEnergy, X: 9, Y: 1, Len: 8}, {Kind: FieldScore, X: 20, Y: 2}, {Kind: FieldHearts, X: 30, Y: 2, Len: 5}}
	if kind == DemoAction {
		put(2, 3, "GRENADES", 6)
		p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldGren, X: 11, Y: 3})
		put(20, 3, "AMMO", 6)
		p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldAmmo, X: 25, Y: 3})
		by := 4
		if p.HUD.Pos == HUDTop {
			by = 0
		}
		put(2, by, "BOSS", 6)
		p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldBoss, X: 11, Y: by, Len: 8})
		for i := 11; i < 19; i++ {
			p.HUD.Colors[by*hw+i] = 4
		}
		for _, x := range []int{11, 12, 25, 26} {
			p.HUD.Colors[3*hw+x] = 0
		}
	}
	if kind == DemoAdventure {
		put(2, 3, "KEYS", 6)
		p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldKeys, X: 9, Y: 3})
	}
}
