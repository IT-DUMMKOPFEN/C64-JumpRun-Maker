package game

import (
	"c64jumprun/internal/c64"
	"errors"
	"fmt"
	"math"
)

// Poses of the player. A tall figure has two sprites: the legs (Standing … Climbing) and the upper
// body (aiming, "upper body: …"); ducked it is one sprite. A small figure is one sprite throughout.
const (
	PoseStand = iota
	PoseRun
	PoseJump
	PoseFall
	PoseDuck
	PoseCrawl
	PoseClimb
	PoseDuckShoot
	PoseAim         // up
	PoseAimUpSide   // up and to the side
	PoseAimSide     // to the side
	PoseAimDownSide // down and to the side
	PoseAimDown     // down (in the air)
	PoseRunAimUp    // small: running, aiming up and to the side
	PoseRunAimSide  // small: running, aiming to the side
	PoseRunAimDown  // small: running, aiming down and to the side
	PoseClimbUpper  // tall: upper body on a ladder
	PoseUpperStand  // tall: upper body while standing (not aiming)
	PoseUpperRun    // tall: … running
	PoseUpperAir    // tall: … in the air
	PoseDead
	PoseThrow     // throwing (tall: upper body)
	PoseDuckThrow // … ducked
	Poses
)

// PoseNames for the editor.
var PoseNames = [Poses]string{"Standing still", "Running", "Jumping", "Falling", "Ducking", "Crawling", "Climbing",
	"Ducking, shooting", "Aiming up", "Aiming up / side", "Aiming to the side", "Aiming down / side", "Aiming down",
	"Running, aiming up / side", "Running, aiming to the side", "Running, aiming down / side",
	"Upper body: climbing", "Upper body: standing", "Upper body: running", "Upper body: in the air", "Losing a life", "Throwing", "Ducking, throwing"}

// MaxPoseFrames: the most sprites of a pose.
const MaxPoseFrames = 8

// Controls.
const (
	CtrlShoot = 0 // up jumps, fire shoots
	CtrlJump  = 1 // fire jumps, no shots
)

// What a fall from high up does.
const (
	FallNothing = 0
	FallEnergy  = 1
	FallDeath   = 2
	FallModes   = 3
)

// FallNames for the editor.
var FallNames = [FallModes]string{"does nothing", "costs energy", "costs a life"}

// Where the player starts again after losing a life.
const (
	BackCheck   = 0 // at the last save point, else at the start
	BackRoom    = 1 // where he came into the room
	BackChoices = 2
)

// BackNames for the editor.
var BackNames = [BackChoices]string{"at the last save point or start", "where he entered the room"}

// Hero: the player of a jump and run – his pictures, his size and how he moves.
type Hero struct {
	Tall    bool         `json:"tall"`    // two sprites high
	Control int          `json:"control"` // CtrlShoot, CtrlJump
	Poses   [Poses][]int `json:"poses"`   // sprites of every pose, looking to the right
	Split   int          `json:"split"`   // tall: lines the upper sprite lies above the lower one
	Height  int          `json:"height"`  // of his body standing, in pixels
	Low     int          `json:"low"`     // … ducked
	Width   int          `json:"width"`
	Jump    int          `json:"jump"`    // characters
	Speed   int          `json:"speed"`   // 1/8 pixels per frame
	Crawl   int          `json:"crawl"`   // 1/8 pixels per frame
	Gravity int          `json:"gravity"` // 1/256 pixels per frame²
	Accel   int          `json:"accel"`   // 1/256 pixels per frame²
	Step    int          `json:"step"`    // pixels per picture while running
	// shooting
	FireRate  int  `json:"fireRate"`       // frames between two shots
	Ammo      bool `json:"ammo,omitempty"` // his shots are counted
	AmmoStart int  `json:"ammoStart"`      // at the start of the game
	AmmoAdd   int  `json:"ammoAdd"`        // in a pickup
	// grenades (space or the second fire button)
	Grenades  bool `json:"grenades"`
	Fire2     bool `json:"fire2,omitempty"` // … also with the second fire button (POT X)
	GrenStart int  `json:"grenStart"`       // at the start of the game
	GrenAdd   int  `json:"grenAdd"`         // in a pickup
	GrenHits  int  `json:"grenHits"`        // hits an explosion takes
	GrenRange int  `json:"grenRange"`       // pixels around it
	GrenFuse  int  `json:"grenFuse"`        // frames until it explodes
	Throw     int  `json:"throw"`           // 1/8 pixels per frame
	// falling and losing a life
	FallMode   int `json:"fallMode"`
	FallChars  int `json:"fallChars"`  // from this depth on
	FallDamage int `json:"fallDamage"` // energy; an eighth of the full energy more for every character deeper
	Back       int `json:"back"`       // BackCheck, BackRoom
}

