// Package game is the game of C64 JumpRun Maker (jump and run, seen from the side): the project (map, action layer,
// sprites, enemies, story, HUD, sounds, pictures, music) and the generator that turns it into a
// C64 program and its ACME source.
package game

import (
	"encoding/json"
	"errors"
	"fmt"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/charmap"
)

// HUD positions.
const (
	HUDTop    = 0 // 40 × 5 above, play field 40 × 20
	HUDBottom = 1 // 40 × 5 below
	HUDRight  = 2 // 10 × 25 right, play field 30 × 25
	HUDLeft   = 3 // 10 × 25 left
)

// Action kinds (one per map cell, on the layer above the map).
const (
	ActNone    = 0
	ActWall    = 1  // solid: carries, stops from all sides
	ActDeath   = 2  // costs a life
	ActStart   = 3  // start of the player (N: number; Target: goal it leads back to)
	ActGoal    = 4  // goal (N: number; Target: start it leads to, 0 = game won)
	ActEnemy   = 5  // start of an enemy (Enemy: type 0..4, AI)
	ActStory   = 6  // story point N (1..100)
	ActDoor    = 7  // wall, open from story point N (0: from the start) until story point Until
	ActEnergy  = 8  // extra energy (vanishes)
	ActLife    = 9  // extra life (vanishes)
	ActKey     = 10 // a key (N: colour 1 red, 2 blue, 3 yellow), vanishes
	ActLock    = 11 // a locked door (N: colour): opens with a key of its colour, the key is used up
	ActSwitch  = 12 // a switch (N: 1..16): opens all gates with its number
	ActGate    = 13 // a gate (N: 1..16): wall until its switch is touched
	ActCheck   = 14 // a save point: after losing a life the player starts here
	ActThru    = 15 // carries from above, open from below
	ActLadder  = 16 // a ladder
	ActAir     = 17 // nothing, whatever its character is
	ActGren    = 18 // grenades to pick up
	ActStation = 19 // a station: recharges energy, grenades, ammunition (Fill)
	ActAmmo    = 20 // ammunition to pick up
	ActKinds   = 21
)

// IsCell: kinds that only say what a cell is (instead of the property of its character).
func IsCell(kind int) bool {
	switch kind {
	case ActWall, ActDeath, ActThru, ActLadder, ActAir:
		return true
	}
	return false
}

// IsWide: things that often cover several cells (doors, computers, stations …): painted by dragging.
func IsWide(kind int) bool {
	switch kind {
	case ActStory, ActDoor, ActLock, ActGate, ActSwitch, ActGoal, ActCheck, ActStation:
		return true
	}
	return false
}

// ActNames for the editor.
var ActNames = [ActKinds]string{"Nothing", "Wall", "Death", "Start", "Goal", "Enemy", "Story point", "Door", "Extra energy", "Extra life", "Key", "Locked door", "Switch", "Gate", "Save point", "Platform", "Ladder", "Air", "Grenades", "Recharge station", "Ammunition"}

// KeyNames: the colours of the keys (N of a key or a locked door).
var KeyNames = [4]string{"", "Red", "Blue", "Yellow"}

// KeyColors: their C64 colours.
var KeyColors = [4]byte{1, 2, 6, 7}

// MaxSwitch: switches and gates are numbered 1..MaxSwitch.
const MaxSwitch = 16

// Enemy AI.
const (
	AIChase   = 0 // follows the player
	AIRandom  = 1 // walks to and fro at random
	AIWait    = 2 // walks at random and waits
	AIFlee    = 3 // runs away from the player
	AIStory   = 4 // stands; touching it shows a dialog
	AIPatrolH = 5 // walks left and right, turns at walls
	AIPatrolV = 6 // walks up and down, turns at walls
	AIWalk    = 7 // on the ground: to and fro
	AIGuard   = 8 // on the ground: to and fro, notices the player and follows him
	AISentry  = 9 // on the ground: stands, notices the player, follows him, goes back
	AIs       = 10
)

