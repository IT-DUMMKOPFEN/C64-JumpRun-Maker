package game

// groundVars, groundCode: enemies that walk on the ground (gravity, notice and follow the player,
// jump) and the grenades (ACME syntax, part of the engine).
const groundVars = `
; ---- buffers in the screen of the pictures ($c400, free while the game runs) ----
spry    = $c400         ; sprite shadows: 2 × 24
sprx    = $c430
shxh    = $c460
shp     = $c490
shc     = $c4c0
shm     = $c4f0
shh     = $c520
vy      = $c550         ; sprite list: y, object (bit 7: its second sprite)
vo      = $c568
evyl    = $c600         ; ground enemies: speed down (1/256 pixels), fraction of y
evyh    = $c610
efy     = $c620
eair    = $c630         ; 1: in the air
ealert  = $c640         ; > 0: follows the player (counts down)
eface   = $c650         ; 0 looks right, 1 left
ehxl    = $c660         ; the place he comes from
ehxh    = $c670
ehome   = $c680         ; … and where he looked
emort   = $c690         ; a story figure: bit 7: can be shot
gvxl    = $c6a0         ; grenades: speed across, fractions (1/256 pixels); speed down: evyl, evyh
gvxh    = $c6b0
gfx     = $c6c0
ewalk   = $c6d0         ; walks (also in the air)
ememt   = $c6e0         ; time of ealert left over (every 4th frame counts)
spart   = $bfa3         ; part of the object going into the sprite list
grenn   = $bfa4         ; grenades left
gkey    = $bfa5         ; the key of the last frame
gthr    = $bfa6         ; frames the throwing pose shows
efeet   = $bfa7         ; line below the feet of the enemy
eoldf   = $bfa8
egsp    = $bfa9
ehdm    = $bfaa
gslot   = $bfab
usea    = $bfac         ; an object waits for down: index + 1 of its action; its cell
usep    = $bfad         ; (2)
usehold = $bfaf         ; 1: down is still held after using it
hintc   = $bfb0         ; frames until a hint may come again
ammo    = $bfb1         ; shots left
pendst  = $bfb2         ; story point of a defeated enemy
cacn    = $bfb3         ; cells with changing colours; time and picture of the animations
catim   = $bfb4         ; (15)
cafrm   = $bfc3         ; (15)
hfull   = $bfd2         ; 1: draw all of the HUD (else bars only when they changed)
hlast   = $bfd3         ; (16) values the bars show
showr   = $bfe3         ; 1: a new room, the picture comes with its first sprite list
eid     = $bfe4         ; number of each enemy (7)
baseid  = $bfeb
spidx   = $bfec
bhid    = $bfed         ; bosses that lost energy: number (255: free place) and hits left (8 each)
bhhp    = $bff5
killed  = $c5e0         ; defeated enemies (32 bytes of bits; number 255: not kept)
cacl    = $c580         ; … the cells: address (low, high in the screen), animation
cacs    = $c700
cai     = $c760
`