// NewHero: the movement of the test room (4 characters high, 1.75 pixels per frame).
func NewHero() Hero {
	return Hero{Split: 12, Height: 20, Low: 15, Width: 10, Jump: 4, Speed: 14, Crawl: 6, Gravity: 48, Accel: 40, Step: 5,
		FireRate: 9, AmmoStart: 30, AmmoAdd: 10, GrenStart: 3, GrenAdd: 3, GrenHits: 4, GrenRange: 28, GrenFuse: 60, Throw: 16,
		FallMode: FallNothing, FallChars: 8, FallDamage: 16}
}

// SetTall changes the size with the measures that belong to it.
func (h *Hero) SetTall(tall bool) {
	if h.Tall == tall {
		return
	}
	h.Tall = tall
	h.Height = 20
	if tall {
		h.Height = 32
	}
}

func (h *Hero) fix() {
	d := NewHero()
	if h.Height == 0 {
		h.Height = d.Height
	}
	set := func(v *int, def, lo, hi int) {
		if *v == 0 && lo > 0 {
			*v = def
		}
		*v = clamp(*v, lo, hi)
	}
	set(&h.Split, d.Split, 0, 21)
	set(&h.Height, d.Height, 12, 40)
	set(&h.Low, d.Low, 8, 20)
	h.Low = min(h.Low, h.Height)
	set(&h.Width, d.Width, 6, 20)
	h.Width &^= 1
	set(&h.Jump, d.Jump, 1, 8)
	set(&h.Speed, d.Speed, 4, 24)
	set(&h.Crawl, d.Crawl, 2, 16)
	set(&h.Gravity, d.Gravity, 24, 96)
	set(&h.Accel, d.Accel, 8, 255)
	set(&h.Step, d.Step, 2, 16)
	set(&h.FireRate, d.FireRate, 2, 60)
	set(&h.AmmoStart, 0, 0, 99)
	set(&h.AmmoAdd, d.AmmoAdd, 1, 99)
	set(&h.GrenStart, 0, 0, 99)
	set(&h.GrenAdd, d.GrenAdd, 1, 99)
	set(&h.GrenHits, d.GrenHits, 1, 100)
	set(&h.GrenRange, d.GrenRange, 8, 80)
	set(&h.GrenFuse, d.GrenFuse, 15, 200)
	set(&h.Throw, d.Throw, 4, 32)
	set(&h.FallMode, 0, 0, FallModes-1)
	set(&h.FallChars, d.FallChars, 3, 24)
	set(&h.FallDamage, d.FallDamage, 0, 255)
	set(&h.Back, 0, 0, BackChoices-1)
	set(&h.Control, 0, 0, 1)
	for i := range h.Poses {
		if len(h.Poses[i]) > MaxPoseFrames {
			h.Poses[i] = h.Poses[i][:MaxPoseFrames]
		}
	}
}

func (h *Hero) check() error {
	if h.Height < 1 || h.Width < 2 || h.Jump < 1 || h.Gravity < 1 {
		return errors.New("the measures of the player are missing")
	}
	return nil
}

// UsedPoses: the poses a figure of this size and control needs, in the order of the editor.
func (h *Hero) UsedPoses() []int {
	shoot := h.Control == CtrlShoot
	var l []int
	l = append(l, PoseStand, PoseRun, PoseJump, PoseFall, PoseClimb)
	if h.Tall {
		l = append(l, PoseUpperStand, PoseUpperRun, PoseUpperAir, PoseClimbUpper)
	}
	l = append(l, PoseDuck, PoseCrawl)
	if shoot {
		l = append(l, PoseAimSide, PoseAimUpSide, PoseAim, PoseAimDownSide, PoseAimDown)
		if !h.Tall {
			l = append(l, PoseRunAimSide, PoseRunAimUp, PoseRunAimDown)
		}
		l = append(l, PoseDuckShoot)
	}
	if h.Grenades {
		l = append(l, PoseThrow, PoseDuckThrow)
	}
	return append(l, PoseDead)
}