// AINames for the editor.
var AINames = [AIs]string{"Flies after the player", "Flies at random", "Flies and waits", "Flies from the player", "Stands there (dialog)", "Flies left / right", "Flies up / down",
	"Walks to and fro", "Guard: notices you, follows", "Sentry: stands, notices you"}

// AIOrder: the order in the editor (the ones on the ground first).
var AIOrder = [AIs]int{AIWalk, AIGuard, AISentry, AIStory, AIPatrolH, AIPatrolV, AIRandom, AIWait, AIChase, AIFlee}

// IsGround: enemies with gravity.
func IsGround(ai int) bool { return ai >= AIWalk && ai < AIs }

// Directions of the sprite sets: the 8 directions and standing.
const (
	DirUp = iota
	DirUpRight
	DirRight
	DirDownRight
	DirDown
	DirDownLeft
	DirLeft
	DirUpLeft
	DirStand
	Dirs
)

// DirNames for the editor.
var DirNames = [Dirs]string{"Up", "Up right", "Right", "Down right", "Down", "Down left", "Left", "Up left", "Standing"}

// Action is one cell of the action layer.
type Action struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Kind   int  `json:"kind"`
	N      int  `json:"n,omitempty"`      // story / door: story point; start / goal: number
	Target int  `json:"target,omitempty"` // goal: start it leads to; start: goal it leads back to
	Enemy  int  `json:"enemy,omitempty"`  // enemy type 0..4
	AI     int  `json:"ai,omitempty"`
	Mortal bool `json:"mortal,omitempty"` // a figure that stands there: can be shot
	Speed  int  `json:"speed,omitempty"`  // enemy: own speed in 1/4 pixels per frame (0: the speed of its type, SpeedStand: stands)
	Beaten int  `json:"beaten,omitempty"` // enemy: defeating him counts as this story point (0: none)
	Until  int  `json:"until,omitempty"`  // door: closed again from this story point on (0: never)
	// objects (see CanUse, CanNeed, CanChange)
	Use    bool   `json:"use,omitempty"`    // works with down in front of it, not by touching it
	Need   int    `json:"need,omitempty"`   // works only from this story point on (0: always)
	Change bool   `json:"change,omitempty"` // done: the cell shows After
	After  uint16 `json:"after,omitempty"`
	Fill   int    `json:"fill,omitempty"` // station: FillEnergy + FillGrenades + FillAmmo
	Once   bool   `json:"once,omitempty"` // station: works once
}

// What a station recharges (bits of Action.Fill).
const (
	FillEnergy   = 1
	FillGrenades = 2
	FillAmmo     = 4
)

// FillNames for the editor (bit 0, 1, 2).
var FillNames = [3]string{"Energy", "Grenades", "Ammunition"}

// CanUse: kinds that can wait for down instead of working by touch.
func CanUse(a *Action) bool {
	switch a.Kind {
	case ActStory, ActSwitch, ActGoal, ActCheck, ActStation:
		return true
	case ActStart:
		return a.Target > 0
	}
	return false
}

// CanNeed: kinds that can wait for a story point.
func CanNeed(kind int) bool { return kind == ActSwitch || kind == ActGoal || kind == ActStation }

// CanChange: kinds whose cell can look different when they are done.
func CanChange(a *Action) bool {
	return a.Kind == ActStory || a.Kind == ActSwitch || a.Kind == ActStation && a.Once
}

// MaxEnemySpeed: the fastest own speed of an enemy (in 1/4 pixels per frame: 4 pixels).
const MaxEnemySpeed = 16

// Speeds to choose from (1/4 pixels per frame).
const (
	SpeedStand = -1 // Action.Speed: stands
	SpeedSlow  = 2
	SpeedWalk  = 4
	SpeedFast  = 6
)

// Follows: behaviours that go after the player.
func Follows(ai int) bool { return ai == AIChase || ai == AIGuard || ai == AISentry }

