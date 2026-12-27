package game

// The level of the tutorial (package app): two rooms side by side, 80 × 20 characters.

// Places of the tutorial level (map cells).
var (
	TutStart    = [2]int{4, 17}
	TutPlatform = [][2]int{{15, 14}, {16, 14}, {17, 14}, {18, 14}, {19, 14}} // the player draws it himself
	TutGuard    = [2]int{21, 17}
	TutGren     = [2]int{33, 8}
	TutComputer = [][2]int{{28, 7}, {29, 7}, {28, 8}, {29, 8}}
	TutDoor     = [][2]int{{38, 14}, {38, 15}, {38, 16}, {38, 17}}
	TutEnergy   = [2]int{35, 17}
	TutFlag     = [2]int{42, 17}
	TutStation  = [][2]int{{45, 16}, {46, 16}, {45, 17}, {46, 17}}
	TutBoss     = [2]int{57, 17}
	TutExit     = [2]int{75, 11}
)

// TutProps: the characters of the level and what they are, in the order of the tutorial.
var TutProps = []struct {
	First, Last uint16
	Prop        byte
}{
	{chGrass, chGrass + 1, PropWall}, {chBrick, chBrick + 3, PropWall}, {chPlat, chPlat + 1, PropThru},
	{chLadder, chLadder + 1, PropLadder}, {chSpike, chSpike, PropDeath},
}

// Characters of the tutorial the program marks.
const (
	TutCharGrass = chGrass
	TutCharPlat  = chPlat
	TutCharExit  = chGoal
)

// TutStory and TutHints: the dialogs of the level in English and German.
var TutStory = [2][2]string{
	{"DOOR OPEN! // THE COLOSSUS IN THE NEXT ROOM GUARDS THE EXIT.", "TUER OFFEN! // DER KOLOSS IM NAECHSTEN RAUM BEWACHT DEN AUSGANG."},
	{"THE COLOSSUS IS SCRAP METAL. THE EXIT IS OPEN!", "DER KOLOSS IST SCHROTT. DER AUSGANG IST OFFEN!"},
}

var TutHints = [2][2]string{
	{"FIRST SWITCH ON THE COMPUTER ON THE PLATFORM.", "SCHALTE ZUERST DEN COMPUTER AUF DER PLATTFORM EIN."},
	{"THE EXIT IS LOCKED. DEFEAT THE COLOSSUS.", "DER AUSGANG IST VERSCHLOSSEN. BESIEGE DEN KOLOSS."},
}

