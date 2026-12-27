// Package jump is the movement of the jump and run games: the 6502 engine of the test room, its
// figures and rooms, and the generator that writes the ACME source and the C64 program.
package jump

import (
	"fmt"
	"math"
	"strings"

	"c64jumprun/internal/asm6502"
	"c64jumprun/internal/c64"
)

// Params: what makes the feeling of the movement. The games of the maker will set these.
type Params struct {
	Gravity int        // 1/256 pixels per frame²
	Jump    [3]int     // jump heights in characters (F5)
	Speed   [3]float64 // pixels per frame (F7)
	Accel   int        // 1/256 pixels per frame²
	Crawl   int        // 1/256 pixels per frame
	Fall    [4]int     // characters: from this depth on a fall counts (DEL)
	Damage  int        // energy (of 64) for such a fall; 8 more for every character more
}

// Default parameters of the test room.
func Default() Params {
	return Params{Gravity: 48, Jump: [3]int{3, 4, 5}, Speed: [3]float64{1.25, 1.75, 2.25}, Accel: 40, Crawl: 192,
		Fall: [4]int{6, 8, 10, 12}, Damage: 16}
}

// jumpSpeed: the speed at the start of a jump that lifts the figure n characters and a little more.
func (p Params) jumpSpeed(n int) int {
	h := float64(n*8+3) * 256
	return int(math.Ceil(math.Sqrt(2*float64(p.Gravity)*h) + float64(p.Gravity)/2))
}

func bytesOf(name string, b []byte) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n", name)
	for i := 0; i < len(b); i += 16 {
		sb.WriteString("        !byte ")
		for j := i; j < min(i+16, len(b)); j++ {
			if j > i {
				sb.WriteByte(',')
			}
			fmt.Fprintf(&sb, "$%02x", b[j])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func codes(s string, inverse bool) []byte {
	out := make([]byte, len(s))
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' {
			c -= 64
		}
		if inverse {
			c |= 128
		}
		out[i] = c
	}
	return out
}

func pad(s string, n int) string { return (s + strings.Repeat(" ", n))[:n] }