// FollowSpeed: the fastest an enemy goes after the player: always a little slower than he runs.
func (p *Project) FollowSpeed() int { return max(1, (p.Hero.Speed-1)/2) }

// EnemySpeed: the speed of the enemy at a (1/4 pixels per frame, 0: stands).
func (p *Project) EnemySpeed(a *Action) int {
	v := clamp(a.Speed, 0, MaxEnemySpeed)
	switch {
	case a.Speed < 0:
		return 0
	case a.Speed == 0:
		v = clamp(p.Enemies[clamp(a.Enemy, 0, 4)].Speed, 0, MaxEnemySpeed)
	}
	if Follows(a.AI) {
		v = min(v, p.FollowSpeed())
	}
	return v
}

// Frames: the sprites of one direction (up to 3, played 1 2 3 2); -1: none.
type Frames [3]int

// Actor: the sprites of the player or an enemy type.
type Actor struct {
	Name   string       `json:"name"`
	Frames [Dirs]Frames `json:"frames"`
	Mirror bool         `json:"mirror"`          // left directions: the right ones mirrored
	Speed  int          `json:"speed"`           // enemies: 1/4 pixels per frame (0: stands)
	Hits   int          `json:"hits"`            // enemies: shots needed
	Damage int          `json:"damage"`          // enemies: energy taken on touch
	Points int          `json:"points"`          // enemies: score
	Shoots bool         `json:"shoots"`          // enemies: shoots at the player
	Shots  int          `json:"shots,omitempty"` // enemies: shot pattern (ShotAimed …)
	Size   int          `json:"size,omitempty"`  // enemies: SizeOne, SizeTall, SizeLong
	Second [Dirs]Frames `json:"second"`          // the second sprite: above the first, or in front of it
	Third  [Dirs]Frames `json:"third"`           // 2 × 2: above the first …
	Fourth [Dirs]Frames `json:"fourth"`          // … and above the second
	Sight  int          `json:"sight"`           // on the ground: sees the player so many characters far
	Memory int          `json:"memory"`          // … follows him so many seconds after seeing him
	Rush   int          `json:"rush"`            // … so fast (1/4 pixels per frame)
	Jump   int          `json:"jump"`            // … jumps so many characters high (0: not)
	Drop   bool         `json:"drop,omitempty"`  // … follows him over edges
	Boss   bool         `json:"boss,omitempty"`  // enemies: shoots more with half its hits left; the game remembers its hits
	Angry  int          `json:"angry"`           // a boss with half its hits left: speed (1/4 pixels per frame)
}

// Sizes of enemies.
const (
	SizeOne  = 0
	SizeTall = 1 // two sprites on top of each other
	SizeLong = 2 // two sprites side by side
	SizeBig  = 3 // 2 × 2 sprites
	Sizes    = 4
)

// SizeNames for the editor.
var SizeNames = [Sizes]string{"1 sprite", "2 high", "2 long", "2 × 2"}

// Shot patterns of enemies.
const (
	ShotAimed  = 0 // one shot at the player
	ShotSpread = 1 // three shots: at the player and to both sides
	ShotCross  = 2 // four shots: up, right, down, left
	ShotDiag   = 3 // four shots: the diagonals
	ShotKinds  = 4
)

// ShotNames for the editor.
var ShotNames = [ShotKinds]string{"At the player", "Spread of three", "Cross +", "Cross ×"}

// Shot: the sprites of a shot (up to 4, looped).
type Shot struct {
	Frames [4]int `json:"frames"`
	Speed  int    `json:"speed"`
}

// HUDField: a place on the HUD the game fills.
type HUDField struct {
	Kind int `json:"kind"` // HUDEnergy, …
	X    int `json:"x"`
	Y    int `json:"y"`
	Len  int `json:"len"`
}

