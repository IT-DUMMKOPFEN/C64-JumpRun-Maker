package game

import (
	"bytes"
	"fmt"
	"strings"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/charmap"
)

// sprite reference: a sprite of the project, mirrored or not; idx < 0: a ready-made shape
type sref struct {
	idx    int
	mirror bool
	high   bool // behind the sprites below the I/O
}

// underIO: so many sprites lie below the I/O ($d800 .. $dfff).
const underIO = 32

// typeInfo: what the engine needs of an object type
type typeInfo struct {
	frames           [36]int    // pointer per direction and phase
	parts            [3][36]int // … of the second, third and fourth sprite
	x0, x1, y0, y1   int        // box in sprite pixels
	speed, hits, dmg int
	points           int
	shoots           bool
	boss             bool
	shots            int
}

func (g *gen) addSprite(r sref) int {
	key := r.idx*4 + map[bool]int{false: 0, true: 1}[r.mirror] + map[bool]int{false: 0, true: 2}[r.high]
	if p, ok := g.sprIdx[key]; ok {
		return p
	}
	var s c64.Sprite
	switch {
	case r.idx >= 0 && r.idx < len(g.p.Sprites):
		s = g.p.Sprites[r.idx]
	case r.idx == -1:
		s = shape(6, false, 1) // player
	case r.idx == -4:
		s = shape(9, false, 7) // explosion
	case r.idx == -2:
		s = shape(6, false, 2) // enemy
	default:
		s = shape(2, false, 7) // shot
	}
	if r.mirror {
		s.FlipH()
	}
	s.Pair, s.OffX = 0, 0
	for i := range g.sprList { // the same picture again
		if g.sprList[i] == s && (!r.high || i >= underIO) {
			g.sprIdx[key] = ptr0 + i
			return ptr0 + i
		}
	}
	ptr := ptr0 + len(g.sprList)
	g.sprList = append(g.sprList, s)
	g.sprIdx[key] = ptr
	return ptr
}

// shape: a filled circle (radius r) as a ready-made sprite
func shape(r int, multi bool, col byte) c64.Sprite {
	s := c64.Sprite{Multi: multi, Color: col}
	w := 24
	if multi {
		w = 12
	}
	cx, cy := w/2, 10
	for y := 0; y < 21; y++ {
		for x := 0; x < w; x++ {
			dx := x - cx
			if multi {
				dx *= 2
			}
			if dx*dx+(y-cy)*(y-cy)*1 <= r*r*(map[bool]int{true: 4, false: 1}[multi]) {
				if multi {
					s.Set(x, y, 2) // sprite colour
				} else {
					s.Set(x, y, 1)
				}
			}
		}
	}
	return s
}

// enemyFrames: the sprites of an enemy: the first and – for the big ones – the second one. A long
// figure that is mirrored has its halves the other way round.
func (g *gen) enemyFrames(a *Actor, dirs int) (first [36]int, parts [3][36]int) {
	first = g.actorFrames(a, -2, dirs)
	if a.Size == SizeOne {
		return
	}
	rows := [][Dirs]Frames{a.Second}
	if a.Size == SizeBig {
		rows = append(rows, a.Third, a.Fourth)
	}
	for i, fr := range rows {
		b := *a
		b.Frames = fr
		parts[i] = g.actorFrames(&b, -2, dirs)
	}
	if (a.Size == SizeLong || a.Size == SizeBig) && a.Mirror {
		empty := func(d int) bool {
			for _, fr := range append(rows, a.Frames) {
				for _, f := range fr[d] {
					if f >= 0 {
						return false
					}
				}
			}
			return true
		}
		swap := [Dirs]bool{}
		for _, d := range []int{DirLeft, DirUpLeft, DirDownLeft} {
			swap[d] = empty(d)
		}
		for i := range first {
			if swap[i/4] {
				first[i], parts[0][i] = parts[0][i], first[i]
				parts[1][i], parts[2][i] = parts[2][i], parts[1][i]
			}
		}
	}
	return
}

// allDirs: a figure that looks to all sides.
const allDirs = 1<<Dirs - 1

// needs: what the game shows. The sprites of all others do not go into the program.
type needs struct {
	dirs        [5]int // of every enemy type: the directions it looks to (bits); 0: it is not on the map
	shot, eshot bool
	climb       bool
}

func (p *Project) needs() needs {
	n := needs{shot: p.Hero.Control == CtrlShoot}
	for i := range p.Actions {
		a := &p.Actions[i]
		if a.Change && CanChange(a) && p.Map.Prop(a.After) == PropLadder {
			n.climb = true
		}
		if a.Kind != ActEnemy {
			continue
		}
		t := clamp(a.Enemy, 0, len(n.dirs)-1)
		d := 1 << DirStand // (as it appears)
		switch {
		case a.AI == AIStory:
		case a.AI == AIPatrolH || IsGround(a.AI):
			d |= 1<<DirLeft | 1<<DirRight
		case a.AI == AIPatrolV:
			d |= 1<<DirUp | 1<<DirDown
		default:
			d = allDirs
		}
		n.dirs[t] |= d
		n.eshot = n.eshot || p.Enemies[t].Shoots || p.Enemies[t].Boss
	}
	ladder := func(l []uint16) {
		for _, c := range l {
			n.climb = n.climb || p.Map.Prop(c) == PropLadder
		}
	}
	ladder(p.Map.Map)
	for k := range p.Map.Tiles {
		for i := 1; i < p.Map.Phases(k); i++ {
			ladder(p.Map.Phase(k, i).Cells)
		}
	}
	return n
}

