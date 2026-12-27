package jump

// engineAsm: the movement of a jump and run (ACME syntax). build.go writes the constants in front
// and the tables and data behind it.
const engineAsm = `
; ===================================================================================
; C64 JumpRun Maker - test room: run, jump, climb, duck, crawl, aim and shoot
; joystick in port 2;  F1 controls  F3 figure  F5 jump height  F7 speed
; RETURN falling: nothing, energy, deadly   DEL from which height on
; ===================================================================================

; ---- zero page ----
p0      = $02
p1      = $04
t0      = $06
t1      = $07
t2      = $08
t3      = $09
t4      = $0a
t5      = $0b
t6      = $0c
fflag   = $0d           ; counted by the interrupt
joy     = $0e           ; 1 = pressed: bit 0 up, 1 down, 2 left, 3 right, 4 fire
joyold  = $0f
joyp    = $10           ; newly pressed
jhold   = $11           ; the jump control is held
jbuf    = $12           ; frames the jump press is remembered
pxf     = $13           ; the player: middle x (fraction, 2 bytes, signed)
px      = $14
pyf     = $16           ; the line below his feet + 64
py      = $17
vxl     = $18           ; speed in 1/256 pixels
vxh     = $19
vyl     = $1a
vyh     = $1b
st      = $1c           ; 0 on the ground, 1 in the air, 2 on a ladder
low     = $1d           ; 1: ducked
ph      = $1e           ; height of the figure now
fdir    = $1f           ; 0 looks right, 1 left
coy     = $20           ; frames a jump still works after an edge
jumping = $21           ; 1: rising by a jump (letting go makes it shorter)
aim     = $22           ; 0 up, 1 up + side, 2 side, 3 down + side, 4 down
room    = $23
anim    = $24           ; running: way since the last step in 1/8 pixels
oldy    = $25
scheme  = $26           ; 0: up jumps, fire shoots   1: fire jumps
size    = $27           ; 0: two sprites high   1: one sprite
jset    = $28           ; jump height, speed: 0 .. 2
sset    = $29
keyold  = $2a
keyp    = $2b
fcool   = $2c
dead    = $2d           ; frames until he comes back
frame   = $2e
vtl     = $2f           ; wanted speed
vth     = $30
sfxn    = $31           ; sound: frames left
sfl     = $32
sfh     = $33
sfd     = $34
ready   = $35
rpx     = $36           ; where he comes back (2 bytes, y, room)
rpy     = $38
fallh   = $39           ; pixels fallen since the highest point
newroom = $3a           ; 1: the next landing is the place to come back
k       = $3b
irqn    = $3c
step    = $3d           ; 0 .. 11
rroom   = $3e
lcol    = $3f           ; the ladder he is on: a column, its middle x (2 bytes)
lcx     = $40
lock    = $42           ; no catching of a ladder: 1 jumped in front of it, 2 jumped off it
sup     = $43           ; what carried him before this step
spxf    = $44           ; his place before this step (3 bytes)
spx     = $45
fmode   = $47           ; falling: 0 nothing, 1 costs energy, 2 deadly
fset    = $48           ; from how many characters on (table)
energy  = $49
hurt    = $4a           ; blinks

rowl    = $7000         ; flags of the rows -8 .. 23 (addresses)
rowh    = $7020
bact    = $7040         ; 5 shots
bxl     = $7048
bxh     = $7050
by      = $7058
bdx     = $7060
bdy     = $7068
shx     = $7070         ; the sprites of the next frame
shxh    = $7078
shy     = $7080
shp     = $7088
shc     = $7090
shen    = $7098
cfl     = $7100         ; flags of the cells of the room, a row above and below it
rtop    = cfl
rfield  = cfl+40
rbot    = cfl+840

scr     = $c000
NSHOT   = 5

        *= $0801
        !word bend, 2026
        !byte $9e, $32, $30, $36, $34, 0
bend    !word 0
        *= $0810
start   sei
        cld
        ldx #$ff
        txs
        lda #$7f
        sta $dc0d
        sta $dd0d
        lda $dc0d
        lda $dd0d
        lda #$35                ; I/O, no ROMs
        sta $01
        lda #<nmi
        sta $fffa
        lda #>nmi
        sta $fffb
        lda #<irq
        sta $fffe
        lda #>irq
        sta $ffff
        lda #$ff
        sta $dc02
        lda #0
        sta $dc03
        lda $dd02
        ora #3
        sta $dd02
        lda $dd00               ; VIC bank 3
        and #$fc
        sta $dd00
        lda #0
        sta $d011
        sta $d015
        sta $d017
        sta $d01d
        ldx #$18
-       sta $d400,x
        dex
        bpl -
        ldx #$7f                ; zero page
-       sta $02,x
        dex
        bpl -
        ldx #0
-       sta $7000,x
        inx
        bne -
        lda #<sprdata           ; sprites to $e000, characters to $c800
        sta p0
        lda #>sprdata
        sta p0+1
        lda #$e0
        ldx #SPRPAGES
        jsr copy
        lda #<chrdata
        sta p0
        lda #>chrdata
        sta p0+1
        lda #$c8
        ldx #8
        jsr copy
        ldx #31                 ; the rows: above the room all the same, below it too
rows    lda #<rtop
        ldy #>rtop
        cpx #8
        bcc +
        lda #<rbot
        ldy #>rbot
        cpx #28
        bcs +
        lda rowtl-8,x
        ldy rowth-8,x
+       sta rowl,x
        tya
        sta rowh,x
        dex
        bpl rows
        lda #$02                ; screen $c000, characters $c800
        sta $d018
        lda #$c8
        sta $d016
        lda #0
        sta $d020
        lda #14
        sta $d021
        lda #$ff
        sta $d01c
        lda #10
        sta $d025
        lda #0
        sta $d026
        lda #15
        sta $d418
        lda #1
        sta jset
        sta sset
        sta fmode
        sta fset
        lda #EMAX
        sta energy
        jsr drawhud
        lda #STARTROOM
        sta room
        lda #<STARTX
        sta px
        lda #>STARTX
        sta px+1
        lda #STARTY
        sta py
        jsr loadroom
        jsr setheight
        lda #251
        sta $d012
        lda #$1b
        sta $d011
        lda #$ff
        sta $d019
        lda #1
        sta $d01a
        cli

mloop   lda fflag
-       cmp fflag
        beq -
        inc frame
        jsr input
        jsr keys
        lda dead
        beq alive
        dec dead
        bne +
        jsr comeback
+       jmp mdraw
alive   jsr player
        jsr shoot
mdraw   jsr shots
        jsr sprites
        jmp mloop

nmi     rti

; copy x pages from p0 to page a
copy    sta p1+1
        ldy #0
        sty p1
-       lda (p0),y
        sta (p1),y
        iny
        bne -
        inc p0+1
        inc p1+1
        dex
        bne -
        rts

; ---- interrupt -------------------------------------------------------------------
irq     pha
        txa
        pha
        lda #$ff
        sta $d019
        lda irqn
        beq irqvb
        jmp irqhud
irqvb   inc irqn                ; line 251: the sprites of the new frame
        inc fflag
        lda #0
        sta $d01b
        lda ready
        bne irqregs
        jmp irqsnd
irqregs
        lda #0
        sta ready
        ldx #7
        lda #0
-       asl
        ora shxh,x
        dex
        bpl -
        sta $d010
        lda shen
        sta $d015
!SPRREGS!
irqsnd  jsr sound
        lda #210
        sta $d012
        jmp irqx
irqhud  lda #$ff                ; line 210, the last one of the room: sprites go behind the
        sta $d01b               ; full first row of the panel, meanwhile all move under
        lda #0                  ; the left border: nothing of them shows below
        sta irqn
        sta $d010
        sta $d000
        sta $d002
        sta $d004
        sta $d006
        sta $d008
        sta $d00a
        sta $d00c
        sta $d00e
        lda #251
        sta $d012
irqx    pla
        tax
        pla
        rti

; a sound of voice 3 slides on
sound   lda sfxn
        beq +
        dec sfxn
        bne ++
        lda #$10
        sta $d412
+       rts
++      lda sfh
        clc
        adc sfd
        sta sfh
        sta $d40f
        rts

; sound x: 0 jump, 1 landing, 2 shot, 3 dead, 4 hurt
sfx     lda #0
        sta $d412
        lda sfad,x
        sta $d413
        lda sfsr,x
        sta $d414
        lda sfhi,x
        sta sfh
        sta $d40f
        lda sfde,x
        sta sfd
        lda sfle,x
        sta sfxn
        lda sfwa,x
        sta $d412
        rts
sfad    !byte $00, $00, $00, $09, $00
sfsr    !byte $80, $60, $70, $a0, $90
sfhi    !byte $0c, $06, $30, $18, $14
sfde    !byte $01, $ff, $fc, $ff, $ff
sfle    !byte 9, 4, 6, 20, 10
sfwa    !byte $11, $81, $81, $21, $81

; ---- joystick and keys -----------------------------------------------------------
input   lda joy
        sta joyold
        lda #$ff
        sta $dc00
        lda $dc00
        eor #$ff
        and #$1f
        sta joy
        lda joyold
        eor #$ff
        and joy
        sta joyp
        lda #$fe                ; column 0 of the keyboard: F keys
        sta $dc00
        lda $dc01
        eor #$ff
        and #$7b
        tax
        lda #$ff
        sta $dc00
        lda keyold
        eor #$ff
        sta keyp
        stx keyold
        txa
        and keyp
        sta keyp
        ; the jump control
        lda scheme
        bne infire
        lda joy                 ; up; with fire held up aims
        and #1
        sta jhold
        lda joy
        and #16
        bne nojump
        lda joyp
        and #1
        beq nojump
        bne newjump
infire  lda joy
        and #16
        sta jhold
        lda joyp
        and #16
        beq nojump
newjump lda #6
        sta jbuf
        rts
nojump  lda jbuf
        beq +
        dec jbuf
+       rts

keys    lda keyp
        beq kx
        and #16                 ; F1
        beq +
        lda scheme
        eor #1
        sta scheme
+       lda keyp
        and #32                 ; F3
        beq +
        lda size
        eor #1
        sta size
        jsr setheight
        jsr fitsize
+       lda keyp
        and #64                 ; F5
        beq +
        ldx jset
        inx
        cpx #3
        bne ++
        ldx #0
++      stx jset
+       lda keyp
        and #8                  ; F7
        beq +
        ldx sset
        inx
        cpx #3
        bne ++
        ldx #0
++      stx sset
+       lda keyp
        and #2                  ; RETURN
        beq +
        ldx fmode
        inx
        cpx #3
        bne ++
        ldx #0
++      stx fmode
+       lda keyp
        and #1                  ; DEL
        beq +
        lda fset
        clc
        adc #1
        and #3
        sta fset
+       jmp hudvals
kx      rts

; the taller figure does not fit here: he ducks
fitsize lda st
        cmp #2
        beq +
        lda low
        bne +
        jsr headfree
        bcs +
        lda #1
        sta low
        jsr setheight
+       rts

; ph from size and low
setheight
        lda low
        beq +
        lda #HLOW
        sta ph
        rts
+       ldx size
        lda heights,x
        sta ph
        rts
heights !byte HBIG, HSMALL

; ---- cells -----------------------------------------------------------------------
; column (0 .. 39) of px + signed a
colat   ldy #0
        cmp #0
        bpl +
        dey
+       clc
        adc px
        sta t0
        tya
        adc px+1
        bpl +
        lda #0
        rts
+       lsr
        lda t0
        ror
        lsr
        lsr
        cmp #40
        bcc +
        lda #39
+       rts

; the columns the body covers: t5 .. t6
bodycols
        lda #<(-HALF)
        jsr colat
        sta t5
        lda #HALF-1
        jsr colat
        sta t6
        rts

; or of the flags of row x (0 = row -8), columns t5 .. t6
rowor   lda rowl,x
        sta p0
        lda rowh,x
        sta p0+1
        ldy t5
        lda #0
-       ora (p0),y
        cpy t6
        beq +
        iny
        bne -
+       rts

; flags of the cell in the middle of the player at line a (+ 64)
midcell lsr
        lsr
        lsr
        tax
        lda rowl,x
        sta p0
        lda rowh,x
        sta p0+1
        lda #0
        jsr colat
        tay
        lda (p0),y
        rts

; flags of the ladder's column at line a (+ 64)
ladcell lsr
        lsr
        lsr
        tax
        lda rowl,x
        sta p0
        lda rowh,x
        sta p0+1
        ldy lcol
        lda (p0),y
        and #4
        rts

; the ladder at his feet or hands? (z clear: yes)
ladhold lda py
        sec
        sbc #1
        jsr ladcell
        bne +
        lda py
        sec
        sbc #HANDS
        jsr ladcell
+       rts

; a ladder at line a, near the player? (z clear: yes; lcol, lcx)
nearlad sta t3
        jsr midcell
        and #4
        bne lfound
        lda #<(-REACH)
        jsr lprobe
        bne lfound
        lda #REACH-1
        jsr lprobe
        bne lfound
        rts
lprobe  jsr colat
        tay
        lda (p0),y
        and #4
        rts
; a ladder at the middle of the player at line a?
onlad   sta t3
        jsr midcell
        and #4
        bne lfound
        rts
lfound  sty lcol
        dey                     ; the right half?
        bmi +
        lda (p0),y
        and #4
        beq +
        lda lcol
        ldx #0
        beq lmid
+       iny
        iny
        cpy #40
        bcs +
        lda (p0),y
        and #4
        beq +
        tya
        ldx #0
        beq lmid
+       lda lcol                ; one character wide
        ldx #4
lmid    stx t2
        jsr mul8
        lda t0
        clc
        adc t2
        sta lcx
        lda t1
        adc #0
        sta lcx+1
        lda #4
        rts

; rows of the body: t3 (feet) up to t4 (head)
bodyrows
        lda py
        sec
        sbc #1
        lsr
        lsr
        lsr
        sta t3
        lda py
        sec
        sbc ph
        lsr
        lsr
        lsr
        sta t4
        rts

; a wall in column a beside the body? (c set: yes)
wallcol sta t2
        jsr bodyrows
        ldx t3
-       lda rowl,x
        sta p0
        lda rowh,x
        sta p0+1
        ldy t2
        lda (p0),y
        and #1
        bne +
        cpx t4
        beq ++
        dex
        jmp -
+       sec
        rts
++      clc
        rts

; room for the standing figure? (c set: yes)
headfree
        jsr bodycols
        ldx size
        lda py
        sec
        sbc heights,x
        lsr
        lsr
        lsr
        sta t4
        lda py
        sec
        sbc #1
        lsr
        lsr
        lsr
        tax
-       jsr rowor
        and #1
        bne +
        cpx t4
        beq ++
        dex
        jmp -
+       clc
        rts
++      sec
        rts

; does something carry him at py? (z clear: yes; only at the top edge of a row)
; a ladder carries who walks on it
carried lda py
        and #7
        bne +
        jsr bodycols
        lda py
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #7
        rts
+       lda #0
        rts

; ---- the player ------------------------------------------------------------------
player  lda joy                 ; where he looks
        and #12
        beq pstate
        cmp #12
        beq pstate
        ldx #0
        and #4
        beq +
        inx
+       lda st
        cmp #2
        beq pstate
        stx fdir
pstate  lda st
        bne +
        jmp ground
+       cmp #1
        bne +
        jmp air
+       jmp climb

; ---- on the ground
ground  lda joy                 ; up alone in front of a ladder: climb
        and #$0f
        cmp #1
        bne gdown
        lda aiming
        bne gdown
        lda py
        sec
        sbc #1
        jsr nearlad
        beq gdown
        jsr stand
        bcc gdown
        jmp grab
gdown   lda joy                 ; down alone on top of a ladder
        and #$0f
        cmp #2
        bne glow
        lda py
        jsr nearlad
        beq glow
        jsr stand
        bcc glow
        jmp grab
glow    ldx #0                  ; down: duck; with fire + side first he aims down
        lda joy
        and #2
        beq gup
        lda low
        bne gwalk
        lda aiming
        beq +
        lda joy
        and #12
        bne gwalk
+       lda #1
        sta low
        jsr setheight
        jmp gwalk
gup     lda low
        beq gwalk
        jsr stand               ; (stays ducked where it is too low)
gwalk   jsr carried
        sta sup
        lda pxf
        sta spxf
        lda px
        sta spx
        lda px+1
        sta spx+1
        jsr walk
        jsr carried             ; only a ladder carried him: he does not walk off it
        bne +
        lda sup
        beq +
        and #3
        bne +
        lda spxf
        sta pxf
        lda spx
        sta px
        lda spx+1
        sta px+1
        lda #0
        sta vxl
        sta vxh
+       jsr deadly
        lda dead
        bne gx
        jsr sides
        jsr carried
        bne +
        lda #1                  ; over an edge
        sta st
        lda #5
        sta coy
        lda #0
        sta vyl
        sta vyh
        sta jumping
        sta lock
        sta fallh
gx      rts
+       lda newroom             ; the first safe place of the room
        beq +
        jsr remember
+       lda jbuf
        beq gx
        lda low
        beq dojump
        jsr stand
        bcc gx
dojump  lda #0
        sta jbuf
        sta coy
        sta pyf
        ldx jset
        sec
        sbc jvl,x
        sta vyl
        lda #0
        sbc jvh,x
        sta vyh
        ldx #0                  ; (from a ladder: 2, else 1)
        stx fallh
        inx
        lda st
        cmp #2
        bne +
        inx
+       stx lock
        lda #1
        sta st
        sta jumping
        ldx #0
        jmp sfx

; stand up if there is room (c set: he stands)
stand   lda low
        bne +
        sec
        rts
+       jsr headfree
        bcc +
        lda #0
        sta low
        jsr setheight
        sec
+       rts

; fire held to aim? (only when fire shoots)
fireaim lda scheme
        bne +
        lda joy
        and #16
        rts
+       lda #0
        rts

; ---- in the air
; a ladder in reach of his feet or hands: he holds on to it. Not with down held, and not at once
; after a jump from the ladder or in front of it (up alone always does).
catch   lda low
        bne ctx
        lda joy
        and #$0f
        cmp #1
        bne +
        lda aiming
        bne +
        lda #0
        sta lock
+       lda joy
        and #2
        bne ctx
        lda py
        sec
        sbc #1
        jsr onlad
        bne +
        lda py
        sec
        sbc #HANDS
        jsr onlad
        bne +
        sta lock                ; beside the ladder: from now on he may
ctx     rts
+       lda lock
        beq ctgrab
        cmp #2
        bne ctx
        lda vyh                 ; jumped off: when he falls
        bmi ctx
ctgrab  jmp grab

air     lda low                 ; stretches as soon as there is room
        beq +
        jsr stand
+       lda coy
        beq +
        dec coy
        lda jbuf
        beq +
        lda low
        bne +
        jsr dojump
+       jsr catch
        lda st
        cmp #2
        bne afall
        rts
afall   lda jumping             ; let go early: a short jump
        beq +
        lda vyh
        bmi ++
        lda #0
        sta jumping
        beq +
++      lda jhold
        bne +
        lda #0
        sta jumping
        lda vyh
        cmp #$ff
        beq +
        lda #$ff
        sta vyh
        lda #0
        sta vyl
+       lda vyl                 ; gravity
        clc
        adc #GRAV
        sta vyl
        bcc +
        inc vyh
+       lda vyh
        bmi +
        cmp #4
        bcc +
        lda #4
        sta vyh
        lda #0
        sta vyl
+       jsr walk
        lda py
        sta oldy
        lda pyf
        clc
        adc vyl
        sta pyf
        lda py
        adc vyh
        sta py
        jsr bodycols
        lda vyh
        bpl adown
        lda py                  ; the head
        sec
        sbc ph
        lsr
        lsr
        lsr
        tax
        stx t4
        jsr rowor
        and #1
        bne +
        jmp aend
+
        lda t4
        clc
        adc #1
        asl
        asl
        asl
        adc ph
        sta py
        lda #0
        sta pyf
        sta vyl
        sta vyh
        sta jumping
        beq aend
adown   lda py                  ; did the feet cross the top of a row?
        and #$f8
        cmp oldy
        bcc afell
        sta t4
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #7
        beq afell
        and #3
        bne aland
        lda #<(-REACH-1)        ; a ladder through a platform: carried beside it?
        jsr colat
        sta t5
        lda #REACH
        jsr colat
        sta t6
        jsr rowor
        and #3
        bne aland
afell   lda py                  ; the way down
        sec
        sbc oldy
        clc
        adc fallh
        bcc +
        lda #255
+       sta fallh
        jmp aend
aland   lda t4
        sta py
        sec
        sbc oldy
        clc
        adc fallh
        bcc +
        lda #255
+       sta fallh
        lda vyh                 ; a sound after a longer fall
        cmp #2
        bcc +
        ldx #1
        jsr sfx
+       lda #0
        sta pyf
        sta vyl
        sta vyh
        sta st
        sta jumping
        jsr landed
aend    lda dead
        bne +
        jsr deadly
        lda dead
        bne +
        jsr sides
        jmp updown
+       rts

; how deep did he fall? nothing, energy or death
landed  lda fmode
        beq ldx0
        ldx fset
        lda fallh
        sec
        sbc fallpx,x
        bcc ldx0
        ldy fmode
        cpy #2
        beq ldie
        and #$f8                ; DMG, and 8 for every character more
        clc
        adc #DMG
        bcs ldie
        sta t0
        lda energy
        sec
        sbc t0
        bcc ldie
        beq ldie
        sta energy
        lda #40
        sta hurt
        ldx #4
        jsr sfx
        jsr hudenergy
ldx0    lda #0
        sta fallh
        rts
ldie    lda #0
        sta fallh
        jmp die

; ---- on a ladder
grab    lda #2
        sta st
        lda #0
        sta vxl
        sta vxh
        sta vyl
        sta vyh
        sta pyf
        sta pxf
        sta jbuf
        sta fallh
        sta jumping
        sta coy
        rts

climb   jsr ladmid              ; to the middle of the ladder
        ldx jbuf                ; jump off: pressed just now, a side held
        lda #0
        sta jbuf
        cpx #6
        bne +
        lda joy
        and #12
        beq +
        jsr dojump
        jmp cdir
+       lda lfar                ; first between its rails
        bne cdone
        lda joy                 ; a side alone: off the ladder where something carries him
        and #$0f
        cmp #4
        beq coff
        cmp #8
        beq coff
        jmp cmove
coff    lda py                  ; the nearest row
        sta oldy
        clc
        adc #4
        and #$f8
        sta py
        lda joy
        and #8                  ; to the right: + 8
        bne +
        lda #<(-9)
+       jsr colat
        sta t5
        sta t6
        jsr wallcol
        bcs cstay
        lda py
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #3
        beq cstay
        lda #0
        sta st
        sta fallh
        beq cdir
cstay   lda oldy                ; nothing there: he stays on the ladder
        sta py
        rts
cdir    ldx #0
        lda joy
        and #4
        beq +
        inx
+       stx fdir
cdone   rts
cmove   lda frame               ; 1 and 2 pixels in turn
        and #1
        clc
        adc #1
        sta k
cstep   lda joy
        and #1
        beq cdn
        dec py
        jsr bodycols            ; the head at a ceiling
        lda py
        sec
        sbc ph
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #1
        beq +
        inc py
        rts
+       jsr ladhold
        bne cnext
        lda #0                  ; the top: he stands
        sta st
        sta jbuf
        rts
cdn     lda joy
        and #2
        beq cdone
        lda py                  ; the ground
        and #7
        bne +
        jsr bodycols
        lda py
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #1
        beq +
        lda #0
        sta st
        rts
+       inc py
        jsr ladhold
        bne cnext
        lda #1                  ; the ladder ends
        sta st
        lda #0
        sta lock
        rts
cnext   dec k
        bne cstep
        jmp updown

; px two pixels nearer to the middle of the ladder; lfar: still more than 3 beside it
ladmid  ldx #0
        lda lcx
        sec
        sbc px
        sta t2
        lda lcx+1
        sbc px+1
        bmi lml
        lda t2
        cmp #4
        bcc +
        inx
+       stx lfar
        cmp #2
        bcc +
        lda #2
+       clc
        adc px
        sta px
        bcc lmx
        inc px+1
lmx     rts
lml     lda t2
        cmp #$fd
        bcs +
        inx
+       stx lfar
        cmp #$ff
        beq +
        lda #$fe
+       clc
        adc px
        sta px
        bcs lmx
        dec px+1
        rts
lfar    !byte 0

; ---- walking: the wanted speed, one step nearer to it, the walls
walk    ldx sset
        lda spl,x
        sta vtl
        lda sph,x
        sta vth
        lda low
        beq +
        lda #CRAWL
        sta vtl
        lda #0
        sta vth
+       lda joy
        and #12
        beq wstop
        cmp #12
        beq wstop
        and #4
        beq wacc
        lda #0                  ; to the left: negative
        sec
        sbc vtl
        sta vtl
        lda #0
        sbc vth
        sta vth
        jmp wacc
wstop   lda #0
        sta vtl
        sta vth
wacc    lda vtl                 ; wanted - now
        sec
        sbc vxl
        sta t0
        lda vth
        sbc vxh
        sta t1
        ora t0
        beq wmove
        lda t1
        bmi wless
        bne +
        lda t0
        cmp #ACC
        bcc wset
+       lda vxl
        clc
        adc #ACC
        sta vxl
        bcc wmove
        inc vxh
        jmp wmove
wless   cmp #$ff
        bne +
        lda t0
        cmp #<(-ACC)
        bcs wset
+       lda vxl
        sec
        sbc #ACC
        sta vxl
        bcs wmove
        dec vxh
        jmp wmove
wset    lda vtl
        sta vxl
        lda vth
        sta vxh
wmove   lda vxh                 ; the way for the steps
        bpl +
        lda #0
        sec
        sbc vxl
        sta t0
        lda #0
        sbc vxh
        jmp ++
+       ldx vxl
        stx t0
++      asl t0
        rol
        asl t0
        rol
        asl t0
        rol
        clc
        adc anim
        cmp #40
        bcc +
        sbc #40
        inc step
        ldx step
        cpx #12
        bcc +
        ldx #0
        stx step
+       sta anim
        ldy #0
        lda vxh
        bpl +
        dey
+       lda pxf
        clc
        adc vxl
        sta pxf
        lda px
        adc vxh
        sta px
        tya
        adc px+1
        sta px+1
        lda vxh
        bmi wleft
        ora vxl
        beq wx
        lda #HALF-1             ; a wall on the right
        jsr colat
        jsr wallcol
        bcc wx
        lda t2
        jsr mul8
        lda t0
        sec
        sbc #HALF
        sta px
        lda t1
        sbc #0
        sta px+1
        jmp whit
wleft   lda #<(-HALF)
        jsr colat
        jsr wallcol
        bcc wx
        inc t2
        lda t2
        jsr mul8
        lda t0
        clc
        adc #HALF
        sta px
        lda t1
        adc #0
        sta px+1
whit    lda #0
        sta vxl
        sta vxh
        sta pxf
wx      rts

; t0/t1 = a * 8
mul8    sta t0
        lda #0
        sta t1
        asl t0
        asl t0
        asl t0
        rol t1
        rts

; does the body touch spikes?
deadly  jsr bodycols
        jsr bodyrows
        ldx t3
-       jsr rowor
        and #8
        bne die
        cpx t4
        beq +
        dex
        jmp -
+       rts
die     lda #40
        sta dead
        lda #0
        sta energy
        sta hurt
        jsr hudenergy
        ldx #3
        jmp sfx

; the place to come back to
remember
        lda px
        sta rpx
        lda px+1
        sta rpx+1
        lda py
        sta rpy
        lda room
        sta rroom
        lda #0
        sta newroom
        rts

comeback
        lda rpx
        sta px
        lda rpx+1
        sta px+1
        lda rpy
        sta py
        lda #0
        sta vxl
        sta vxh
        sta vyl
        sta vyh
        sta st
        sta low
        sta pxf
        sta pyf
        sta jbuf
        sta fallh
        lda #EMAX
        sta energy
        jsr hudenergy
        jsr setheight
        lda rroom
        cmp room
        beq +
        sta room
        jmp loadroom
+       rts

; ---- the next room ---------------------------------------------------------------
sides   lda px+1                ; left of -4?
        bpl +
        lda px
        cmp #$fc
        bcs sidex
        lda room
        and #1
        beq sidex
        lda px
        clc
        adc #<320
        sta px
        lda px+1
        adc #>320
        sta px+1
        dec room
        jmp loadroom
+       beq sidex               ; right of 323?
        lda px
        cmp #<324
        bcc sidex
        lda room
        and #1
        bne sidex
        lda px
        sec
        sbc #<320
        sta px
        lda px+1
        sbc #>320
        sta px+1
        inc room
        jmp loadroom
sidex   rts

; up: more than half of the figure is above the room; down: 8 lines more than half below it
updown  lda ph
        lsr
        clc
        adc #64
        cmp py
        bcc +
        beq +
        lda room
        cmp #2
        bcc udx
        sbc #2
        sta room
        lda py
        clc
        adc #160
        sta py
        lda st                  ; jumping: enough swing to land beside the hole
        cmp #1
        bne loadroom
        lda vyh
        cmp #$fc
        bcc loadroom
        lda #$fc
        sta vyh
        lda #0
        sta vyl
        sta jumping
        jmp loadroom
+       clc
        adc #168
        cmp py
        bcs udx
        lda room
        cmp #2
        bcs udx
        adc #2
        sta room
        lda py
        sec
        sbc #160
        sta py
        jsr loadroom
        lda st                  ; a platform in the rows he fell past while out of sight
        cmp #1
        bne udx
        jsr bodycols
        lda py
        lsr
        lsr
        lsr
        sta t4
        ldx #10                 ; from the third row on
-       cpx t4
        beq +
        bcs udx
+       jsr rowor
        and #3
        bne +
        inx
        bne -
+       txa
        asl
        asl
        asl
        sta py
        lda #0
        sta st
        sta pyf
        sta vyl
        sta vyh
        jmp landed
udx     rts

; show the room: characters, colours, flags
loadroom
        lda #1
        sta newroom
        ldx #NSHOT-1
        lda #0
-       sta bact,x
        dex
        bpl -
        ldx room
        lda rooml,x
        sta lrsrc+1
        lda roomh,x
        sta lrsrc+2
        lda #<scr
        sta lrscr+1
        sta lrcol+1
        lda #>scr
        sta lrscr+2
        lda #$d8
        sta lrcol+2
        lda #<rfield
        sta lrfl+1
        lda #>rfield
        sta lrfl+2
        lda #20
        sta k
lrrow   ldx #39
lrsrc   ldy $ffff,x
        tya
lrscr   sta $ffff,x
        lda chcol,y
lrcol   sta $ffff,x
        lda chflag,y
lrfl    sta $ffff,x
        dex
        bpl lrsrc
        lda lrsrc+1
        clc
        adc #40
        sta lrsrc+1
        bcc +
        inc lrsrc+2
+       lda lrscr+1
        clc
        adc #40
        sta lrscr+1
        sta lrcol+1
        bcc +
        inc lrscr+2
        inc lrcol+2
+       lda lrfl+1
        clc
        adc #40
        sta lrfl+1
        bcc +
        inc lrfl+2
+       dec k
        bne lrrow
        ldx #39                 ; above and below: ladders go on; no room above: a wall
-       lda rfield,x
        and #4
        ldy room
        cpy #2
        bcs +
        ora #1
+       sta rtop,x
        lda rfield+760,x
        and #4
        sta rbot,x
        dex
        bpl -
        ; the top of a ladder carries like a platform
        ldx #27
lttop   lda rowl,x
        sta p0
        lda rowh,x
        sta p0+1
        lda rowl-1,x
        sta p1
        lda rowh-1,x
        sta p1+1
        ldy #39
-       lda (p0),y
        and #4
        beq +
        lda (p1),y
        and #4
        bne +
        lda (p0),y
        ora #2
        sta (p0),y
+       dey
        bpl -
        dex
        cpx #7
        bne lttop
        rts

; ---- aiming and shooting ---------------------------------------------------------
shoot   jsr fireaim
        sta aiming
        ldx #2
        lda aiming
        beq shaim
        lda st
        cmp #2
        beq shaim
        lda low
        bne shaim
        lda joy
        and #$0f
        tax
        lda aimtab,x
        tax
        cpx #4                  ; straight down only in the air
        bne shaim
        lda st
        bne shaim
        ldx #2
shaim   stx aim
        lda fcool
        beq +
        dec fcool
+       lda aiming
        beq shx0
        lda st
        cmp #2
        beq shx0
        lda fcool
        bne shx0
        ldy #NSHOT-1
-       lda bact,y
        beq shnew
        dey
        bpl -
shx0    rts
shnew   lda #9
        sta fcool
        lda #1
        sta bact,y
        lda aim                 ; table: aim + 5 for the small, 10 for the ducked figure, + 15 left
        ldx low
        beq +
        lda #10
        bne ++
+       ldx size
        beq ++
        clc
        adc #5
++      ldx fdir
        beq +
        clc
        adc #15
+       tax
        lda shmx,x
        bpl +
        clc
        adc px
        sta bxl,y
        lda px+1
        sbc #0
        jmp ++
+       clc
        adc px
        sta bxl,y
        lda px+1
        adc #0
++      sta bxh,y
        lda py
        sec
        sbc shmy,x
        sta by,y
        lda shvx,x
        sta bdx,y
        lda shvy,x
        sta bdy,y
        ldx #2
        jmp sfx
aiming  !byte 0
;                   -  u  d  ud l  lu ld -  r  ru rd -  -  -  -  -
aimtab  !byte       2, 0, 4, 2, 2, 1, 3, 2, 2, 1, 3, 2, 2, 2, 2, 2

shots   ldx #NSHOT-1
shloop  lda bact,x
        beq shnext
        lda bxl,x
        ldy bdx,x
        bmi +
        clc
        adc bdx,x
        sta bxl,x
        bcc ++
        inc bxh,x
        jmp ++
+       clc
        adc bdx,x
        sta bxl,x
        bcs ++
        dec bxh,x
++      lda by,x
        clc
        adc bdy,x
        sta by,x
        cmp #64                 ; out of the room?
        bcc shoff
        cmp #224
        bcs shoff
        lda bxh,x
        beq +
        bmi shoff
        lda bxl,x
        cmp #64
        bcs shoff
+       lda by,x                ; a wall?
        lsr
        lsr
        lsr
        tay
        lda rowl,y
        sta p0
        lda rowh,y
        sta p0+1
        lda bxh,x
        lsr
        lda bxl,x
        ror
        lsr
        lsr
        tay
        lda (p0),y
        and #1
        beq shnext
shoff   lda #0
        sta bact,x
shnext  dex
        bpl shloop
        rts

; ---- the sprites -----------------------------------------------------------------
sprites lda #0
        sta shen
        lda hurt
        beq +
        dec hurt
+       ora dead                ; blinks while dead or hurt
        beq +
        and #4
        bne +
        jmp spshots
+       lda py                  ; lower sprite: line and place
        sec
        sbc #35
        sta shy+1
        sta shy
        lda px
        clc
        adc #12
        sta shx+1
        sta shx
        lda px+1
        adc #0
        and #1
        sta shxh+1
        sta shxh
        lda #6                  ; trousers
        sta shc+1
        lda #2
        sta shc
        lda #2                  ; most of the time one sprite: the second
        sta shen
        lda st
        cmp #2
        bne spstand
        lda py                  ; ---- climbing
        lsr
        lsr
        lsr
        and #1
        sta t0
        lda size
        bne +
        lda t0
        clc
        adc #P_CLOW
        sta shp+1
        lda t0
        clc
        adc #P_CUP
        sta shp
        jmp sptop
+       lda t0
        clc
        adc #P_CSMALL
        sta shp+1
        jmp spred
spstand lda low
        beq sptall
        lda vxl                 ; ---- ducked, crawling
        ora vxh
        beq +
        lda step
        and #1
        clc
        adc #P_CRAWL
        jmp ++
+       lda scheme
        clc
        adc #P_DUCK
++      jsr spside
        sta shp+1
        jmp spred
sptall  lda size
        beq +
        jmp spsmall
+       ; ---- two sprites: the legs
        lda st
        beq splg
        ldx #P_LJUMP
        lda vyh
        bmi +
        ldx #P_LFALL
+       txa
        jmp splset
splg    lda vxl
        ora vxh
        bne +
        lda #P_LSTAND
        jmp splset
+       ldx step
        lda mod6,x
        clc
        adc #P_LRUN
splset  jsr spside
        sta shp+1
        lda scheme              ; the body
        bne spfree
        lda aim
        clc
        adc #P_TAIM
        jmp sptset
spfree  ldx #0
        lda st
        bne +
        lda vxl
        ora vxh
        beq ++
        ldx step
        lda swing,x
        tax
        jmp ++
+       ldx #1
++      txa
        clc
        adc #P_TFREE
sptset  jsr spside
        sta shp
sptop   lda shy
        sec
        sbc #TOPOFF
        sta shy
        lda #3
        sta shen
        jmp spshots
        ; ---- one sprite
spsmall lda scheme
        bne spsf
        lda st
        beq +
        lda aim
        clc
        adc #P_SAIR
        jmp spsset
+       lda vxl
        ora vxh
        beq spsst
        ldx aim
        beq spsst
        cpx #4
        beq spsst
        lda step
        and #3
        clc
        adc srun-1,x
        jmp spsset
spsst   lda aim
        clc
        adc #P_SAIM
        jmp spsset
spsf    lda st
        beq +
        lda #P_SFAIR
        jmp spsset
+       lda vxl
        ora vxh
        bne +
        lda #P_SFREE
        jmp spsset
+       lda step
        and #3
        clc
        adc #P_SFRUN
spsset  jsr spside
        sta shp+1
spred   lda #2
        sta shc+1
spshots ldx #NSHOT-1            ; the shots: sprites 2 ..
-       lda bact,x
        beq +
        lda bxl,x
        clc
        adc #12
        sta shx+2,x
        lda bxh,x
        adc #0
        and #1
        sta shxh+2,x
        lda by,x
        sec
        sbc #24
        sta shy+2,x
        lda #P_BULLET
        sta shp+2,x
        lda #7
        sta shc+2,x
        lda shen
        ora shbit,x
        sta shen
+       dex
        bpl -
        lda #1
        sta ready
        rts
shbit   !byte 4, 8, 16, 32, 64
swing   !byte 0, 2, 2, 0, 1, 1, 0, 2, 2, 0, 1, 1
mod6    !byte 0, 1, 2, 3, 4, 5, 0, 1, 2, 3, 4, 5
srun    !byte P_SRUN, P_SRUN+SMALLRUN, P_SRUN+SMALLRUN+SMALLRUN

; the picture for the side he looks to
spside  ldy fdir
        beq +
        clc
        adc #SIDEN
+       rts

; ---- the panel -------------------------------------------------------------------
drawhud ldx #199
-       lda hudtext,x
        sta scr+800,x
        lda #0
        sta $d800+800,x
        dex
        cpx #$ff
        bne -
hudvals lda scheme
        ldx #0
        jsr hudval
        lda size
        clc
        adc #2
        ldx #1
        jsr hudval
        lda jset
        clc
        adc #4
        ldx #2
        jsr hudval
        lda sset
        clc
        adc #7
        ldx #3
        jsr hudval
        lda fmode
        clc
        adc #10
        ldx #4
        jsr hudval
        lda fset
        clc
        adc #13
        ldx #5
        jsr hudval
hudenergy
        ldx #0                  ; a cell for every 8
        lda energy
        clc
        adc #7
        lsr
        lsr
        lsr
        sta t0
-       lda #CHBAR
        cpx t0
        bcc +
        lda #160
+       sta scr+871,x
        inx
        cpx #8
        bne -
        rts
; text a (13 characters) at place x
hudval  tay
        lda hvtl,y
        sta p0
        lda hvth,y
        sta p0+1
        lda hvpl,x
        sta p1
        lda hvph,x
        sta p1+1
        ldy #12
-       lda (p0),y
        sta (p1),y
        dey
        bpl -
        rts
hvpl    !byte <(scr+928), <(scr+948), <(scr+968), <(scr+988), <(scr+888), <(scr+908)
hvph    !byte >(scr+928), >(scr+948), >(scr+968), >(scr+988), >(scr+888), >(scr+908)
`