// PoseHint: what kind of sprite a pose of this figure is ("" one sprite for the whole figure).
func (h *Hero) PoseHint(pose int) string {
	if !h.Tall {
		return ""
	}
	switch pose {
	case PoseStand, PoseRun, PoseJump, PoseFall, PoseClimb:
		return "legs"
	case PoseDuck, PoseCrawl, PoseDuckShoot, PoseDuckThrow, PoseDead:
		return "one sprite"
	}
	return "upper body"
}

// frames: the sprites of a pose that exist; else those of the pose nearest to it.
func (h *Hero) frames(pose, n int) ([]int, int) {
	own := func(ps int) []int {
		var l []int
		for _, f := range h.Poses[ps] {
			if f >= 0 && f < n {
				l = append(l, f)
			}
		}
		return l
	}
	chain := map[int][]int{
		PoseRun: {PoseStand}, PoseJump: {PoseRun, PoseStand}, PoseFall: {PoseJump, PoseStand}, PoseStand: {PoseRun},
		PoseDuck: {PoseCrawl, PoseStand}, PoseCrawl: {PoseDuck, PoseStand}, PoseClimb: {PoseStand},
		PoseDuckThrow: {PoseDuckShoot, PoseDuck, PoseStand}, PoseDuckShoot: {PoseDuck, PoseStand}, PoseDead: {PoseDuck, PoseStand},
	}
	base := []int{PoseAimSide, PoseStand}
	if h.Tall {
		base = []int{PoseAimSide, PoseUpperStand}
		chain[PoseUpperStand] = []int{PoseAimSide}
		chain[PoseUpperRun] = []int{PoseUpperStand, PoseAimSide}
		chain[PoseUpperAir] = []int{PoseUpperStand, PoseAimSide}
		chain[PoseClimbUpper] = []int{PoseUpperStand, PoseAimSide}
	}
	for _, ps := range []int{PoseAim, PoseAimUpSide, PoseAimSide, PoseAimDownSide, PoseAimDown, PoseThrow} {
		chain[ps] = base
	}
	for ps, aim := range map[int]int{PoseRunAimUp: PoseAimUpSide, PoseRunAimSide: PoseAimSide, PoseRunAimDown: PoseAimDownSide} {
		chain[ps] = []int{PoseRunAimSide, aim, PoseRun, PoseStand}
	}
	if l := own(pose); len(l) > 0 {
		return l, pose
	}
	for _, ps := range chain[pose] {
		if l := own(ps); len(l) > 0 {
			return l, ps
		}
	}
	return nil, -1
}

// PoseFrom: the pose whose sprites a pose shows: itself, or the nearest one when it is empty (-1:
// there is none).
func (h *Hero) PoseFrom(pose, n int) int {
	_, ps := h.frames(pose, n)
	return ps
}

// HasSprites: at least one pose has a picture.
func (h *Hero) HasSprites(n int) bool {
	for ps := range h.Poses {
		for _, f := range h.Poses[ps] {
			if f >= 0 && f < n {
				return true
			}
		}
	}
	return false
}