// UsedSprites: the sprites of the project that go into the program.
func (p *Project) UsedSprites() map[int]bool {
	g := &gen{p: p, rep: &Report{}, local: map[uint16]byte{}, sprIdx: map[int]int{}}
	g.sprites() // (too many: they are counted all the same)
	out := map[int]bool{}
	for k := range g.sprIdx {
		if i := k >> 2; i >= 0 && i < len(p.Sprites) {
			out[i] = true
		}
	}
	return out
}

// actorFrames: the sprites of each direction and phase (1 2 3 2), with fallbacks; only those of the
// directions in dirs (bits), -1 for a figure that is never seen.
func (g *gen) actorFrames(a *Actor, fallback, dirs int) [36]int {
	var out [36]int
	for i := range out {
		out[i] = -1
	}
	list := func(d int) []sref {
		var l []sref
		for _, f := range a.Frames[d] {
			if f >= 0 && f < len(g.p.Sprites) {
				l = append(l, sref{idx: f})
			}
		}
		return l
	}
	mirrorOf := map[int]int{DirLeft: DirRight, DirUpLeft: DirUpRight, DirDownLeft: DirDownRight}
	for d := 0; d < Dirs; d++ {
		if dirs>>d&1 == 0 {
			continue
		}
		l := list(d)
		if len(l) == 0 && a.Mirror {
			if r, ok := mirrorOf[d]; ok {
				for _, s := range list(r) {
					l = append(l, sref{idx: s.idx, mirror: true})
				}
			}
		}
		if len(l) == 0 {
			l = list(DirStand)
		}
		for k := 0; len(l) == 0 && k < Dirs; k++ {
			l = list(k)
		}
		if len(l) == 0 {
			l = []sref{{idx: fallback}}
		}
		var seq []sref
		switch len(l) {
		case 1:
			seq = []sref{l[0], l[0], l[0], l[0]}
		case 2:
			seq = []sref{l[0], l[1], l[0], l[1]}
		default:
			seq = []sref{l[0], l[1], l[2], l[1]}
		}
		for ph, r := range seq {
			out[d*4+ph] = g.addSprite(r)
		}
	}
	for _, d := range []int{DirRight, DirUp, DirStand} { // never seen: another direction
		for i := range out {
			if out[i] < 0 && dirs>>d&1 != 0 {
				out[i] = out[d*4+i%4]
			}
		}
	}
	return out
}

func (g *gen) shotFrames(s *Shot, fallback int) [36]int {
	var l []sref
	for _, f := range s.Frames {
		if f >= 0 && f < len(g.p.Sprites) {
			l = append(l, sref{idx: f})
		}
	}
	if len(l) == 0 {
		l = []sref{{idx: fallback}}
	}
	var out [36]int
	for i := range out {
		out[i] = g.addSprite(l[(i%4)%len(l)])
	}
	return out
}

// box: the pixels used by the sprites of a type (union), in sprite pixels (24 × 21)
func (g *gen) box(frames [36]int) (int, int, int, int) {
	x0, y0, x1, y1 := 24, 21, -1, -1
	for _, ptr := range frames {
		s := &g.sprList[ptr-ptr0]
		for y := 0; y < 21; y++ {
			for x := 0; x < 24; x++ {
				px := x
				if s.Multi {
					px = x / 2
				}
				if s.Get(px, y) != 0 {
					x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
				}
			}
		}
	}
	if x1 < 0 {
		return 8, 15, 6, 13
	}
	return x0, x1, y0, y1
}

// sprites: all sprites the game uses, in the order of their pointers
func (g *gen) sprites() error {
	p := g.p
	need := p.needs()
	never := func() (f [36]int) { // the first sprite, whichever it is
		for i := range f {
			f[i] = ptr0
		}
		return
	}
	var ts []typeInfo
	var pl typeInfo // the player: see hero.go
	pairs := p.Hero.Pairs(p.Sprites)
	if !pairs {
		pl.frames[0] = g.heroSprites(need.climb)
	}
	ts = append(ts, pl)
	for i := range p.Enemies {
		e := &p.Enemies[i]
		first, parts := never(), [3][36]int{never(), never(), never()}
		if need.dirs[i] != 0 {
			first, parts = g.enemyFrames(e, need.dirs[i])
		}
		ts = append(ts, typeInfo{frames: first, parts: parts, speed: clamp(e.Speed, 0, MaxEnemySpeed), hits: clamp(e.Hits, 1, 255),
			dmg: clamp(e.Damage, 0, 255), points: clamp(e.Points, 0, 9999), shoots: e.Shoots, boss: e.Boss, shots: clamp(e.Shots, 0, ShotKinds-1)})
	}
	shot, eshot := never(), never()
	if need.shot {
		shot = g.shotFrames(&p.Shot, -3)
	}
	if need.eshot {
		eshot = g.shotFrames(&p.EShot, -3)
	}
	ts = append(ts, typeInfo{frames: shot, speed: clamp(p.Shot.Speed, 1, 7)}, typeInfo{frames: eshot, speed: clamp(p.EShot.Speed, 1, 7)})
	if p.Hero.Grenades {
		ts = append(ts, typeInfo{frames: g.shotFrames(&p.Grenade, -3), speed: 1}, typeInfo{frames: g.shotFrames(&p.Blast, -4), speed: 1})
	}
	if pairs { // behind the others and not below the I/O: they are read while playing
		for len(g.sprList) < underIO {
			g.sprList = append(g.sprList, c64.Sprite{})
		}
		pl.frames[0] = g.heroSprites(need.climb)
	}
	for i := range pl.frames {
		pl.frames[i] = pl.frames[0]
	}
	ts[0] = pl
	if lim := g.p.MaxSpritesOf(); len(g.sprList) > lim {
		return fmt.Errorf("the game uses %d sprites, there is room for %d", len(g.sprList), lim)
	}
	for i := range ts {
		ts[i].x0, ts[i].x1, ts[i].y0, ts[i].y1 = g.box(ts[i].frames)
	}
	ts[0].x0, ts[0].x1, ts[0].y0, ts[0].y1 = 12-p.Hero.Width/2, 11+p.Hero.Width/2, 0, p.Hero.Height-1
	for i := range p.Enemies { // two sprites: the box of both
		e, t := &p.Enemies[i], &ts[i+1]
		if e.Size == SizeOne {
			continue
		}
		for i := 1; i <= partCount[e.Size]; i++ {
			x0, x1, y0, y1 := g.box(t.parts[i-1])
			dx, dy := partRight[e.Size*4+i], partUp[e.Size*4+i]
			t.x0, t.x1, t.y0, t.y1 = min(t.x0, x0+dx), max(t.x1, x1+dx), min(t.y0, y0-dy), max(t.y1, y1-dy)
		}
	}
	g.types = ts
	g.rep.Sprites = len(g.sprList)
	return nil
}

