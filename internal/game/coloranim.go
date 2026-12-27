package game

import (
	"fmt"
	"strings"

	"c64jumprun/internal/charmap"
)

// MaxColorCells: so many cells of a room can change their colour.
const MaxColorCells = 96

// maxColAnims: characters with changing colours (4 bits of the colour table, 0: none).
const maxColAnims = 15

// colAnims: the colour animations of characters the game uses.
func (g *gen) colAnims() []charmap.ColAnim {
	var out []charmap.ColAnim
	for _, a := range g.p.Map.ColAnims {
		if _, ok := g.local[a.Char]; ok && len(a.Colors) >= 2 && len(out) < maxColAnims {
			out = append(out, a)
		}
	}
	return out
}

// colorAnim: the number (1 …) of the colour animation of map character c, 0 none.
func (g *gen) colorAnim(c uint16) int {
	for i, a := range g.colAnims() {
		if a.Char == c {
			return i + 1
		}
	}
	return 0
}

func (g *gen) colorAnims(w func(string, ...any), put func(string, []int)) {
	l := g.colAnims()
	if len(l) == 0 {
		return
	}
	var ch, sp, cn []int
	var lo, hi []string
	for i, a := range l {
		ch, sp = append(ch, int(g.loc(a.Char))), append(sp, clamp(a.Speed, 1, 255))
		var c []int
		for _, v := range a.Colors[:min(len(a.Colors), charmap.MaxAnimColors)] {
			if g.p.Map.Multi { // hires stays hires, multicolour stays multicolour
				v = v&7 | g.p.Map.Colors[a.Char]&8
			}
			c = append(c, int(v&15))
		}
		cn = append(cn, len(c))
		put(fmt.Sprintf("cacol%d", i), c)
		lo, hi = append(lo, fmt.Sprintf("<cacol%d", i)), append(hi, fmt.Sprintf(">cacol%d", i))
	}
	put("cachr", ch)
	put("caspd", sp)
	put("cacnt", cn)
	w("calo    !byte %s", strings.Join(lo, ","))
	w("cahi    !byte %s", strings.Join(hi, ","))
}

// ColorCells: cells of a room whose colour changes.
func (p *Project) ColorCells(sx, sy int) int {
	fw, fh := FieldSize(p.HUD.Pos)
	n := 0
	for y := sy * fh; y < (sy+1)*fh; y++ {
		for x := sx * fw; x < (sx+1)*fw; x++ {
			if a := p.Map.ColAnimOf(p.Map.At(x, y)); a != nil && len(a.Colors) >= 2 {
				n++
			}
		}
	}
	return n
}

func (p *Project) hasField(kind int) bool {
	for _, f := range p.HUD.Fields {
		if f.Kind == kind {
			return true
		}
	}
	return false
}

// colorCode: the cells with changing colours: a list of them is made when the room is drawn.
const colorCode = `
!ifdef CANIM
; ---- colours that change ---------------------------------------------------------
cainit  ldx #CANIMS-1
-       lda caspd,x
        sta catim,x
        lda #0
        sta cafrm,x
        dex
        bpl -
        rts
canim   ldx #0
cal     dec catim,x
        bne +
        lda caspd,x
        sta catim,x
        inc cafrm,x
        lda cafrm,x
        cmp cacnt,x
        bcc ++
        lda #0
        sta cafrm,x
++      jsr capaint
+       inx
        cpx #CANIMS
        bne cal
        rts
; animation x: its colour into all its cells
capaint jsr cacolor
        sta t0
        lda cachr,x
        sta t1
        stx t2
        ldx cacn
cap     dex
        bmi ++
        lda cai,x
        cmp t2
        bne cap
        lda cacl,x
        sta p1
        lda cacs,x
        sta p1+1
        ldy #0
        lda (p1),y              ; (something else there now: a door that opened, a pickup)
        cmp t1
        bne cap
        lda p1+1
        clc
        adc #>($d800-SCR)
        sta p1+1
        lda t0
        sta (p1),y
        jmp cap
++      ldx t2
        rts
; its colour now
cacolor lda calo,x
        sta p0
        lda cahi,x
        sta p0+1
        ldy cafrm,x
        lda (p0),y
        rts
; the list of the cells of the room
calist  lda #0
        sta cacn
        lda #<(SCR+FOY*40+FOX)
        sta p1
        lda #>(SCR+FOY*40+FOX)
        sta p1+1
        lda #FH
        sta cnt
calrow  ldy #FW-1
calcol  lda (p1),y
        tax
        lda colt,x
        cmp #16
        bcc calnx
        ldx cacn
        cpx #CAMAX
        bcs calnx
        sty t3
        lsr
        lsr
        lsr
        lsr
        sec
        sbc #1
        sta cai,x
        tya
        clc
        adc p1
        sta cacl,x
        sta p2
        lda p1+1
        adc #0
        sta cacs,x
        clc
        adc #>($d800-SCR)
        sta p2+1
        lda cai,x
        tax
        jsr cacolor
        ldy #0
        sta (p2),y
        inc cacn
        ldy t3
calnx   dey
        bpl calcol
        lda p1
        clc
        adc #40
        sta p1
        bcc +
        inc p1+1
+       dec cnt
        bne calrow
        rts
!endif
`