// heroSprites collects the sprites of the poses (and their mirrored ones) and makes the pose
// tables; it returns the pointer of the first sprite.
func (g *gen) heroSprites(climb bool) int {
	h := &g.p.Hero
	used := map[int]bool{}
	for _, ps := range h.UsedPoses() {
		used[ps] = climb || ps != PoseClimb && ps != PoseClimbUpper // (no ladder: he never climbs)
	}
	g.pfr = nil
	for ps := 0; ps < Poses; ps++ {
		if !used[ps] {
			g.psr, g.psl, g.pscn = append(g.psr, 0), append(g.psl, 0), append(g.pscn, 1)
			continue
		}
		fr, _ := h.frames(ps, len(g.p.Sprites))
		if len(fr) == 0 {
			fr = []int{-1}
		}
		at := len(g.pfr)
		if h.Pairs(g.p.Sprites) { // mirrored while playing (see mirspr)
			for _, f := range fr {
				g.heroPair(f, ps != PoseClimb)
			}
			g.psr, g.psl, g.pscn = append(g.psr, at), append(g.psl, at), append(g.pscn, len(fr))
			continue
		}
		for _, f := range fr {
			g.pfr = append(g.pfr, g.addSprite(sref{idx: f}))
		}
		left := at
		if ps != PoseClimb && ps != PoseClimbUpper && fr[0] >= 0 { // seen from behind: no left side
			left = len(g.pfr)
			for _, f := range fr {
				g.pfr = append(g.pfr, g.addSprite(sref{idx: f, mirror: true}))
			}
		}
		g.psr, g.psl, g.pscn = append(g.psr, at), append(g.psl, left), append(g.pscn, len(fr))
	}
	return g.pfr[0]
}

// Pairs: a whole figure with pictures of two sprites (one above the other or side by side).
func (h *Hero) Pairs(sp []c64.Sprite) bool {
	if h.Tall {
		return false
	}
	for _, ps := range h.UsedPoses() {
		for _, f := range h.Poses[ps] {
			if IsPair(sp, f) {
				return true
			}
		}
	}
	return false
}

// IsPair: sprite i and the next one form a figure.
func IsPair(sp []c64.Sprite, i int) bool {
	return i >= 0 && i+1 < len(sp) && sp[i].Pair != c64.PairNone
}

// heroPair adds a picture of the player: one sprite or a figure of two.
func (g *gen) heroPair(f int, mirror bool) {
	sp := g.p.Sprites
	a, b, x, x2, y := g.addSprite(sref{idx: f, high: true}), 0, 0, 0, 0
	if IsPair(sp, f) {
		b = g.addSprite(sref{idx: f + 1, high: true})
		if sp[f].Pair == c64.PairOver {
			x = int(sp[f].OffX)
			x2, y = x, 21
		} else {
			x, x2 = -12, 12
		}
	}
	m := 0
	if mirror {
		m = 1
	}
	g.pfr, g.pfr2 = append(g.pfr, a), append(g.pfr2, b)
	g.pfdx, g.pfdx2, g.pfdy, g.pfm = append(g.pfdx, x&255), append(g.pfdx2, x2&255), append(g.pfdy, y), append(g.pfm, m)
}

// reversed: a table with the pixels of a byte in the other order (w bits each).
func reversed(w int) []int {
	var t []int
	for v := 0; v < 256; v++ {
		r := 0
		for i := 0; i < 8; i += w {
			r |= v >> i & (1<<w - 1) << (8 - w - i)
		}
		t = append(t, r)
	}
	return t
}

// jumpSpeed: the speed at the start of a jump (1/256 pixels per frame) that lifts the figure n
// characters and a little more.
func (h *Hero) jumpSpeed() int {
	d := float64(h.Jump*8+3) * 256
	return int(math.Ceil(math.Sqrt(2*float64(h.Gravity)*d) + float64(h.Gravity)/2))
}