// The sprites of the big enemies: how many more than one, and for size * 4 + sprite how far it lies to
// the right and above the first.
var (
	partCount = []int{0, 1, 1, 3}
	partRight = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 24, 0, 0, 0, 24, 0, 24}
	partUp    = []int{0, 0, 0, 0, 0, 21, 0, 0, 0, 0, 0, 0, 0, 0, 21, 21}
)

// splits: the fixed charset changes for the HUD (in the event list of every frame)
func (g *gen) splits() string {
	switch g.p.HUD.Pos {
	case HUDTop:
		return "        lda #50+5*8\n        ldy #D18MAP\n        jsr addev\n"
	case HUDBottom:
		return "        lda #50+20*8-1 ; (the figures end there; see evcs)\n        ldy #D18SYS\n        jsr addev\n"
	}
	return ""
}

// hudCode: fills the fields of the HUD
func (g *gen) hudCode() string {
	p := g.p
	hox, hoy := HUDOrigin(p.HUD.Pos)
	hw, _ := HUDSize(p.HUD.Pos)
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("\n; the fields of the HUD")
	w("hud")
	addr := func(f HUDField) int { return 0xc000 + (hoy+f.Y)*40 + hox + f.X }
	bars := 0
	for i, f := range p.HUD.Fields {
		if f.Kind == FieldEnergy || f.Kind == FieldBoss { // (16 places for the values they show)
			if bars++; bars > 16 {
				continue
			}
		}
		hl := fmt.Sprintf("hlast+%d", max(0, bars-1))
		if f.X < 0 || f.Y < 0 || f.X >= hw {
			continue
		}
		a := addr(f)
		w("        lda #<$%04x\n        sta p1\n        lda #>$%04x\n        sta p1+1", a, a)
		switch f.Kind {
		case FieldEnergy:
			n := clamp(f.Len, 1, 30)
			w(`        lda hfull
        bne +
        lda energy
        cmp %[5]s
        beq hc%[2]d
+       lda energy              ; pixels = energy * %[1]d / EMAX
        sta %[5]s
        sta t0
        lda #%[1]d
        jsr mul8
        lda #EMAX
        jsr div16
        sta t0
        ldy #0
hb%[2]d     lda t0
        cmp #8
        bcc +
        sbc #8
        sta t0
        lda #BAR0+8
        jmp ++
+       clc
        adc #BAR0
        ldx #0
        stx t0
++      sta (p1),y
        iny
        cpy #%[3]d
        bne hb%[2]d
hc%[2]d`, n*8, i, n, 0, hl)
		case FieldBoss:
			n := clamp(f.Len, 1, 30)
			w(`        ldx #1                  ; the boss of the room
hx%[2]d     lda oact,x
        beq +
        ldy otyp,x
        lda tboss,y
        bne hy%[2]d
+       inx
        cpx #7
        bne hx%[2]d
        lda #0
        sta %[5]s
        ldy #%[3]d
        lda #HBLANK
-       sta (p1),y
        dey
        bpl -
        jmp he%[2]d
hy%[2]d     lda hfull
        bne +
        lda ohp,x
        cmp %[5]s
        beq he%[2]d
+       lda ohp,x               ; pixels = hits left * %[1]d / all
        sta %[5]s
        sta t0
        lda thits,y
        pha
        lda #%[1]d
        jsr mul8
        pla
        jsr div16
        sta t0
        ldy #0
hz%[2]d     lda t0
        cmp #8
        bcc +
        sbc #8
        sta t0
        lda #BAR0+8
        jmp ++
+       clc
        adc #BAR0
        ldx #0
        stx t0
++      sta (p1),y
        iny
        cpy #%[4]d
        bne hz%[2]d
he%[2]d`, n*8, i, n-1, n, hl)
		case FieldGren:
			w("        lda grenn\n        jsr dec2")
		case FieldAmmo:
			w("        lda ammo\n        jsr dec2")
		case FieldLives:
			w("        lda lives\n        jsr dec2")
		case FieldScore:
			w("        ldy #0\n        lda score\n        jsr bcd2\n        lda score+1\n        jsr bcd2\n        lda score+2\n        jsr bcd2")
		case FieldStory:
			w(`        lda story               ; 3 digits
        ldx #0
-       cmp #100
        bcc +
        sbc #100
        inx
        bne -
+       pha
        txa
        clc
        adc #DIG0
        ldy #0
        sta (p1),y
        inc p1
        bne +
        inc p1+1
+       pla
        jsr dec2`)
		case FieldKeys:
			col := 0xd800 + (a - 0xc000)
			for k := 0; k < 3; k++ {
				w(`        lda keys
        and #%[1]d
        beq +
        lda #KEYCH
        jmp ++
+       lda #HBLANK
++      ldy #%[2]d
        sta (p1),y
        lda #%[3]d
        sta $%04[4]x`, 1<<k, k, KeyColors[k+1], col+k)
			}
		case FieldHearts:
			n := clamp(f.Len, 1, 20)
			w(`        ldy #0
hh%[1]d     lda #HEART
        cpy lives
        bcc +
        lda #HBLANK
+       sta (p1),y
        iny
        cpy #%[2]d
        bne hh%[1]d`, i, n)
		}
	}
	w("        rts")
	w(`
; t0 * a → tmpw (16 bit)
mul8    sta t1
        lda #0
        sta tmpw
        sta tmpw+1
        ldx #8
-       lsr t1
        bcc +
        lda tmpw+1
        clc
        adc t0
        sta tmpw+1
+       ror tmpw+1
        ror tmpw
        dex
        bne -
        rts
; tmpw / a → a (result < 256)
div16   sta t1
        lda #0
        sta t2
        ldx #16
-       asl tmpw
        rol tmpw+1
        rol t2
        lda t2
        cmp t1
        bcc +
        sbc t1
        sta t2
        inc tmpw
+       dex
        bne -
        lda tmpw
        rts`)
	return sb.String()
}