// HUD fields.
const (
	FieldEnergy = 0 // bar
	FieldLives  = 1 // digits
	FieldScore  = 2 // 6 digits
	FieldStory  = 3 // 3 digits
	FieldHearts = 4 // a heart per life
	FieldKeys   = 5 // the keys held (3 places: red, blue, yellow)
	FieldGren   = 6 // grenades (2 digits)
	FieldAmmo   = 7 // ammunition (2 digits)
	FieldBoss   = 8 // bar: the hits the boss has left
	FieldKinds  = 9
)

// FieldNames for the editor.
var FieldNames = [FieldKinds]string{"Energy bar", "Lives (number)", "Score", "Story point", "Lives (hearts)", "Keys", "Grenades", "Ammunition", "Boss energy bar"}

// HUD: position, its characters and colours, and the fields.
type HUD struct {
	Pos    int        `json:"pos"`
	Chars  []byte     `json:"chars"`  // w × h (screen codes; side HUD: characters of the map)
	Colors []byte     `json:"colors"` // w × h
	Fields []HUDField `json:"fields"`
}

// Picture: a title, game over or won picture (bitmap as on the C64).
type Picture struct {
	Multi  bool   `json:"multi"`
	Bitmap []byte `json:"bitmap"` // 8000
	Screen []byte `json:"screen"` // 1000
	Color  []byte `json:"color"`  // 1000 (multicolour)
	BG     byte   `json:"bg"`
	Border byte   `json:"border"`
}

// Sound events.
const (
	SndShot = iota
	SndEnemyHit
	SndEnemyDead
	SndPlayerHit
	SndPlayerDead
	SndEnergy
	SndLife
	SndDoor
	SndStory
	SndDialog
	SndSection
	SndGoal
	SndWalk      // the player walks (repeated)
	SndEnemyWalk // enemies walk (repeated)
	SndJump      // the player jumps
	SndLand      // … lands after a fall
	SndThrow     // … throws a grenade
	SndBoom      // it explodes
	SndAlert     // an enemy notices the player
	SndEvents
)

// SoundEventNames for the editor.
var SoundEventNames = [SndEvents]string{"Shot", "Enemy hit", "Enemy defeated", "Player hit", "Player loses a life", "Extra energy", "Extra life", "Door opens", "Story point", "Next dialog page", "Next section", "Goal", "Player walks", "Enemy walks", "Player jumps", "Player lands", "Grenade thrown", "Explosion", "Enemy notices the player"}

// Project is a game.
type Project struct {
	Format  string           `json:"format"`
	Version int              `json:"version"`
	Map     *charmap.Project `json:"map"`
	Actions []Action         `json:"actions"`
	// Edges: for every section, closed edges (bit 0 up, 1 right, 2 down, 3 left)
	Edges   []byte       `json:"edges"`
	Sprites []c64.Sprite `json:"sprites"`
	SprMC1  byte         `json:"sprMC1"`
	SprMC2  byte         `json:"sprMC2"`
	Hero    Hero         `json:"hero"`
	Enemies [5]Actor     `json:"enemies"`
	Shot    Shot         `json:"shot"`
	EShot   Shot         `json:"enemyShot"`
	Grenade Shot         `json:"grenade"`
	Blast   Shot         `json:"blast"`
	Story   []string     `json:"story"` // dialog of story point 1..100 (index 0 = 1)
	Hints   []string     `json:"hints"` // shown when something needs story point 1..100 and it is the next one
	Hint    string       `json:"hint"`  // … for the ones without a text of their own
	HUD     HUD          `json:"hud"`
	Dialog  DialogBox    `json:"dialog"` // the box of the dialogs
	// pickups and doors: the character (and colour) that replaces them
	EnergyChar   byte `json:"energyChar"`
	EnergyColor  byte `json:"energyColor"`
	EnergyAmount int  `json:"energyAmount"`
	LifeChar     byte `json:"lifeChar"`
	LifeColor    byte `json:"lifeColor"`
	DoorChar     byte `json:"doorChar"`
	DoorColor    byte `json:"doorColor"`
	// play
	Lives        int            `json:"lives"`
	Energy       int            `json:"energy"`
	Border       byte           `json:"border"`
	BG           byte           `json:"bg"`
	Sounds       [SndEvents]int `json:"sounds"`                 // sound per event (library, then own sounds), -1 none
	CustomSounds []Sound        `json:"customSounds,omitempty"` // own sounds (sound generator)
	Title        string         `json:"title"`
	TitlePic     *Picture       `json:"titlePicture,omitempty"`
	GameOverPic  *Picture       `json:"gameOverPicture,omitempty"`
	WonPic       *Picture       `json:"wonPicture,omitempty"`
	SID          []byte         `json:"sid,omitempty"` // PSID file
	SIDSong      int            `json:"sidSong"`
	RoomSongs    []int          `json:"roomSongs,omitempty"`  // tune (subtune 1..) per room, 0 = keep the tune
	Respawn      bool           `json:"respawn,omitempty"`    // defeated enemies are back when the player comes again
	Highscores   bool           `json:"highscores,omitempty"` // a list of the 5 best scores after a game
	God          bool           `json:"-"`                    // test: the player cannot be hurt
}