func (g *gen) heroConsts(w func(string, ...any), flags map[string]bool) {
	p := g.p
	h := &p.Hero
	flags["TALL"] = h.Tall
	pairs := h.Pairs(p.Sprites)
	flags["PAIRS"] = pairs
	flags["FIREJUMP"] = h.Control == CtrlJump
	flags["FALLHURT"] = h.FallMode == FallEnergy
	flags["FALLDEAD"] = h.FallMode == FallDeath
	flags["GRENADES"] = h.Grenades
	flags["FIRE2"] = h.Fire2
	flags["GONE"] = !p.Respawn
	flags["AMMO"] = h.CountsShots()
	flags["CANIM"] = len(g.colAnims()) > 0
	flags["BOSSBAR"] = p.hasField(FieldBoss)
	flags["OBJECTS"] = p.hasObjects()
	flags["HINTS"] = p.hasHints()
	flags["BACKROOM"] = h.Back == BackRoom
	fwpx := g.fw * 8
	// the change of the room at the sides: with the HUD beside the field the sprite must not
	// reach over it
	xl, xr, shift := -4, fwpx+4, fwpx
	x0, x1 := h.Width/2, fwpx-h.Width/2 // a closed side
	if p.HUD.Pos >= HUDRight {
		xl, xr, shift = 12, fwpx-12, fwpx-26
		x0, x1 = 12, fwpx-13
		if pairs { // up to two sprites wide
			xl, xr, shift = 24, fwpx-24, fwpx-50
			x0, x1 = 24, fwpx-25
		}
	}
	hys := 8
	if g.fh > 20 { // (the line of the feet must stay below 256)
		hys = clamp(23-h.Height/2-2, 1, 4)
	}
	js, sp := h.jumpSpeed(), h.Speed*32
	for _, c := range []struct {
		n string
		v int
	}{{"HALF", h.Width / 2}, {"HSTAND", h.Height}, {"HLOW", min(h.Low, h.Height)}, {"TOPOFF", h.Split}, {"REACH", 8},
		{"HANDS", min(16, h.Height-4)}, {"GRAV", h.Gravity}, {"ACC", h.Accel}, {"CRAWL", h.Crawl * 32 & 255}, {"CRAWLH", h.Crawl * 32 >> 8},
		{"JVL", js & 255}, {"JVH", js >> 8}, {"SPL", sp & 255}, {"SPH", sp >> 8}, {"STEPPX", h.Step * 8}, {"HYS", hys},
		{"MIRBUF", ptr0 + maxSpr - 4}, {"XLEFT", xl}, {"XRIGHT", xr}, {"XSHIFT", shift}, {"XWALL0", x0}, {"XWALL1", x1},
		{"FALLPX", min(255, h.FallChars*8)}, {"FALLDMG", h.FallDamage}, {"FALLMORE", max(1, p.Energy/8)},
		{"POSESTAND", PoseStand}, {"POSERUN", PoseRun}, {"POSEJUMP", PoseJump}, {"POSEFALL", PoseFall}, {"POSEDUCK", PoseDuck},
		{"POSECRAWL", PoseCrawl}, {"POSECLIMB", PoseClimb}, {"POSEDUCKSH", PoseDuckShoot}, {"POSEAIM", PoseAim},
		{"POSERUNAIM", PoseRunAimUp}, {"POSECLIMBUP", PoseClimbUpper}, {"POSEUPSTAND", PoseUpperStand},
		{"POSEUPRUN", PoseUpperRun}, {"POSEUPAIR", PoseUpperAir}, {"POSEDEAD", PoseDead}, {"POSETHROW", PoseThrow}, {"POSEDUCKTH", PoseDuckThrow},
		{"GFUSE", clamp(h.GrenFuse, 1, 255)}, {"GRAD", h.GrenRange}, {"GDMG", h.GrenHits}, {"GADD", h.GrenAdd}, {"EGRAV", enemyGravity},
		{"GSTART", h.GrenStart}, {"GFULL", max(h.GrenStart, h.GrenAdd)}, {"ASTART", h.AmmoStart}, {"AADD", h.AmmoAdd}, {"AFULL", max(h.AmmoStart, h.AmmoAdd)}} {
		w("%-11s = %d", c.n, c.v)
	}
}