func byteList(name string, v []int) string {
	var parts []string
	for _, x := range v {
		parts = append(parts, fmt.Sprintf("$%02x", x&255))
	}
	if len(parts) == 0 {
		parts = []string{"0"}
	}
	var sb strings.Builder
	for i := 0; i < len(parts); i += 16 {
		lbl := ""
		if i == 0 {
			lbl = name
		}
		fmt.Fprintf(&sb, "%-8s!byte %s\n", lbl, strings.Join(parts[i:min(i+16, len(parts))], ","))
	}
	return sb.String()
}

// tables: types, directions, sections, starts, goals, story
func (g *gen) tables(w func(string, ...any), starts, goals map[int]*Action) {
	p := g.p
	ts := g.types
	col := func(f func(t typeInfo) int) []int {
		var v []int
		for _, t := range ts {
			v = append(v, f(t))
		}
		return v
	}
	put := func(name string, v []int) { w("%s", strings.TrimRight(byteList(name, v), "\n")) }
	put("tspd", col(func(t typeInfo) int { return t.speed }))
	put("thits", col(func(t typeInfo) int { return t.hits }))
	put("tdmg", col(func(t typeInfo) int { return t.dmg }))
	put("tshoot", col(func(t typeInfo) int { return map[bool]int{false: 0, true: 1}[t.shoots] }))
	put("tboss", col(func(t typeInfo) int { return map[bool]int{false: 0, true: 1}[t.boss] }))
	put("tpat", col(func(t typeInfo) int { return t.shots }))
	// questions (story text ending with a line "?…"), tunes of the rooms
	stq := make([]int, 100)
	for n := 0; n < len(p.Story) && n < 100; n++ {
		if _, q := splitQuestion(p.Story[n]); q {
			stq[n] = 1
		}
	}
	put("stq", stq)
	songs := make([]int, g.nsx*g.nsy)
	for i := range songs {
		if i < len(p.RoomSongs) {
			songs[i] = clamp(p.RoomSongs[i], 0, 255)
		}
	}
	put("secsong", songs)
	// animated characters
	var ach, asp, acn, alo, ahi []string
	for i, a := range g.anims() {
		ach = append(ach, fmt.Sprint(g.loc(a.Base)))
		asp = append(asp, fmt.Sprint(clamp(a.Speed, 1, 255)))
		acn = append(acn, fmt.Sprint(clamp(a.Count, 1, 32)))
		alo, ahi = append(alo, fmt.Sprintf("<anf%d", i)), append(ahi, fmt.Sprintf(">anf%d", i))
	}
	for _, t := range []struct {
		n string
		v []string
	}{{"anch", ach}, {"anspd", asp}, {"ancnt", acn}, {"anlo", alo}, {"anhi", ahi}} {
		if len(t.v) == 0 {
			t.v = []string{"0"}
		}
		w("%-8s!byte %s", t.n, strings.Join(t.v, ","))
	}
	for i, a := range g.anims() {
		var b []int
		for k := 0; k < clamp(a.Count, 1, 32); k++ {
			c := int(a.Base) + k
			if c < p.Map.N() {
				for _, v := range p.Map.Chars[c] {
					b = append(b, int(v))
				}
			} else {
				b = append(b, 0, 0, 0, 0, 0, 0, 0, 0)
			}
		}
		w("%s", strings.TrimRight(byteList(fmt.Sprintf("anf%d", i), b), "\n"))
	}
	bcd := func(v int) int { return (v/1000)%10<<12 | (v/100)%10<<8 | (v/10)%10<<4 | v%10 }
	put("tpl", col(func(t typeInfo) int { return bcd(t.points) & 255 }))
	put("tph", col(func(t typeInfo) int { return bcd(t.points) >> 8 }))
	put("tbx0", col(func(t typeInfo) int { return t.x0 }))
	put("tbx1", col(func(t typeInfo) int { return t.x1 }))
	put("tby0", col(func(t typeInfo) int { return t.y0 }))
	put("tby1", col(func(t typeInfo) int { return t.y1 }))
	put("tcxo", col(func(t typeInfo) int { return (t.x0 + t.x1) / 2 }))
	put("tcyo", col(func(t typeInfo) int { return (t.y0 + t.y1) / 2 }))
	const hwDiv = 4 // the centres: x / 2
	put("thw", col(func(t typeInfo) int { return max(1, (t.x1-t.x0+1)/hwDiv) }))
	half := col(func(t typeInfo) int { return max(1, (t.y1-t.y0+1)/2) })
	half[6] = max(9, half[6]) // the player's shots also hit low enemies in front of a tall figure
	put("thh", half)
	var tex, tey []int
	for _, t := range ts {
		for i := 0; i < 4; i++ {
			tex = append(tex, t.x0+(t.x1-t.x0)*i/3)
			tey = append(tey, t.y0+(t.y1-t.y0)*i/3)
		}
	}
	put("tex", tex)
	put("tey", tey)
	var fl, fh []string
	for i, t := range ts {
		put(fmt.Sprintf("tfr%d", i), t.frames[:])
		fl = append(fl, fmt.Sprintf("<tfr%d", i))
		fh = append(fh, fmt.Sprintf(">tfr%d", i))
	}
	w("tfl     !byte %s", strings.Join(fl, ","))
	w("tfh     !byte %s", strings.Join(fh, ","))
	for k := 0; k < 3; k++ {
		fl, fh = nil, nil
		for i, t := range ts {
			if i < 1 || i > len(p.Enemies) || partCount[p.Enemies[i-1].Size] <= k {
				fl, fh = append(fl, "0"), append(fh, "0")
				continue
			}
			n := fmt.Sprintf("tfp%d_%d", k+2, i)
			w("%s", n)
			put("", t.parts[k][:])
			fl, fh = append(fl, "<"+n), append(fh, ">"+n)
		}
		w("tf%dl    !byte %s", k+2, strings.Join(fl, ","))
		w("tf%dh    !byte %s", k+2, strings.Join(fh, ","))
	}
	put("partn", partCount)
	put("partrt", partRight)
	put("partup", partUp)
	g.colorAnims(w, put)
	var sc, sm []int
	for _, s := range g.sprList {
		sc = append(sc, int(s.Color&15))
		sm = append(sm, map[bool]int{false: 0, true: 1}[s.Multi])
	}
	if p.Hero.Pairs(p.Sprites) { // the places of the mirrored pictures, coloured while playing
		for len(sc) < maxSpr {
			sc, sm = append(sc, 0), append(sm, 0)
		}
	}
	put("spcol", sc)
	put("spmc", sm)
	// directions: unit steps, player speed, shots
	dx := []int{0, 1, 1, 1, 0, -1, -1, -1, 0}
	dy := []int{-1, -1, 0, 1, 1, 1, 0, -1, 0}
	mul := func(v []int, m int) []int {
		var o []int
		for _, x := range v {
			o = append(o, x*m)
		}
		return o
	}
	put("dxt", dx)
	put("dyt", dy)
	g.heroTables(put)
	put("sdx", mul(dx, ts[6].speed))
	put("sdy", mul(dy, ts[6].speed))
	put("edx", mul(dx, ts[7].speed))
	put("edy", mul(dy, ts[7].speed))
	put("dirof", []int{DirUpLeft, DirUp, DirUpRight, DirLeft, DirStand, DirRight, DirDownLeft, DirDown, DirDownRight})
	// rows
	var rl, rh, sl, sh []int
	for r := 0; r < 25; r++ {
		rl, rh = append(rl, (r*g.fw)&255), append(rh, (r*g.fw)>>8)
		sl, sh = append(sl, (0xc000+r*40)&255), append(sh, (0xc000+r*40)>>8)
	}
	put("rowl", rl)
	put("rowh", rh)
	put("scrl", sl)
	put("scrh", sh)
	// sections
	var sx, sy, edges []int
	for s := 0; s < g.nsx*g.nsy; s++ {
		sx, sy = append(sx, s%g.nsx), append(sy, s/g.nsx)
		e := 0
		if s < len(p.Edges) {
			e = int(p.Edges[s])
		}
		edges = append(edges, e)
	}
	put("secxof", sx)
	put("secyof", sy)
	put("edgtab", edges)
	if !p.Respawn { // the number of the first enemy of every room
		var first []int
		n := 0
		for s := 0; s < g.nsx*g.nsy; s++ {
			c := p.EnemiesIn(s%g.nsx, s/g.nsx)
			if n+c > 255 {
				first = append(first, 255) // too many: these come back
				continue
			}
			first = append(first, n)
			n += c
		}
		put("secen", first)
	}
	// starts and goals: the player stands on the bottom of the cell
	place := func(a *Action) (sec, x, y int) {
		sx, sy := p.SectionOf(a.X, a.Y)
		cx, cy := a.X-sx*g.fw, a.Y-sy*g.fh
		return sy*g.nsx + sx, cx*8 + 4, cy*8 + 8 + 32
	}
	stab := func(m map[int]*Action, pre string) {
		sec, xl, xh, yy := make([]int, 33), make([]int, 33), make([]int, 33), make([]int, 33)
		for n, a := range m {
			s, x, y := place(a)
			sec[n], xl[n], xh[n], yy[n] = s, x&255, (x>>8)&255, y
		}
		put(pre+"sec", sec)
		put(pre+"pxl", xl)
		put(pre+"pxh", xh)
		put(pre+"py", yy)
	}
	stab(starts, "st")
	stab(goals, "go")
	// pictures and texts
	pics := []*Picture{p.TitlePic, p.GameOverPic, p.WonPic}
	var pt2 []int
	for _, pic := range pics {
		v := 0
		if pic != nil {
			v = 1
			if pic.Multi {
				v |= 0x10
			}
		}
		pt2 = append(pt2, v)
	}
	put("pictab", pt2)
	w("picdat")
	for i, pic := range pics {
		if pic == nil {
			w("        !word 0, 0, 0\n        !byte 0, 0")
			continue
		}
		w("        !word pkb%d, pks%d, pkc%d\n        !byte %d, %d", i, i, i, pic.BG&15, pic.Border&15)
	}
	texts := []string{p.Title + "\n\n\nPRESS FIRE", "GAME OVER\n\n\nPRESS FIRE", "WELL DONE!\n\n\nPRESS FIRE"}
	w("txtlo   !byte <tx0, <tx1, <tx2")
	w("txthi   !byte >tx0, >tx1, >tx2")
	for i, t := range texts {
		w("tx%d", i)
		var b []byte
		for _, line := range wrap(t, 36) {
			sc := screenCodes(line)
			b = append(b, byte(len(sc)))
			b = append(b, sc...)
		}
		b = append(b, 0xfe)
		w("%s", strings.TrimRight(byteList("", bytesToInts(b)), "\n"))
	}
	g.dialogData(w)
	// story dialogs: pages of lines
	var lo, hi []string
	for n := 0; n < 100; n++ {
		if n < len(p.Story) && strings.TrimSpace(p.Story[n]) != "" {
			lo, hi = append(lo, fmt.Sprintf("<sty%d", n)), append(hi, fmt.Sprintf(">sty%d", n))
		} else {
			lo, hi = append(lo, "0"), append(hi, "0")
		}
	}
	for i := 0; i < 100; i += 20 {
		lbl1, lbl2 := "", ""
		if i == 0 {
			lbl1, lbl2 = "stlo", "sthi"
		}
		_ = lbl2
		w("%-8s!byte %s", lbl1, strings.Join(lo[i:i+20], ","))
	}
	for i := 0; i < 100; i += 20 {
		lbl := ""
		if i == 0 {
			lbl = "sthi"
		}
		w("%-8s!byte %s", lbl, strings.Join(hi[i:i+20], ","))
	}
	for n := 0; n < len(p.Story) && n < 100; n++ {
		if strings.TrimSpace(p.Story[n]) == "" {
			continue
		}
		w("sty%d", n)
		w("%s", strings.TrimRight(byteList("", g.dlgText(p.Story[n])), "\n"))
	}
	if p.hasHints() {
		var lo, hi []string
		var texts strings.Builder
		general := "0"
		if strings.TrimSpace(p.Hint) != "" {
			general = "hint0"
			fmt.Fprintf(&texts, "hint0\n%s", byteList("", g.dlgText(p.Hint)))
		}
		for n := 0; n < 100; n++ {
			l := general
			if n < len(p.Hints) && strings.TrimSpace(p.Hints[n]) != "" {
				l = fmt.Sprintf("hint%d", n+1)
				fmt.Fprintf(&texts, "%s\n%s", l, byteList("", g.dlgText(p.Hints[n])))
			}
			lo, hi = append(lo, "<"+l), append(hi, ">"+l)
		}
		for i := 0; i < 100; i += 20 {
			w("%-8s!byte %s", map[bool]string{true: "htlo"}[i == 0], strings.Join(lo[i:i+20], ","))
		}
		for i := 0; i < 100; i += 20 {
			w("%-8s!byte %s", map[bool]string{true: "hthi"}[i == 0], strings.Join(hi[i:i+20], ","))
		}
		w("%s", strings.TrimRight(texts.String(), "\n"))
	}
	// HUD cells
	hox, hoy := HUDOrigin(p.HUD.Pos)
	hw, hh := HUDSize(p.HUD.Pos)
	var hc, hk, hal, hah []int
	for y := 0; y < hh; y++ {
		for x := 0; x < hw; x++ {
			c := int(p.HUD.Chars[y*hw+x])
			if p.HUD.Pos >= HUDRight {
				c = int(g.local[uint16(c)])
			}
			hc = append(hc, c)
			k := int(p.HUD.Colors[y*hw+x] & 15)
			if p.Map.Multi && p.HUD.Pos < HUDRight {
				k &= 7 // the C64 letters stay hires in multicolour
			}
			hk = append(hk, k)
			a := 0xc000 + (hoy+y)*40 + hox + x
			hal, hah = append(hal, a&255), append(hah, a>>8)
		}
	}
	put("hudc", hc)
	put("hudk", hk)
	put("hudal", hal)
	put("hudah", hah)
	// colours of the map characters
	cl := make([]int, 256)
	for i, c := range g.chars {
		cl[i] = int(p.Map.Colors[c]&15) | g.colorAnim(c)<<4
		if v, ok := g.colOver[i]; ok {
			cl[i] = v
		}
	}
	if p.HUD.Pos >= HUDRight {
		for i := g.glyph0; i < g.glyph0+21 && i < 256; i++ {
			cl[i] = 1
		}
	}
	put("colt", cl)
}