const formatName = "c64jumprun-game"

// fileVersion: 4 has the letters of the game in the characters 0..63, 2 has the sounds of the grenades, 3 the speeds of enemies in 1/4 pixels.
const fileVersion = 4

// New: an empty game with a small map.
// NewMode makes an empty game in hires or multicolour (fixed for the game).
func NewMode(multi bool) *Project {
	p := New()
	p.Map.Multi = multi
	return p
}

// NewGame makes an empty game: graphics mode, HUD position (both fixed for the game) and a map of
// roomsX × roomsY rooms.
func NewGame(multi bool, hudPos, roomsX, roomsY int) *Project {
	p := NewMode(multi)
	p.SetHUDPos(max(HUDTop, min(HUDLeft, hudPos)))
	fw, fh := FieldSize(p.HUD.Pos)
	p.Map.Resize(max(1, roomsX)*fw, max(1, roomsY)*fh)
	p.fixEdges()
	return p
}

func New() *Project {
	p := &Project{Format: formatName, Version: fileVersion, Map: charmap.New(80, 40, 1, 1), SprMC1: 11, SprMC2: 12,
		Lives: 3, Energy: 64, EnergyAmount: 16, Border: 0, BG: 0, Title: "MY C64 GAME",
		EnergyChar: 32, LifeChar: 32, DoorChar: 32}
	p.Map.Empty = 32
	for i := range p.Map.Map {
		p.Map.Map[i] = 32
	}
	none := Frames{-1, -1, -1}
	p.Hero = NewHero()
	for i := range p.Enemies {
		e := Actor{Name: fmt.Sprintf("Enemy %d", i+1), Speed: SpeedWalk, Hits: 1, Damage: 8, Points: 100, Sight: 12, Memory: 3, Rush: 6, Jump: 4, Angry: SpeedWalk}
		for d := range e.Frames {
			e.Frames[d], e.Second[d], e.Third[d], e.Fourth[d] = none, none, none, none
		}
		p.Enemies[i] = e
	}
	p.Hint = "NOT YET. SOMETHING ELSE COMES FIRST."
	p.Shot = Shot{Frames: [4]int{-1, -1, -1, -1}, Speed: 4}
	p.EShot = Shot{Frames: [4]int{-1, -1, -1, -1}, Speed: 2}
	p.Grenade = Shot{Frames: [4]int{-1, -1, -1, -1}, Speed: 1}
	p.Blast = Shot{Frames: [4]int{-1, -1, -1, -1}, Speed: 1}
	p.Story, p.Hints = make([]string, 100), make([]string, 100)
	for i := range p.Sounds {
		p.Sounds[i] = defaultSound[i]
	}
	p.SetHUDPos(HUDBottom)
	p.reserveFont()
	p.fixDialog()
	return p
}

// HUDSize: width and height of the HUD.
func HUDSize(pos int) (int, int) {
	if pos >= HUDRight {
		return 10, 25
	}
	return 40, 5
}