// Source: the whole program in ACME syntax.
func Source(p Params) string {
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f, a...) }
	sh := makeSheet()
	w("; written by C64 JumpRun Maker (test room); assemble: acme -f cbm -o testraum.prg testraum.asm\n\n")
	con := func(n string, v int) { w("%-9s = %d\n", n, v) }
	con("GRAV", p.Gravity)
	con("ACC", p.Accel)
	con("CRAWL", p.Crawl)
	con("HALF", 5)
	con("REACH", 8)  // so near he takes a ladder
	con("HANDS", 16) // above the feet: holds on with the hands
	con("EMAX", 64)
	con("DMG", p.Damage)
	con("CHBAR", chBar)
	con("HBIG", 32)
	con("HSMALL", 20)
	con("HLOW", 15)
	con("TOPOFF", 12)
	con("STARTROOM", 2)
	con("STARTX", 32)
	con("STARTY", 64+18*8)
	con("SMALLRUN", smallRun)
	con("SIDEN", sh.sideN)
	con("SPRPAGES", (len(sh.pics)*64+255)/256)
	for _, n := range [][2]string{{"P_LSTAND", "L_STAND"}, {"P_LRUN", "L_RUN"}, {"P_LJUMP", "L_JUMP"}, {"P_LFALL", "L_FALL"},
		{"P_TAIM", "T_AIM"}, {"P_TFREE", "T_FREE"}, {"P_DUCK", "DUCK"}, {"P_CRAWL", "CRAWL"}, {"P_SAIM", "S_AIM"},
		{"P_SRUN", "S_RUN"}, {"P_SAIR", "S_AIR"}, {"P_SFREE", "S_FREE"}, {"P_SFRUN", "S_FRUN"}, {"P_SFAIR", "S_FAIR"},
		{"P_CUP", "C_UP"}, {"P_CLOW", "C_LOW"}, {"P_CSMALL", "C_SMALL"}, {"P_BULLET", "BULLET"}} {
		con(n[0], 0x80+sh.first[n[1]]) // sprites from $e000: pointer $80
	}
	var regs strings.Builder
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&regs, "        lda shx+%d\n        sta $d0%02x\n        lda shy+%d\n        sta $d0%02x\n        lda shp+%d\n        sta scr+$3f8+%d\n        lda shc+%d\n        sta $d0%02x\n",
			i, 2*i, i, 2*i+1, i, i, i, 0x27+i)
	}
	w("%s\n", strings.Replace(engineAsm, "!SPRREGS!\n", regs.String(), 1))

	// ---- tables
	var lo, hi []byte
	for _, n := range p.Jump {
		v := p.jumpSpeed(n)
		lo, hi = append(lo, byte(v)), append(hi, byte(v>>8))
	}
	w("%s%s", bytesOf("jvl", lo), bytesOf("jvh", hi))
	lo, hi = nil, nil
	for _, f := range p.Speed {
		v := int(f*256 + 0.5)
		lo, hi = append(lo, byte(v)), append(hi, byte(v>>8))
	}
	w("%s%s", bytesOf("spl", lo), bytesOf("sph", hi))
	w("rowtl\n")
	for y := 0; y < RoomH; y++ {
		w("        !byte <(rfield+%d)\n", y*40)
	}
	w("rowth\n")
	for y := 0; y < RoomH; y++ {
		w("        !byte >(rfield+%d)\n", y*40)
	}
	// muzzle: place of a new shot (from px, up from the feet), its speed
	mx := [][5]int{{5, 9, 10, 9, 5}, {4, 8, 9, 8, 4}, {9, 9, 9, 9, 9}}
	my := [][5]int{{32, 28, 21, 14, 9}, {21, 18, 13, 8, 4}, {8, 8, 8, 8, 8}}
	vx, vy := [5]int{0, 4, 5, 4, 0}, [5]int{-5, -4, 0, 4, 5}
	var tx, ty, tvx, tvy []byte
	for side := 1; side >= -1; side -= 2 {
		for k := range mx {
			for a := 0; a < 5; a++ {
				tx, ty = append(tx, byte(side*mx[k][a])), append(ty, byte(my[k][a]))
				if k == 2 { // ducked: only to the side
					tvx, tvy = append(tvx, byte(side*5)), append(tvy, 0)
				} else {
					tvx, tvy = append(tvx, byte(side*vx[a])), append(tvy, byte(vy[a]))
				}
			}
		}
	}
	w("%s%s%s%s", bytesOf("shmx", tx), bytesOf("shmy", ty), bytesOf("shvx", tvx), bytesOf("shvy", tvy))
	// characters: colour and flags
	col, flg := make([]byte, 256), make([]byte, 256)
	chr := make([]byte, 2048)
	copy(chr, c64.CharsetUpper[:512])
	for i := 0; i < 512; i++ {
		chr[1024+i] = ^chr[i]
	}
	for i, g := range gchars {
		col[64+i], flg[64+i] = g.color, g.flags
		for y, r := range g.rows {
			for x := range r {
				if r[x] == '#' {
					chr[(64+i)*8+y] |= 0x80 >> x
				}
			}
		}
	}
	w("%s%s", bytesOf("chcol", col), bytesOf("chflag", flg))
	// the panel
	lines := []string{"", "  C64 JUMPRUN TESTRAUM  ENERGIE", "    RET                 DEL", "    F1                  F3", "    F5                  F7"}
	var hud []byte
	for _, l := range lines {
		hud = append(hud, codes(pad(l, 40), true)...)
	}
	w("%s", bytesOf("hudtext", hud))
	vals := []string{"HOCH=SPRUNG", "FEUER=SPRUNG", "2 SPRITES", "1 SPRITE"}
	for _, n := range p.Jump {
		vals = append(vals, fmt.Sprintf("SPRUNG %d ZCH.", n))
	}
	vals = append(vals, "TEMPO RUHIG", "TEMPO MITTEL", "TEMPO SCHNELL",
		"STURZ EGAL", "STURZ ENERGIE", "STURZ TOD")
	var fpx []byte
	for _, n := range p.Fall {
		vals = append(vals, fmt.Sprintf("AB %d ZEICHEN", n))
		fpx = append(fpx, byte(n*8))
	}
	w("%s", bytesOf("fallpx", fpx))
	w("hvtl    !byte ")
	for i := range vals {
		w("%s<hv%d", []string{", ", ""}[b2i(i == 0)], i)
	}
	w("\nhvth    !byte ")
	for i := range vals {
		w("%s>hv%d", []string{", ", ""}[b2i(i == 0)], i)
	}
	w("\n")
	for i, v := range vals {
		w("%s", bytesOf(fmt.Sprintf("hv%d", i), codes(pad(v, 13), true)))
	}
	w("rooml   !byte <room0, <room1, <room2, <room3\nroomh   !byte >room0, >room1, >room2, >room3\n")
	for i, r := range testRooms() {
		w("%s", bytesOf(fmt.Sprintf("room%d", i), r.chars()))
	}
	w("%s", bytesOf("chrdata", chr))
	var spr []byte
	for i := range sh.pics {
		spr = append(spr, sh.pics[i].bytes()...)
	}
	w("%s", bytesOf("sprdata", spr))
	return sb.String()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// PRG assembles the test room.
func PRG(p Params) (prg []byte, labels map[string]int, src string, err error) {
	src = Source(p)
	r, err := asm6502.Assemble(src)
	if err != nil {
		return nil, nil, src, err
	}
	if end := r.Origin + len(r.Code); end > 0x7000 {
		return nil, nil, src, fmt.Errorf("the program ends at $%04x, only $7000 is free", end)
	}
	return r.PRG(), r.Labels, src, nil
}