func bytesToInts(b []byte) []int {
	v := make([]int, len(b))
	for i, x := range b {
		v[i] = int(x)
	}
	return v
}

// data: packed character sets, sprites, sections and pictures
func (g *gen) data(w func(string, ...any)) {
	p := g.p
	blob := func(name string, b []byte) {
		w("%s", strings.TrimRight(byteList(name, bytesToInts(Pack(b))), "\n"))
	}
	blob("pkmapcs", g.mapCharset())
	blob("pksyscs", p.SysCharset())
	var spr []byte
	for _, s := range g.sprList {
		spr = append(spr, s.Data[:]...)
		spr = append(spr, 0)
	}
	blob("pkspr", spr)
	// sections: characters, cell flags, actions
	pickup := 0
	pickIDs := map[[2]int]int{}
	for _, a := range p.Actions {
		if a.Kind == ActEnergy || a.Kind == ActLife || a.Kind == ActGren || a.Kind == ActAmmo || a.Kind == ActKey || a.Kind == ActLock {
			pickIDs[[2]int{a.X, a.Y}] = pickup & 255
			pickup++
		}
	}
	for _, a := range p.Actions { // the cells of a station that works once count together
		if a.Kind != ActStation || !a.Once {
			continue
		}
		if _, ok := pickIDs[[2]int{a.X, a.Y}]; !ok {
			p.stationCells(a.X, a.Y, pickup&255, pickIDs)
			pickup++
		}
	}
	kinds := p.CellKinds()
	var slo, shi, flo, fhi, alo, ahi, clo, chi []string
	planes := false
	for s := 0; s < g.nsx*g.nsy; s++ {
		sx, sy := s%g.nsx, s/g.nsx
		chars := make([]byte, g.fw*g.fh)
		flags := make([]byte, g.fw*g.fh)
		for y := 0; y < g.fh; y++ {
			for x := 0; x < g.fw; x++ {
				mx, my := sx*g.fw+x, sy*g.fh+y
				c := p.Map.Empty
				if mx < p.Map.W && my < p.Map.H {
					c = p.Map.At(mx, my)
				}
				chars[y*g.fw+x] = g.local[c]
				if mx < p.Map.W && my < p.Map.H {
					i := my*p.Map.W + mx
					flags[y*g.fw+x] = cellFlags[kinds[i]]
					if kinds[i] == ActLadder && (my == 0 || kinds[i-p.Map.W] != ActLadder) {
						flags[y*g.fw+x] |= flThru // the top of a ladder carries
					}
				}
			}
		}
		var acts []byte
		n := 0
		for _, a := range p.Actions {
			ax, ay := p.SectionOf(a.X, a.Y)
			if ax != sx || ay != sy {
				continue
			}
			x, y := a.X-sx*g.fw, a.Y-sy*g.fh
			if IsCell(a.Kind) {
				continue
			}
			nn, tg := a.N, a.Target
			switch a.Kind {
			case ActEnergy, ActLife, ActGren, ActAmmo, ActStation:
				nn = pickIDs[[2]int{a.X, a.Y}]
			case ActKey, ActLock: // number of the pickup; the colour behind it
				nn, tg = pickIDs[[2]int{a.X, a.Y}], clamp(a.N, 1, 3)
			case ActSwitch, ActGate:
				nn = clamp(a.N, 1, MaxSwitch)
			}
			sp, en := 0, 0
			if a.Kind == ActEnemy {
				tg = clamp(a.AI, 0, AIs-1)
				if a.Mortal {
					tg |= 128
				}
				sp = p.EnemySpeed(&a)
				en = a.Enemy
				if a.AI != AIStory {
					nn = clamp(a.Beaten, 0, 100)
				}
			} else { // objects: byte 5 flags, byte 4 the character afterwards, byte 6 the story point needed
				if a.Use && CanUse(&a) {
					en |= 1
				}
				if a.Change && CanChange(&a) {
					en |= 2
					tg = int(g.local[a.After])
				}
				if a.Kind == ActDoor {
					tg = clamp(a.Until, 0, 100)
				}
				if a.Kind == ActStation {
					if a.Once {
						en |= 4
					}
					en |= (a.Fill & 7) << 4
				}
				if CanNeed(a.Kind) {
					sp = clamp(a.Need, 0, 100)
				}
			}
			acts = append(acts, byte(x), byte(y), byte(a.Kind), byte(nn), byte(tg), byte(en), byte(sp))
			n++
		}
		if n > maxActs {
			g.rep.Notes = append(g.rep.Notes, fmt.Sprintf("section %d,%d has %d actions, only %d are used", sx, sy, n, maxActs))
			n = maxActs
			acts = acts[:maxActs*7]
		}
		w("sec%d", s)
		w("%s", strings.TrimRight(byteList("", bytesToInts(Pack(chars))), "\n"))
		w("sfl%d", s)
		w("%s", strings.TrimRight(byteList("", bytesToInts(Pack(flags))), "\n"))
		w("sac%d", s)
		w("%s", strings.TrimRight(byteList("", bytesToInts(append([]byte{byte(n)}, acts...))), "\n"))
		if pl := g.colorPlane(sx, sy); pl != nil {
			planes = true
			w("scl%d", s)
			w("%s", strings.TrimRight(byteList("", bytesToInts(pl)), "\n"))
			clo, chi = append(clo, fmt.Sprintf("<scl%d", s)), append(chi, fmt.Sprintf(">scl%d", s))
		} else {
			clo, chi = append(clo, "0"), append(chi, "0")
		}
		slo, shi = append(slo, fmt.Sprintf("<sec%d", s)), append(shi, fmt.Sprintf(">sec%d", s))
		flo, fhi = append(flo, fmt.Sprintf("<sfl%d", s)), append(fhi, fmt.Sprintf(">sfl%d", s))
		alo, ahi = append(alo, fmt.Sprintf("<sac%d", s)), append(ahi, fmt.Sprintf(">sac%d", s))
	}
	list := func(name string, v []string) {
		for i := 0; i < len(v); i += 16 {
			lbl := ""
			if i == 0 {
				lbl = name
			}
			w("%-8s!byte %s", lbl, strings.Join(v[i:min(i+16, len(v))], ","))
		}
	}
	list("seclo", slo)
	list("sechi", shi)
	list("sflo", flo)
	list("sfhi", fhi)
	list("salo", alo)
	list("sahi", ahi)
	if planes {
		list("sclo", clo)
		list("schi", chi)
	}
	g.blockData(w, pickIDs)
	for i, pic := range []*Picture{p.TitlePic, p.GameOverPic, p.WonPic} {
		if pic == nil {
			continue
		}
		blob(fmt.Sprintf("pkb%d", i), pic.Bitmap)
		blob(fmt.Sprintf("pks%d", i), pic.Screen)
		c := pic.Color
		if !pic.Multi {
			c = make([]byte, 1000) // (not used by hires bitmaps)
		}
		blob(fmt.Sprintf("pkc%d", i), c)
	}
}