// heroTables: the poses, the rows of the flags and the places where shots begin.
func (g *gen) heroTables(put func(string, []int)) {
	h := &g.p.Hero
	put("pfr", g.pfr)
	pairs := h.Pairs(g.p.Sprites)
	if pairs {
		put("pfr2", g.pfr2)
		put("pfdx", g.pfdx)
		put("pfdx2", g.pfdx2)
		put("pfdy", g.pfdy)
		put("pfm", g.pfm)
		put("revh", reversed(1))
		put("revm", reversed(2))
	}
	put("psr", g.psr)
	put("psl", g.psl)
	put("pscn", g.pscn)
	var cl, ch []int
	for i := 0; i < 32; i++ {
		a := 0xb760 // rbot
		switch {
		case i < 4:
			a = 0xb720 // rtop
		case i < 4+g.fh:
			a = 0xb400 + (i-4)*g.fw
		}
		cl, ch = append(cl, a&255), append(ch, a>>8)
	}
	put("crl", cl)
	put("crh", ch)
	shot := g.types[6]
	cx, cy := (shot.x0+shot.x1)/2, (shot.y0+shot.y1)/2
	mx, my := []int{5, 9, 10, 9, 5}, []int{32, 28, 21, 14, 9}
	if !h.Tall {
		mx, my = []int{4, 8, 9, 8, 4}, []int{34, 29, 21, 13, 6}
	}
	if pairs {
		mx = []int{4, 12, 14, 12, 4}
	}
	var x, y, d []int
	for side := 0; side < 2; side++ {
		sg := 1 - 2*side
		for low := 0; low < 2; low++ {
			for a := 0; a < 5; a++ {
				if low == 1 {
					x, y, d = append(x, sg*9-cx), append(y, h.Low*8/15+cy), append(d, []int{DirRight, DirLeft}[side])
					continue
				}
				x, y = append(x, sg*mx[a]-cx), append(y, my[a]*h.Height/32+cy)
				d = append(d, (8+sg*a)%8)
			}
		}
	}
	g.groundTables(put)
	put("shmx", x)
	put("shmy", y)
	put("shdr", d)
}

// enemyGravity of enemies and grenades (1/256 pixels per frame²).
const enemyGravity = 44

// groundTables: what the enemies on the ground and the grenades need.
func (g *gen) groundTables(put func(string, []int)) {
	p := g.p
	var p2, sight, mem, rush, vl, vh, drop, angry []int
	most := p.FollowSpeed()
	for t := range g.types {
		if t < 1 || t > len(p.Enemies) {
			p2, sight, mem, rush, vl, vh, drop = append(p2, 0), append(sight, 0), append(mem, 0), append(rush, 0), append(vl, 0), append(vh, 0), append(drop, 0)
			angry = append(angry, 0)
			continue
		}
		e := &p.Enemies[t-1]
		v := 0
		if e.Jump > 0 {
			d := float64(clamp(e.Jump, 1, 8)*8+4) * 256
			v = int(math.Sqrt(2*enemyGravity*d)) + enemyGravity/2
		}
		dr := 0
		if e.Drop {
			dr = 1
		}
		p2, sight = append(p2, clamp(e.Size, 0, Sizes-1)), append(sight, clamp(e.Sight, 1, 40)*4)
		mem = append(mem, clamp(e.Memory*50/4, 1, 255)) // every 4th frame counts
		rush = append(rush, clamp(e.Rush, 0, most))
		angry = append(angry, clamp(e.Angry, 0, most))
		vl, vh, drop = append(vl, v&255), append(vh, v>>8), append(drop, dr)
	}
	put("tp2", p2)
	put("tsight", sight)
	put("tmem", mem)
	put("trush", rush)
	put("tjvl", vl)
	put("tjvh", vh)
	put("tdrop", drop)
	put("tangry", angry)
	h := &p.Hero
	if !h.Grenades {
		return
	}
	gr := g.types[8]
	cy := (gr.y0 + gr.y1) / 2
	put("gty", []int{h.Height*3/4 + cy, min(h.Low, h.Height)*2/3 + 2 + cy})
	up := []int{-h.Throw * 32 * 3 / 2, -h.Throw * 32 / 2} // ducked: flatter
	across := []int{h.Throw * 32, h.Throw * 36}
	lo := func(v []int) []int { return []int{v[0] & 255, v[1] & 255} }
	hi := func(v []int) []int { return []int{v[0] >> 8 & 255, v[1] >> 8 & 255} }
	put("gtvyl", lo(up))
	put("gtvyh", hi(up))
	put("gtvxl", lo(across))
	put("gtvxh", hi(across))
}

// cell flags of the engine
const flThru = 8

var cellFlags = map[byte]byte{ActNone: 0, ActWall: 1, ActDeath: 2, ActThru: flThru, ActLadder: 16}

// PoseSummary: for the memory display: the sprites the player needs, with the mirrored ones.
func (p *Project) PoseSummary() string {
	n := map[int]bool{}
	for _, ps := range p.Hero.UsedPoses() {
		for _, f := range p.Hero.Poses[ps] {
			if f >= 0 && f < len(p.Sprites) {
				n[f] = true
			}
		}
	}
	return fmt.Sprint(len(n))
}