// Tutorial makes the finished level (german: its texts).
func Tutorial(multi, german bool) *Project {
	src := Demo(DemoAction, multi, HUDBottom, 2, 2) // graphics, figures, HUD
	p := NewGame(multi, HUDBottom, 2, 1)
	m := p.Map
	copy(m.Chars, src.Map.Chars)
	copy(m.Colors, src.Map.Colors)
	m.MC1, m.MC2 = src.Map.MC1, src.Map.MC2
	m.BG, p.BG, m.Border, p.Border = src.BG, src.BG, src.Border, src.Border
	p.Sprites, p.SprMC1, p.SprMC2 = src.Sprites, src.SprMC1, src.SprMC2
	p.Hero, p.Enemies = src.Hero, src.Enemies
	p.Hero.Ammo = false
	p.Shot, p.EShot, p.Grenade, p.Blast = src.Shot, src.EShot, src.Grenade, src.Blast
	p.EnergyChar, p.LifeChar, p.DoorChar = 32, 32, 32
	p.Title = "MY FIRST GAME"
	l := 0
	if german {
		l, p.Title = 1, "MEIN ERSTES SPIEL"
	}
	for _, r := range TutProps {
		for c := r.First; c <= r.Last; c++ {
			m.SetProp(c, r.Prop)
		}
	}
	for i, r := range tutRooms() {
		for j, c := range r.chars() {
			m.Set(i*demoW+j%demoW, j/demoW, uint16(c))
		}
	}
	put := func(cells [][2]int, a Action, ch int, block bool) {
		for i, c := range cells {
			b := a
			b.X, b.Y = c[0], c[1]
			if a.Change {
				b.Change = i < 2
				b.After = uint16(chComp + 4 + i%2)
			}
			p.SetAction(b)
			if ch > 0 {
				k := ch
				if block {
					k += i
				}
				m.Set(c[0], c[1], uint16(k))
			}
		}
	}
	one := func(c [2]int) [][2]int { return [][2]int{c} }
	put(one(TutStart), Action{Kind: ActStart, N: 1}, 0, false)
	put(one(TutGuard), Action{Kind: ActEnemy, N: 1, Enemy: 0, AI: AIGuard}, 0, false)
	put(one(TutGren), Action{Kind: ActGren, N: 1}, chBomb, false)
	put(TutComputer, Action{Kind: ActStory, N: 1, Use: true, Change: true}, chComp, true)
	put(TutDoor, Action{Kind: ActDoor, N: 1}, chDoor, false)
	put(one(TutEnergy), Action{Kind: ActEnergy, N: 1}, chBolt, false)
	put(one(TutFlag), Action{Kind: ActCheck, N: 1}, chFlag, false)
	put(TutStation, Action{Kind: ActStation, N: 1, Fill: FillEnergy | FillGrenades, Use: true}, chStat, true)
	put(one(TutBoss), Action{Kind: ActEnemy, N: 1, Enemy: 4, AI: AIGuard, Beaten: 2}, 0, false)
	put(one(TutExit), Action{Kind: ActGoal, N: 1, Need: 2}, chGoal, false)
	for i := range TutStory {
		p.Story[i], p.Hints[i] = TutStory[i][l], TutHints[i][l]
	}
	m.SetColAnim(chGoal, []byte{6, 14, 1, 14}, 8)
	// the HUD of the action level without the ammunition
	p.HUD.Chars = append([]byte(nil), src.HUD.Chars...)
	p.HUD.Colors = append([]byte(nil), src.HUD.Colors...)
	for x := 20; x < 26; x++ {
		p.HUD.Chars[3*40+x] = 32
	}
	for _, f := range src.HUD.Fields {
		if f.Kind != FieldAmmo {
			p.HUD.Fields = append(p.HUD.Fields, f)
		}
	}
	return p
}

// TutorialStart: the same level before the first step – map and sprites are there, nothing works yet.
func TutorialStart(multi, german bool) *Project {
	p := Tutorial(multi, german)
	for _, r := range TutProps {
		for c := r.First; c <= r.Last; c++ {
			p.Map.SetProp(c, PropNone)
		}
	}
	for _, c := range TutPlatform {
		p.Map.Set(c[0], c[1], 32)
	}
	q := New()
	p.Actions, p.Map.ColAnims = nil, nil
	p.Hero, p.Enemies = q.Hero, q.Enemies
	p.Story, p.Hints, p.Hint = q.Story, q.Hints, ""
	p.HUD.Fields = nil
	p.Title = q.Title
	return p
}

func tutRooms() [2]*room {
	a := newRoom()
	a.cloud(5, 4)
	a.cloud(15, 7)
	a.fill(0, 0, 40, 1, '#')
	a.fill(0, 0, 1, 20, '#')
	a.fill(0, 18, 40, 2, '#')
	a.fill(9, 16, 4, 2, '#')
	a.fill(15, 14, 5, 1, '=')
	a.fill(22, 9, 13, 1, '=')
	a.fill(24, 9, 2, 9, 'H')
	a.fill(29, 18, 3, 1, '^')
	a.fill(38, 1, 1, 13, '#')
	b := newRoom()
	b.cloud(6, 4)
	b.cloud(20, 6)
	b.fill(0, 0, 40, 1, '#')
	b.fill(39, 0, 1, 20, '#')
	b.fill(0, 18, 40, 2, '#')
	b.fill(8, 14, 5, 1, '=')
	b.fill(24, 15, 5, 1, '=')
	b.fill(30, 12, 9, 1, '=')
	return [2]*room{a, b}
}