// wrap breaks a text into lines of at most n characters (also at "\n").
func wrap(t string, n int) []string {
	var out []string
	for _, para := range strings.Split(t, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := ""
		for _, wd := range words {
			for len([]rune(wd)) > n {
				r := []rune(wd)
				if line != "" {
					out = append(out, line)
					line = ""
				}
				out = append(out, string(r[:n]))
				wd = string(r[n:])
			}
			switch {
			case line == "":
				line = wd
			case len([]rune(line))+1+len([]rune(wd)) <= n:
				line += " " + wd
			default:
				out = append(out, line)
				line = wd
			}
		}
		out = append(out, line)
	}
	return out
}

// screenCodes: text as screen codes of the upper case set (umlauts written out)
func screenCodes(s string) []byte {
	s = strings.NewReplacer("ä", "AE", "ö", "OE", "ü", "UE", "Ä", "AE", "Ö", "OE", "Ü", "UE", "ß", "SS").Replace(s)
	var out []byte
	for _, r := range strings.ToUpper(s) {
		switch {
		case r >= 'A' && r <= 'Z':
			out = append(out, byte(r-'A'+1))
		case r == '@':
			out = append(out, 0)
		case r >= 0x20 && r <= 0x3f:
			out = append(out, byte(r))
		default:
			out = append(out, 0x20)
		}
	}
	return out
}