// FieldSize: width and height of the play field (a section of the map).
func FieldSize(pos int) (int, int) {
	if pos >= HUDRight {
		return 30, 25
	}
	return 40, 20
}

// FieldOrigin: top left of the play field on the screen (characters).
func FieldOrigin(pos int) (int, int) {
	switch pos {
	case HUDTop:
		return 0, 5
	case HUDLeft:
		return 10, 0
	}
	return 0, 0
}

// HUDOrigin: top left of the HUD on the screen.
func HUDOrigin(pos int) (int, int) {
	switch pos {
	case HUDBottom:
		return 0, 20
	case HUDRight:
		return 30, 0
	}
	return 0, 0
}

// SetHUDPos changes the HUD position (a new, empty HUD of the right size).
func (p *Project) SetHUDPos(pos int) {
	w, h := HUDSize(pos)
	if p.HUD.Pos == pos && len(p.HUD.Chars) == w*h {
		return
	}
	p.HUD = HUD{Pos: pos, Chars: make([]byte, w*h), Colors: make([]byte, w*h)}
	for i := range p.HUD.Chars {
		p.HUD.Chars[i] = 32
		p.HUD.Colors[i] = 1
	}
	p.fixEdges()
	p.fixDialog()
}

// FitMap makes an imported map fit a game: the graphics mode of the game (a hires map in a
// multicolour game keeps hires characters: colours 8–15 become 0–7) and whole rooms of rw × rh
// (padded with the empty character). It returns a note for the user ("" when nothing changed).
func FitMap(p *charmap.Project, multi bool, mc1, mc2 byte, rw, rh int) string {
	note := ""
	switch {
	case multi && !p.Multi:
		for i := range p.Colors {
			p.Colors[i] &= 7
		}
		p.MC1, p.MC2 = mc1, mc2
		note = "Hires map: the colours 8–15 became 0–7 (the game is multicolour)."
	case !multi && p.Multi:
		note = "Multicolour map: it shows as hires (the game is hires)."
	}
	p.Multi = multi
	if rw > 0 && rh > 0 {
		w, h := (p.W+rw-1)/rw*rw, (p.H+rh-1)/rh*rh
		if w != p.W || h != p.H {
			p.Resize(w, h)
		}
	}
	return note
}

// Sections: number of sections across and down.
func (p *Project) Sections() (int, int) {
	fw, fh := FieldSize(p.HUD.Pos)
	return (p.Map.W + fw - 1) / fw, (p.Map.H + fh - 1) / fh
}

func (p *Project) fixEdges() {
	sw, sh := p.Sections()
	for len(p.Edges) < sw*sh {
		p.Edges = append(p.Edges, 0)
	}
	p.Edges = p.Edges[:sw*sh]
}

// ActionAt: the action of a cell (nil: none).
func (p *Project) ActionAt(x, y int) *Action {
	for i := range p.Actions {
		if p.Actions[i].X == x && p.Actions[i].Y == y {
			return &p.Actions[i]
		}
	}
	return nil
}

// SetAction puts an action into a cell (kind ActNone removes it).
func (p *Project) SetAction(a Action) {
	for i := range p.Actions {
		if p.Actions[i].X == a.X && p.Actions[i].Y == a.Y {
			if a.Kind == ActNone {
				p.Actions = append(p.Actions[:i], p.Actions[i+1:]...)
			} else {
				p.Actions[i] = a
			}
			return
		}
	}
	if a.Kind != ActNone && a.X >= 0 && a.Y >= 0 && a.X < p.Map.W && a.Y < p.Map.H {
		p.Actions = append(p.Actions, a)
	}
}

// SectionOf: the section of a map cell.
func (p *Project) SectionOf(x, y int) (int, int) {
	fw, fh := FieldSize(p.HUD.Pos)
	return x / fw, y / fh
}