const groundCode = `
; ---- enemies on the ground -------------------------------------------------------
; column (0 .. FW-1) of x + signed a of enemy cur
ecol    jsr addx
        lda px16+1
        bpl +
        lda #0
        rts
+       lsr
        lda px16
        ror
        lsr
        lsr
        cmp #FW
        bcc +
        lda #FW-1
+       rts

; the columns of his body: t5 .. t6
ecols   ldx cur
        ldy otyp,x
        lda tbx0,y
        jsr ecol
        sta t5
        ldx cur
        ldy otyp,x
        lda tbx1,y
        jsr ecol
        sta t6
        rts

; efeet = the line below his feet
efeetc  ldx cur
        ldy otyp,x
        lda oy,x
        clc
        adc tby1,y
        clc
        adc #1
        sta efeet
        rts

; flags under his feet: columns t5 .. t6 (0 between two rows)
eunder  lda efeet
        and #7
        bne +
        lda efeet
        lsr
        lsr
        lsr
        tax
        jmp rowor
+       lda #0
        rts

egnd    lda ealert,x            ; the memory of having seen him: every 4th frame
        beq +
        inc ememt,x
        lda ememt,x
        and #3
        bne +
        dec ealert,x
+       lda oai,x
        cmp #AIWALK
        beq +
        txa                     ; look for him: every 8th frame, one after the other
        clc
        adc fflag
        and #7
        bne +
        jsr esee
+       ldx cur
        lda eair,x
        beq +
        jmp efall
+       lda ospd,x              ; (0: he stands)
        sta ewalk,x
        sta egsp
        lda ealert,x
        beq ecalm
        ; ---- he follows the player
        ldy otyp,x
        lda trush,y
        sta egsp
        sta ewalk,x
        lda ocx
        sec
        sbc ocx,x
        bcs +
        eor #$ff
        adc #1
        cmp #5                  ; there
        bcc ehalt
        lda #1
        bne ++
+       cmp #5
        bcc ehalt
        lda #0
++      sta eface,x
        ldy otyp,x              ; the player is above and near: he jumps now and then
        lda tjvh,y
        beq ego
        lda ocy,x
        sec
        sbc ocy
        bcc ego
        cmp #16
        bcc ego
        jsr rand
        cmp #8
        bcs ego
        jsr ejump
        jmp ego
ehalt   lda #0
        sta ewalk,x
        beq ego
        ; ---- he does not know of him
ecalm   lda oai,x
        cmp #AISENTRY
        bne ego
        lda oxl,x               ; back to his place
        sec
        sbc ehxl,x
        sta t0
        lda oxh,x
        sbc ehxh,x
        bmi +
        bne eback
        lda t0
        cmp #3
        bcc eathome
eback   lda #1
        bne ++
+       cmp #$ff
        bne +
        lda t0
        cmp #$fe
        bcs eathome
+       lda #0
++      sta eface,x
        jmp ego
eathome lda ehome,x
        sta eface,x
        jmp ehalt
        ; ---- on the ground: does it carry him, does it end in front of him?
ego     ldx cur
        lda eair,x              ; (he has just jumped)
        bne +
        txa                     ; every other frame is enough
        eor fflag
        lsr
        bcs ++
+       jmp emove
++      jsr efeetc
        jsr ecols
        jsr eunder
        and #FSUP+FLAD
        bne +
        ldx cur
        lda #1                  ; nothing below: he falls
        sta eair,x
        lda #0
        sta evyl,x
        sta evyh,x
        sta ewalk,x
        jmp efall
+       ldx cur
        lda ewalk,x
        beq emove
        lda eface,x             ; the column in front
        beq +
        lda t5
        jmp ++
+       lda t6
++      sta t5
        sta t6
        jsr eunder
        and #FSUP+FLAD
        bne emove
        ldx cur
        lda ealert,x
        bne +
        jsr eturn               ; not behind the player: he turns
        jmp eanim
+       ldy otyp,x
        lda tdrop,y             ; behind the player: down, over it, or wait
        bne emove
        lda tjvh,y
        beq +
        jsr ejump
        jmp emove
+       lda #0
        sta ewalk,x
emove   ldx cur
        lda ewalk,x
        beq eanim
        lda egsp
        jsr angrysp
        clc
        adc oacc,x
        tay
        and #3
        sta oacc,x
        tya
        lsr
        lsr
        beq eanim
        jsr estep
        bcc eanim
        ldx cur                 ; a wall
        lda eair,x
        bne eanim
        lda ealert,x
        bne +
        lda oai,x
        cmp #AISENTRY
        beq eanim
        jsr eturn
        jmp eanim
+       ldy otyp,x
        lda tjvh,y
        beq eanim
        jsr ejump
        ; ---- the picture
eanim   ldx cur
        lda eface,x
        beq +
        lda #6                  ; to the left
        bne ++
+       lda #2
++      sta odir,x
        lda ewalk,x
        beq +
        sta emoved
        lda eair,x
        bne ++
        inc oanim,x
        lda oanim,x
        lsr
        lsr
        lsr
        and #3
+       sta ophase,x
++      lda eair,x
        beq +
        jsr evert
+       ldx cur
        lda oact,x
        beq +
        lda oai,x               ; only who sees him shoots
        cmp #AIWALK
        beq ++
        lda ealert,x
        beq +
++      jmp enshoot
+       jmp ennext
efall   ldx cur
        lda ospd,x
        sta egsp
        jmp emove

eturn   lda eface,x
        eor #1
        sta eface,x
        rts

; he jumps (x: enemy)
ejump   ldy otyp,x
        lda #0
        sec
        sbc tjvl,y
        sta evyl,x
        lda #0
        sbc tjvh,y
        sta evyh,x
        lda #1
        sta eair,x
        sta ewalk,x
        lda #0
        sta efy,x
        rts

; a pixels forward; c set: a wall or the end of the room
estep   sta cnt
esl     ldx cur
        ldy otyp,x
        lda eface,x
        beq +
        lda tbx0,y
        sec
        sbc #1
        jmp ++
+       lda tbx1,y
        clc
        adc #1
++      jsr addx
        lda px16+1              ; outside?
        bmi eswall
        cmp #>FWPX
        bcc +
        bne eswall
        lda px16
        cmp #<FWPX
        bcs eswall
+       ldx cur
        lda eface,x
        beq +
        lda px16
        and #7
        cmp #7
        bne esfree
        beq ++
+       lda px16
        and #7
        bne esfree
++      lda px16+1              ; a new column: the rows of his body
        lsr
        lda px16
        ror
        lsr
        lsr
        sta t2
        ldy otyp,x
        lda oy,x
        clc
        adc tby1,y
        lsr
        lsr
        lsr
        sta t3
        lda oy,x
        clc
        adc tby0,y
        lsr
        lsr
        lsr
        sta t4
        ldx t3
-       lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        ldy t2
        lda (p0),y
        and #FWALL
        bne eswall
        cpx t4
        beq esfree
        dex
        jmp -
eswall  sec
        rts
esfree  ldx cur
        lda eface,x
        bne +
        inc oxl,x
        bne ++
        inc oxh,x
        jmp ++
+       lda oxl,x
        bne +
        dec oxh,x
+       dec oxl,x
++      dec cnt
        beq +
        jmp esl
+       clc
        rts

; up and down in the air
evert   jsr efeetc
        lda efeet
        sta eoldf
        lda evyl,x
        clc
        adc #EGRAV
        sta evyl,x
        bcc +
        inc evyh,x
+       lda evyh,x
        bmi +
        cmp #4
        bcc +
        lda #4
        sta evyh,x
        lda #0
        sta evyl,x
+       lda efy,x
        clc
        adc evyl,x
        sta efy,x
        lda oy,x
        adc evyh,x
        sta oy,x
        jsr ecols
        jsr efeetc
        lda evyh,x
        bpl evdown
        ldy otyp,x              ; the head at a ceiling: down again
        lda oy,x
        clc
        adc tby0,y
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #FWALL
        beq +
        ldx cur
        lda #0
        sta evyl,x
        sta evyh,x
        lda oy,x                ; (the row below it)
        clc
        adc #4
        sta oy,x
+       rts
evdown  lda efeet
        and #$f8
        cmp eoldf
        bcc evout
        sta t4
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #FSUP
        beq evout
        ldx cur
        ldy otyp,x
        lda t4
        clc
        sbc tby1,y
        sta oy,x
        lda #0
        sta eair,x
        sta evyl,x
        sta evyh,x
        rts
evout   lda efeet               ; out of the room below
        cmp #32+FHPX+7
        bcc +
        ldx cur
        lda #0
        sta oact,x
+       rts

; does enemy cur see the player? near enough, about the same height, in front of him, no wall between
esnot   rts
esee    lda dead
        ora atfirst
        bne esnot
        ldx cur
        lda ocy,x               ; (just come: where he is is not known yet)
        beq esnot
        lda ocy
        sec
        sbc ocy,x
        bcs +
        eor #$ff
        adc #1
+       cmp #28
        bcs esno
        lda #0
        sta t1
        lda ocx
        sec
        sbc ocx,x
        bcs +
        eor #$ff
        adc #1
        inc t1                  ; he is on the left
+       sta t0
        ldy otyp,x
        cmp tsight,y
        bcs esno
        lda ealert,x
        bne +
        lda t0
        cmp #10                 ; very near: also behind him
        bcc +
        lda t1
        cmp eface,x
        bne esno
+       lda ocy,x               ; the row between them
        lsr
        lsr
        lsr
        tay
        lda crl,y
        sta p0
        lda crh,y
        sta p0+1
        lda ocx
        lsr
        lsr
        cmp #FW
        bcc +
        lda #FW-1
+       sta t2
        lda ocx,x
        lsr
        lsr
        cmp #FW
        bcc +
        lda #FW-1
+       tay
-       lda (p0),y
        and #FWALL
        bne esno
        cpy t2
        beq esyes
        bcs +
        iny
        bne -
+       dey
        jmp -
esno    rts
esyes   lda ealert,x
        bne ealarm
        lda #SNDALERT
        jsr sound
        ldx cur
ealarm  ldy otyp,x
        lda tmem,y
        sta ealert,x
        lda t1
        sta eface,x
        rts

; enemy x loses a hits; a shot also wakes him
enhit   sta ehdm
        lda oai,x
        cmp #AISTORY
        bne +
        lda emort,x
        bmi +
        rts
+       lda ohp,x
        sec
        sbc ehdm
        beq +
        bcc +
        sta ohp,x
!ifdef GONE
        tya                     ; a boss: the game remembers his hits
        pha
        ldy otyp,x
        lda tboss,y
        beq +++
        jsr bosskeep
+++     pla
        tay
!endif
!ifdef BOSSBAR
        tya
        pha
        ldy otyp,x
        lda tboss,y
        beq +++
        sta hdirty
+++     pla
        tay
!endif
        lda oai,x
        cmp #AIGUARD
        bcc ++
        tya
        pha
        ldy otyp,x
        lda tmem,y
        sta ealert,x
        pla
        tay
++      lda #SNDEHIT
        jmp sound
+       lda #0
        sta oact,x
!ifdef GONE
        tya                     ; he does not come back
        pha
        lda eid,x
        cmp #255
        beq +++
        pha
        lsr
        lsr
        lsr
        tay
        pla
        and #7
        stx ehdm
        tax
        lda killed,y
        ora bits,x
        sta killed,y
        ldx ehdm
+++     pla
        tay
!endif
        lda oai,x               ; does it count as a story point?
        cmp #AISTORY
        beq +
        lda ostory,x
        beq +
        sta pendst
+       lda otyp,x
        jsr addscore
        lda #SNDEDEAD
        jmp sound

!ifdef GONE
; the place of boss x in the list: y (c clear: found, or a free one when a = 0 …)
bosskeep
        ldy #0                  ; his own place, else the first free one
-       lda bhid,y
        cmp eid,x
        beq +
        cmp #255
        beq +
        iny
        cpy #8
        bne -
        rts
+       lda eid,x
        cmp #255
        beq +
        sta bhid,y
        lda ohp,x
        sta bhhp,y
+       rts
; … and back when he appears again
bossback
        ldy #7
-       lda bhid,y
        cmp eid,x
        bne +
        cmp #255
        beq +
        lda bhhp,y
        sta ohp,x
+       dey
        bpl -
        rts
!endif

; ---- grenades --------------------------------------------------------------------
!ifdef GRENADES
; space (or the second fire button, POT X of port 2): throw
pgren   lda gthr
        beq +
        dec gthr
+       lda #$7f                ; the column of space
        sta $dc00
        lda $dc01
        eor #$ff
        and #$10
        sta t0
        lda #$bf                ; the paddle lines of port 2 (measured until the next frame)
        sta $dc00
!ifdef FIRE2
        lda $d419
        and #$80
        eor #$80
        ora t0
        sta t0
!endif
        lda gkey                ; pressed anew
        eor #$ff
        and t0
        tax
        lda t0
        sta gkey
        txa
        beq pgno
        lda grenn
        beq pgno
        lda pst
        cmp #2
        beq pgno
        ldx #9
-       lda oact,x
        beq +
        dex
        cpx #6
        bne -
pgno    rts
+       dec grenn
        lda #1
        sta hdirty
        sta oact,x
        lda #14
        sta gthr
        lda #8
        sta otyp,x
        lda #GFUSE
        sta otim,x
        lda #0
        sta oanim,x
        sta ophase,x
        sta odir,x
        sta gfx,x
        sta efy,x
        ldy low                 ; tables: standing, ducked
        lda py
        sec
        sbc gty,y
        sta oy,x
        lda gtvyl,y
        sta evyl,x
        lda gtvyh,y
        sta evyh,x
        lda gtvxl,y
        sta gvxl,x
        lda gtvxh,y
        sta gvxh,x
        lda px                  ; from the middle of his body
        sec
        sbc tcxo+8
        sta oxl,x
        lda px+1
        sbc #0
        sta oxh,x
        lda pside
        beq +
        jsr gturn
+       lda #SNDTHROW
        jmp sound
; the grenade flies the other way
gturn   lda #0
        sec
        sbc gvxl,x
        sta gvxl,x
        lda #0
        sbc gvxh,x
        sta gvxh,x
        rts

; object cur: a grenade or an explosion
gstep   lda otyp,x
        cmp #9
        bne +
        inc oanim,x             ; the explosion: four pictures
        lda oanim,x
        lsr
        lsr
        and #3
        sta ophase,x
        dec otim,x
        bne ++
        lda #0
        sta oact,x
++      rts
+       dec otim,x
        bne +
        jmp gboom
+       inc oanim,x
        lda oanim,x
        lsr
        lsr
        and #3
        sta ophase,x
        ; ---- across
        lda oxl,x
        sta tmpw
        lda oxh,x
        sta tmpw+1
        ldy #0
        lda gvxh,x
        bpl +
        dey
+       lda gfx,x
        clc
        adc gvxl,x
        sta gfx,x
        lda oxl,x
        adc gvxh,x
        sta oxl,x
        tya
        adc oxh,x
        sta oxh,x
        jsr gcell
        and #$85
        beq gfly
        ldx cur                 ; a wall: back, slower
        lda tmpw
        sta oxl,x
        lda tmpw+1
        sta oxh,x
        jsr gturn
        jsr gslow
        ; ---- up and down
gfly    ldx cur
        lda oy,x
        sta eoldf
        lda evyl,x
        clc
        adc #EGRAV
        sta evyl,x
        bcc +
        inc evyh,x
+       lda evyh,x
        bmi +
        cmp #4
        bcc +
        lda #4
        sta evyh,x
        lda #0
        sta evyl,x
+       lda efy,x
        clc
        adc evyl,x
        sta efy,x
        lda oy,x
        adc evyh,x
        sta oy,x
        cmp #32+FHPX-8          ; out of the room
        bcc +
        cmp #32+FHPX+8
        bcs gout
+       lda evyh,x
        bmi grise
        jsr gcell
        bmi gend
        and #FSUP
        beq gend
        and #FWALL
        bne gbounce
        ldx cur                 ; a platform: only from above
        ldy #8
        lda eoldf
        clc
        adc tcyo,y
        eor py8
        and #$f8
        beq gend
gbounce ldx cur
        lda eoldf
        sta oy,x
        lda evyh,x              ; back with half the speed
        lsr
        sta t0
        lda evyl,x
        ror
        sta t1
        lda #0
        sec
        sbc t1
        sta evyl,x
        lda #0
        sbc t0
        sta evyh,x
        jmp gslow
grise     jsr gcell
        bmi gend
        and #FWALL
        beq gend
        ldx cur
        lda eoldf
        sta oy,x
        lda #0
        sta evyl,x
        sta evyh,x
gend    rts
gout    lda #0
        sta oact,x
        rts
; three quarters of the speed across
gslow   ldx cur
        lda gvxh,x
        sta t0
        lda gvxl,x
        lsr t0
        ror
        lsr t0
        ror
        sta t1                  ; a quarter (the sign: below)
        lda gvxh,x
        bpl +
        lda t0
        ora #$c0
        sta t0
+       lda gvxl,x
        sec
        sbc t1
        sta gvxl,x
        lda gvxh,x
        sbc t0
        sta gvxh,x
        rts
; flags of the cell in the middle of the grenade
gcell   ldx cur
        lda tcxo+8
        jsr addx
        ldx cur
        lda oy,x
        clc
        adc tcyo+8
        sta py8
        jmp cellat

; a distance to the middle of enemy x: 2 × 2 sprites are bigger than that (keeps x, y)
gnear   sty t0
        sta t1
        ldy otyp,x
        lda tp2,y
        cmp #3
        bne +
        lda t1
        sec
        sbc #12
        bcs ++
        lda #0
        beq ++
+       lda t1
++      ldy t0
        rts

; the grenade in slot cur explodes: hits everybody near
gboom   ldx cur
        lda #9
        sta otyp,x
        lda #16
        sta otim,x
        lda #0
        sta oanim,x
        sta ophase,x
        lda oy,x                ; the same middle
        clc
        adc tcyo+8
        sec
        sbc tcyo+9
        sta oy,x
        lda oxl,x
        clc
        adc tcxo+8
        sta oxl,x
        bcc +
        inc oxh,x
+       lda oxl,x
        sec
        sbc tcxo+9
        sta oxl,x
        bcs +
        dec oxh,x
+       lda #SNDBOOM
        jsr sound
        ldx #1
gbl     lda oact,x
        beq gbn
        ldy cur
        lda ocx,x
        sec
        sbc ocx,y
        bcs +
        eor #$ff
        adc #1
+       jsr gnear
        cmp #GRAD/2
        bcs gbn
        lda ocy,x
        sec
        sbc ocy,y
        bcs +
        eor #$ff
        adc #1
+       jsr gnear
        cmp #GRAD
        bcs gbn
        stx gslot
        lda #GDMG
        jsr enhit
        ldx gslot
gbn     inx
        cpx #7
        bne gbl
        rts
!endif
`