// splitQuestion: a story text whose last line or page starts with "?" ends with a question
// (the "?" is taken away).
func splitQuestion(t string) (string, bool) {
	t = strings.TrimRight(t, " \n")
	i := strings.LastIndex(t, "\n") + 1
	i = max(i, strings.LastIndex(t, "//")+2*min(1, strings.LastIndex(t, "//")+1)) // (or a page made with "//")
	last := strings.TrimSpace(t[i:])
	if strings.HasPrefix(last, "?") {
		return t[:i] + strings.TrimSpace(strings.TrimPrefix(last, "?")), true
	}
	return t, false
}

// dialogBytes: a dialog as pages of lines that fit the box (length + screen codes), $ff after a page,
// $fe at the end. An empty line in the text starts a new page. A question keeps the last line of
// the box free for the answers.
func (d *DialogBox) dialogBytes(t string) []byte {
	t, q := splitQuestion(t)
	t = strings.ReplaceAll(t, "//", "\n\n")
	var out []byte
	lines := 0
	width, most := d.TextSize()
	if q {
		most = max(1, most-1)
	}
	for _, l := range wrap(t, width) {
		if l == "" {
			if lines > 0 {
				out = append(out, 0xff)
				lines = 0
			}
			continue
		}
		if lines == most {
			out = append(out, 0xff)
			lines = 0
		}
		sc := screenCodes(l)
		if d.Centre {
			sc = append(bytes.Repeat([]byte{32}, (width-len(sc))/2), sc...)
		}
		out = append(out, byte(len(sc)))
		out = append(out, sc...)
		lines++
	}
	if len(out) > 0 && out[len(out)-1] == 0xff {
		out = out[:len(out)-1]
	}
	return append(out, 0xfe)
}

// anims: the animations of characters the map uses (at most 16).
func (g *gen) anims() []charmap.Anim {
	var out []charmap.Anim
	for _, a := range g.p.Map.Anims {
		if _, ok := g.local[a.Base]; !ok || a.Count < 2 || len(out) == 16 {
			continue
		}
		out = append(out, a)
	}
	return out
}