// EnemiesIn: the enemy starts of a section.
func (p *Project) EnemiesIn(sx, sy int) int {
	n := 0
	for _, a := range p.Actions {
		if a.Kind == ActEnemy {
			if x, y := p.SectionOf(a.X, a.Y); x == sx && y == sy {
				n++
			}
		}
	}
	return n
}

// Marshal: the project file (.c64jump).
func (p *Project) Marshal() ([]byte, error) { return json.Marshal(p) }

// Load reads a project file.
func Load(data []byte) (*Project, error) {
	p := New()
	p.Hint = "" // (old games: silent)
	if err := json.Unmarshal(data, p); err != nil {
		return nil, err
	}
	if p.Format != formatName || p.Map == nil {
		return nil, errors.New("not a C64 JumpRun Maker project (.c64jump)")
	}
	for len(p.Story) < 100 {
		p.Story = append(p.Story, "")
	}
	for len(p.Hints) < 100 {
		p.Hints = append(p.Hints, "")
	}
	w, h := HUDSize(p.HUD.Pos)
	if len(p.HUD.Chars) != w*h || len(p.HUD.Colors) != w*h {
		pos := p.HUD.Pos
		p.HUD.Pos = -1
		p.SetHUDPos(pos)
	}
	if p.Version < 2 {
		for e := SndThrow; e < SndEvents; e++ {
			p.Sounds[e] = defaultSound[e]
		}
	}
	if p.Version < 3 {
		for i := range p.Enemies {
			e := &p.Enemies[i]
			e.Speed = clamp(e.Speed, 1, 3) * 4
			e.Angry = e.Speed + 1
		}
	}
	if p.Version < 4 {
		p.reserveFont()
	}
	p.Version = fileVersion
	p.fixDialog()
	p.Hero.fix()
	for i := range p.Enemies {
		p.Enemies[i].Size = clamp(p.Enemies[i].Size, 0, Sizes-1)
	}
	p.fixEdges()
	return p, nil
}

// Clone: a deep copy (for undo).
func (p *Project) Clone() *Project {
	d, _ := json.Marshal(p)
	q, _ := Load(d)
	return q
}

// CountChar: the number of map cells showing character c.
func (p *Project) CountChar(c uint16) int {
	n := 0
	for _, v := range p.Map.Map {
		if v == c {
			n++
		}
	}
	return n
}

// Props of a character: what a cell with it is, everywhere on the map (a cell of its own kind goes first).
const (
	PropNone = iota
	PropWall
	PropThru
	PropLadder
	PropDeath
	Props
)

// PropNames for the editor.
var PropNames = [Props]string{"Nothing (background)", "Wall / floor", "Platform (open from below)", "Ladder", "Deadly"}

// propKind: the cell kind of a property.
var propKind = [Props]int{ActNone, ActWall, ActThru, ActLadder, ActDeath}

// CellKind: what the cell is for the figures: ActNone, ActWall, ActThru, ActLadder or ActDeath
// (doors, gates and other actions do not count).
func (p *Project) CellKind(x, y int) int {
	if x < 0 || y < 0 || x >= p.Map.W || y >= p.Map.H {
		return ActNone
	}
	if a := p.ActionAt(x, y); a != nil && IsCell(a.Kind) {
		if a.Kind == ActAir {
			return ActNone
		}
		return a.Kind
	}
	return propKind[min(int(p.Map.Prop(p.Map.At(x, y))), Props-1)]
}

// CellKinds: CellKind of all cells, row by row.
func (p *Project) CellKinds() []byte {
	out := make([]byte, p.Map.W*p.Map.H)
	for i := range out {
		if i < len(p.Map.Map) {
			out[i] = byte(propKind[min(int(p.Map.Prop(p.Map.Map[i])), Props-1)])
		}
	}
	for _, a := range p.Actions {
		if IsCell(a.Kind) && a.X >= 0 && a.Y >= 0 && a.X < p.Map.W && a.Y < p.Map.H {
			k := a.Kind
			if k == ActAir {
				k = ActNone
			}
			out[a.Y*p.Map.W+a.X] = byte(k)
		}
	}
	return out
}
