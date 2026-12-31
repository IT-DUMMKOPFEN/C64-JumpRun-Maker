package game

// engineAsm: the game engine (ACME syntax). The generator writes the constants in front of it
// and the tables and data behind it (see build.go).
const engineAsm = `
; ===================================================================================
; C64 JumpRun Maker – engine: rooms, HUD, enemies, dialogs, sprite multiplexer
; ===================================================================================

; ---- zero page ----
lzsrc   = $02
lzdst   = $04
lzcp    = $06
p0      = $08
p1      = $0a
p2      = $0c
t0      = $0e
t1      = $0f
t2      = $10
t3      = $11
joy     = $12           ; joystick, 1 = pressed: bit 0 up, 1 down, 2 left, 3 right, 4 fire
fireold = $13
fflag   = $14           ; counted by the raster interrupt every frame
mode    = $15           ; 0: picture or text, 1: game
evbase  = $16           ; 0 / 32: event list shown
ready   = $17           ; the other list is made
evi     = $18
secx    = $19
secy    = $1a
secn    = $1b
story   = $1c
lives   = $1d
energy  = $1e
score   = $1f           ; 3 bytes BCD
invul   = $22
dlg     = $23           ; 1: dialog open
dlgp    = $24           ; 2 bytes
fcool   = $26
rstart  = $29           ; start after losing a life
rnd     = $2a           ; 2 bytes
hdirty  = $2c
cur     = $2d           ; object being moved
mdx     = $2e
mdy     = $2f
px16    = $30           ; 2 bytes: point to test
py8     = $32
ttyp    = $33
cnt     = $34
blk     = $35
gstate  = $38           ; 1 game over, 2 won
touch   = $39
wb      = $3a           ; event list being made (0 / 32)
sb      = $3b           ; sprite shadow being made (0 / 16)
nvis    = $3c
sff     = $3d           ; sound: 2 bytes frequency
sfd     = $3f           ; 2 bytes change
sft     = $41
sfw     = $42
dlglast = $43
tmpw    = $44           ; 2 bytes
oldx    = $46           ; 2 bytes
oldy    = $48
moved   = $49
k       = $4a
nev     = $4b
dlgfire = $4c

; ---- buffers ----
secbuf  = $b000         ; characters of the section
cfl     = $b400         ; flags of the cells: 1 solid, 2 deadly
cac     = $b800         ; action of the cell (index + 1 in the list of the section)
consum  = $bc00         ; collected pickups (32 bytes of bits)
oact    = $bc20         ; objects: 0 player, 1..6 enemies, 7..9 shots, 10..15 enemy shots
oxl     = oact+16
oxh     = oact+32
oy      = oact+48       ; y + 32
odir    = oact+64
ophase  = oact+80
oanim   = oact+96
otyp    = oact+112
ohp     = oact+128
oai     = oact+144
otim    = oact+160
ost     = oact+176
odx     = oact+192
ody     = oact+208
odmg    = oact+224
ostory  = oact+240
ocx     = $bd20         ; centre x / 2
ocy     = $bd30         ; centre y (+ 32)
evline  = $bd60         ; event lists: 2 × 32
evtype  = $bda0
evarg   = $bde0
shn     = $bf00         ; 2: sprites in each shadow
ospd    = $bf10         ; speed of each object in 1/4 pixels per frame
oacc    = $bf20         ; quarter pixels left over
wkp     = $bf30         ; frames to the next walking sound of the player
wke     = $bf31         ; … of the enemies
pmoved  = $bf32         ; the player moved in this frame
emoved  = $bf33         ; an enemy moved in this frame
keys    = $bf34         ; keys held: bit 0 red, 1 blue, 2 yellow
swon    = $bf35         ; 2 bytes: switches touched (bit per switch 1..16)
rcp     = $bf37         ; 1: a save point was touched
rsec    = $bf38         ; save point: section, x (2 bytes), y
rpxl    = $bf39
rpxh    = $bf3a
rpy     = $bf3b
dlgq    = $bf3f         ; 1: the dialog ends with a question
dlgch   = $bf40         ; the answer chosen: 0 yes, 1 no
dlgpend = $bf41         ; story point that counts with "yes"
cursong = $bf42         ; the tune playing
dlgold  = $bf43         ; joystick of the last frame (question)
antim   = $bf50         ; animated characters: frames left, frame shown (16 each)
anfrm   = $bf60
hisc    = $bf70         ; the 5 best scores (3 bytes BCD each)
espi    = $bf44         ; enemy shots: pattern entry, shots left, slot
espn    = $bf45
esps    = $bf46
dlgnew  = $bf47         ; directions pressed in this frame (question)
scradd  = $bf7f         ; 0, or 4 while the dialog is drawn on the second screen (scrolling)
i0      = $50           ; (zero page of the interrupt)
i1      = $51
i2      = $52
NOBJ    = 16            ; 15: the upper body of the player
NSHT    = 15            ; end of the shots

        *= $0801
        !word bend, 2026
        !byte $9e, SYSD0, SYSD1, SYSD2, SYSD3, SYSD4, 0
bend    !word 0

        *= CODE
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
        lda #$7f
        sta $dc00
        lda #0
        sta $dc03
        lda $dd02
        ora #3
        sta $dd02
        lda $dd00               ; VIC bank 3 ($c000-$ffff)
        and #$fc
        sta $dd00
        lda #0
        sta $d015
        sta mode
        sta fflag
        sta sft
        lda #$5a
        sta rnd
        lda #$c3
        sta rnd+1
        ldx #$18                ; SID quiet
        lda #0
-       sta $d400,x
        dex
        bpl -
        jsr gfxinit
        ldx #14
        lda #0
-       sta hisc,x
        dex
        bpl -
        sta scradd
        lda #SONG0
        sta cursong
        jsr musinit
        lda #1
        sta $d01a
        lda #$0b
        sta $d011
        lda #251
        sta $d012
        lda #$ff
        sta $d019
        cli
        jmp title
nmi     rti

; ---- the states ----------------------------------------------------------------
title   jsr toquiet
        lda #0
        jsr showpic
        jsr waitfire
newgame lda #LIVES0
        sta lives
        lda #EMAX
        sta energy
        lda #0
        sta score
        sta score+1
        sta score+2
        sta story
        sta gstate
        sta dlg
        sta invul
        sta touch
        sta fcool
        ldx #31
-       sta consum,x
        sta killed,x
        dex
        bpl -
        sta showr
        ldx #7
        lda #255
-       sta bhid,x
        dex
        bpl -
        lda #0
        sta keys
        sta swon
        sta swon+1
        sta rcp
        sta rrok
        sta pside
        sta gthr
        lda #1                  ; (a key held now does not throw)
        sta gkey
        lda #GSTART
        sta grenn
        lda #ASTART
        sta ammo
        lda #0
        sta usehold
        sta hintc
        sta usea
        sta dlgq
        sta pendst
        jsr aninit
!ifdef CANIM
        jsr cainit
!endif
        lda cursong             ; the tune of the start
        cmp #SONG0
        beq +
        lda #SONG0
        sta cursong
        jsr musinit
+
        lda #START0
        sta rstart
        jsr gfxinit             ; (the picture used the sprite memory)
        jsr clrscr
        lda #D18TOP
        sta $d018
        lda #1
        sta wkp
        sta wke
        lda #0
        sta pmoved
        sta emoved
        lda #D16MAP
        sta $d016
        lda #MC1
        sta $d022
        lda #MC2
        sta $d023
        jsr drawhud
        lda #1
        sta hdirty
        ldx rstart
        jsr gostart
        lda #0
        sta evbase
        sta evi
        sta ready
        lda #251
        sta evline
        lda #2
        sta evtype
        jsr sprites
        lda #1
        sta mode
gloop   lda fflag
-       cmp fflag
        beq -
        jsr input
        lda dlg
        beq +
        jsr dlgstep
        jmp gl2
+       jsr anims
!ifdef BLOCKS
        jsr blocks
!endif
!ifdef CANIM
        jsr canim
!endif
        jsr player
        jsr enemies
        jsr walksnd
        jsr shots
        jsr collide
        ldx #0
        lda pendst              ; a defeated enemy counts as a story point
        beq +
        stx pendst
        jsr storypt
+       lda invul
        beq gl2
        dec invul
gl2
        lda hdirty
        beq +
        jsr hud
        lda #0
        sta hdirty
+       jsr sprites
        lda gstate
        bne +
        jmp gloop
+
        lda gstate
        cmp #1
        bne +
        jsr toquiet
        lda #1
        jsr showpic
        jsr waitfire
        jsr highsc
        jmp title
+       jsr toquiet
        lda #2
        jsr showpic
        jsr waitfire
        jsr highsc
        jmp title

; walking sounds: every WALKRATE frames while the player walks, else for the enemies
walksnd lda pmoved
        beq ws2
        dec wkp
        bne wsx
        lda #WALKRATE
        sta wkp
        lda sft
        bne wsx
        lda #SNDWALK
        jsr sound
        jmp wsx
ws2     lda emoved
        beq wsx
        dec wke
        bne wsx
        lda #EWALKRATE
        sta wke
        lda sft
        bne wsx
        lda #SNDEWALK
        jsr sound
wsx     lda #0
        sta pmoved
        sta emoved
        rts

; ---- animated characters: every ANSPD frames the next frame into the character
aninit  ldx #0
-       cpx #ANIMS
        beq +
        lda #0
        sta anfrm,x
        lda anspd,x
        sta antim,x
        jsr ancopy
        inx
        jmp -
+       rts
anims   ldx #0
-       cpx #ANIMS
        beq +
        dec antim,x
        bne ++
        lda anspd,x
        sta antim,x
        inc anfrm,x
        lda anfrm,x
        cmp ancnt,x
        bcc +++
        lda #0
        sta anfrm,x
+++     jsr ancopy
++      inx
        jmp -
+       rts
ancopy  lda anch,x              ; destination: $c800 + character * 8
        sta p0
        lda #0
        sta p0+1
        asl p0
        rol p0+1
        asl p0
        rol p0+1
        asl p0
        rol p0+1
        lda p0+1
        clc
        adc #$c8
        sta p0+1
        lda anfrm,x             ; source: the frames + frame * 8
        asl
        asl
        asl
        clc
        adc anlo,x
        sta p1
        lda anhi,x
        adc #0
        sta p1+1
        ldy #7
-       lda (p1),y
        sta (p0),y
        dey
        bpl -
        rts

; ---- the 5 best scores after a game ----------------------------------------------
highsc  lda #HISCORES
        bne +
        rts
+       lda #$ff
        sta t3                  ; place of the new score (none)
        ldx #0
hsl     lda score
        cmp hisc,x
        bcc hsnext
        bne hsins
        lda score+1
        cmp hisc+1,x
        bcc hsnext
        bne hsins
        lda score+2
        cmp hisc+2,x
        beq hsnext
        bcs hsins
hsnext  inx
        inx
        inx
        cpx #15
        bne hsl
        jmp hsshow
hsins   stx t2
        stx t3
        ldy #11
-       cpy t2
        bcc +
        lda hisc,y
        sta hisc+3,y
        dey
        bpl -
+       ldx t2
        lda score
        sta hisc,x
        lda score+1
        sta hisc+1,x
        lda score+2
        sta hisc+2,x
hsshow  jsr clrscr
        lda #D18SYS
        sta $d018
        lda #$08
        sta $d016
        ldy #10                 ; HIGH SCORES
-       lda hstit,y
        sta $c000+6*40+15,y
        dey
        bpl -
        lda #0
        sta k                   ; entry * 3
        lda #<($c000+10*40+15)
        sta p1
        lda #>($c000+10*40+15)
        sta p1+1
hsrow   lda k                   ; "1.  000000"
        ldx #0
-       cmp #3
        bcc +
        sbc #3
        inx
        bne -
+       txa
        clc
        adc #$31
        ldy #0
        sta (p1),y
        lda #$2e
        iny
        sta (p1),y
        ldy #4
        ldx k
        lda hisc,x
        jsr hsbcd
        lda hisc+1,x
        jsr hsbcd
        lda hisc+2,x
        jsr hsbcd
        lda k                   ; the new one in yellow
        cmp t3
        bne +
        lda p1+1
        pha
        clc
        adc #>($d800-$c000)
        sta p1+1
        ldy #9
        lda #7
-       sta (p1),y
        dey
        bpl -
        pla
        sta p1+1
+       lda p1
        clc
        adc #80
        sta p1
        bcc +
        inc p1+1
+       lda k
        clc
        adc #3
        sta k
        cmp #15
        bne hsrow
        jmp waitfire
hsbcd   pha
        lsr
        lsr
        lsr
        lsr
        ora #$30
        sta (p1),y
        iny
        pla
        and #15
        ora #$30
        sta (p1),y
        iny
        rts
hstit   !byte 8, 9, 7, 8, $20, 19, 3, 15, 18, 5, 19

; back to the simple interrupt, no sprites
toquiet lda #0
        sta mode
        sta $d015
        lda fflag
-       cmp fflag
        beq -
        rts

input   lda $dc00
        eor #$ff
        and #$1f
        sta joy
        rts

; wait for the fire button (released, pressed, released)
waitfire
-       jsr input
        and #$10
        bne -
-       jsr input
        and #$10
        beq -
-       jsr input
        and #$10
        bne -
        rts

; ---- graphics ------------------------------------------------------------------
gfxinit php
        sei
        lda #$34                ; all RAM: the character sets lie under the I/O area
        sta $01
        lda #<pkmapcs
        sta lzsrc
        lda #>pkmapcs
        sta lzsrc+1
        lda #<$c800
        sta lzdst
        lda #>$c800
        sta lzdst+1
        jsr unpack
        lda #<pksyscs
        sta lzsrc
        lda #>pksyscs
        sta lzsrc+1
        lda #<$d000
        sta lzdst
        lda #>$d000
        sta lzdst+1
        jsr unpack
        lda #<pkspr
        sta lzsrc
        lda #>pkspr
        sta lzsrc+1
        lda #<$d800
        sta lzdst
        lda #>$d800
        sta lzdst+1
        jsr unpack
        lda #$35
        sta $01
        lda #SPRMC1
        sta $d025
        lda #SPRMC2
        sta $d026
        lda #0
        sta $d017
        sta $d01d
        sta $d01b
        plp
        rts

clrscr  ldx #0
-       lda #BLANKSYS
        sta $c000,x
        sta $c100,x
        sta $c200,x
        sta $c2e8,x
        lda #1
        sta $d800,x
        sta $d900,x
        sta $da00,x
        sta $dae8,x
        inx
        bne -
        lda #BORDER
        sta $d020
        lda #BG
        sta $d021
        lda #$1b
        sta $d011
        rts

; picture a (0 title, 1 game over, 2 won): bitmap, else text
showpic tax
        lda pictab,x
        bne +
        jmp showtxt
+       stx t0
        lda #$0b                ; screen off while unpacking
        sta $d011
        txa
        asl
        asl
        asl
        tax
        stx t1
        php
        sei
        lda #$34
        sta $01
        lda picdat,x
        sta lzsrc
        lda picdat+1,x
        sta lzsrc+1
        lda #<$e000
        sta lzdst
        lda #>$e000
        sta lzdst+1
        jsr unpack
        ldx t1
        lda picdat+2,x
        sta lzsrc
        lda picdat+3,x
        sta lzsrc+1
        lda #<$c400
        sta lzdst
        lda #>$c400
        sta lzdst+1
        jsr unpack
        lda #$35
        sta $01
        ldx t1
        lda picdat+4,x
        sta lzsrc
        lda picdat+5,x
        sta lzsrc+1
        lda #<$d800
        sta lzdst
        lda #>$d800
        sta lzdst+1
        jsr unpack
        plp
        ldx t1
        lda picdat+6,x
        sta $d021
        lda picdat+7,x
        sta $d020
        ldx t0
        lda pictab,x
        and #$10
        ora #$08
        sta $d016
        lda #$18                ; screen $c400, bitmap $e000
        sta $d018
        lda #$3b
        sta $d011
        rts

; text screen a
showtxt txa
        pha
        jsr clrscr
        lda #D18SYS
        sta $d018
        lda #$08
        sta $d016
        pla
        tax
        lda txtlo,x
        sta p0
        lda txthi,x
        sta p0+1
        lda #<($c000+8*40)
        sta p1
        lda #>($c000+8*40)
        sta p1+1
        jsr prtext
        rts

; print lines (length, screen codes; $fe = end) centred from p1, a line every 2 rows
prtext  ldy #0
        lda (p0),y
        cmp #$fe
        bne +
        rts
+       cmp #$ff
        bne +
        jsr inc0
        jmp prtext
+       sta t0                  ; length
        jsr inc0
        lda #40                 ; start = (40 - length) / 2
        sec
        sbc t0
        lsr
        clc
        adc p1
        sta p2
        lda p1+1
        adc #0
        sta p2+1
        ldy #0
-       cpy t0
        beq +
        lda (p0),y
        sta (p2),y
        iny
        bne -
+       lda p0
        clc
        adc t0
        sta p0
        bcc +
        inc p0+1
+       lda p1
        clc
        adc #80
        sta p1
        bcc +
        inc p1+1
+       jmp prtext

inc0    inc p0
        bne +
        inc p0+1
+       rts

; ---- sections ------------------------------------------------------------------
; the player to start x (number) / goal x
gostart lda stsec,x
        sta secn
        lda stpxl,x
        sta px
        lda stpxh,x
        sta px+1
        lda stpy,x
        sta py
        jsr preset
        jmp enter
gogoal  lda gosec,x
        sta secn
        lda gopxl,x
        sta px
        lda gopxh,x
        sta px+1
        lda gopy,x
        sta py
        jsr preset
        jmp enter

; show section secn: characters, colours, actions, enemies
enter
        ldx secn
        lda secsong,x           ; the tune of the room (0: keep it)
        beq +
        sec
        sbc #1
        cmp cursong
        beq +
        sta cursong
        jsr musinit
+       ldx secn
        lda secxof,x
        sta secx
        lda secyof,x
        sta secy
        lda #0
        sta otyp
        sta dlg
        sta showr
        sta shn                 ; the figures of the old room go with its picture
        sta shn+1
        sta $d015
        lda $d011               ; (bit 7 reads the raster: keep it 0)
        and #$6f
        sta $d011
        ldx secn
        lda seclo,x
        sta lzsrc
        lda sechi,x
        sta lzsrc+1
        lda #<secbuf
        sta lzdst
        lda #>secbuf
        sta lzdst+1
        jsr unpack
!ifdef BLOCKS
        jsr blinit
!endif
        jsr drawsec
        jsr spawn
        lda #1                  ; what he touches now does not trigger
        sta atfirst
        sta entered
        sta newroom
        sta hdirty
        sta showr               ; (the picture comes back with the first sprite list, see frame1)
        jmp ppose

; the play field from secbuf, then the actions of the section
drawsec lda #0
        sta usea
        lda #<secbuf
        sta p0
        lda #>secbuf
        sta p0+1
        lda #<(SCR+FOY*40+FOX)
        sta p1
        lda #>(SCR+FOY*40+FOX)
        sta p1+1
        lda #<($d800+FOY*40+FOX)
        sta p2
        lda #>($d800+FOY*40+FOX)
        sta p2+1
!ifdef CELLCOL
        ldx secn                ; colours of the cells (high byte 0: only those of the characters)
        lda sclo,x
        sta lzsrc
        lda schi,x
        sta lzsrc+1
        lda #1
        sta t2
!endif
        lda #FH
        sta cnt
--      ldy #FW-1
-       lda (p0),y
        sta (p1),y
        tax
        lda colt,x
!ifdef CELLCOL
        ldx lzsrc+1
        beq ++
        dec t2
        bne +
        sty t3                  ; the next run
        ldy #0
        lda (lzsrc),y
        inc lzsrc
        bne +++
        inc lzsrc+1
+++     pha
        and #15
        tay
        iny
        sty t2
        pla
        lsr
        lsr
        lsr
        lsr
        sta t1
        ldy t3
+       lda t1
++
!endif
        sta (p2),y
        dey
        bpl -
        lda p0
        clc
        adc #FW
        sta p0
        bcc +
        inc p0+1
+       lda p1
        clc
        adc #40
        sta p1
        sta p2
        bcc +
        inc p1+1
        inc p2+1
+       dec cnt
        bne --
        ; the cell flags (walls, deadly), no actions yet
        ldx secn
        lda sflo,x
        sta lzsrc
        lda sfhi,x
        sta lzsrc+1
        lda #<cfl
        sta lzdst
        lda #>cfl
        sta lzdst+1
        jsr unpack
        lda #<cac
        sta p0
        lda #>cac
        sta p0+1
        ldx #4
        lda #0
        tay
-       sta (p0),y
        iny
        bne -
        inc p0+1
        dex
        bne -
        ; the actions
        ldx secn
        lda salo,x
        sta p2
        lda sahi,x
        sta p2+1
        ldy #0
        lda (p2),y
        sta cnt
        lda #0
        sta k
        jsr inc2
dsloop  lda k
        cmp cnt
        bne +
        jmp flagrows
+       ldy #1                  ; cell index = rowl[y] + x
        lda (p2),y
        tax
        ldy #0
        lda (p2),y
        clc
        adc rowl,x
        sta p0
        lda rowh,x
        adc #0
        sta p0+1
        ldy #2
        lda (p2),y              ; kind
        cmp #ACTDOOR
        beq dsdoor
        cmp #ACTENERGY
        beq dspj
        cmp #ACTLIFE
        beq dspj
        cmp #ACTENEMY
        beq dsnext
        cmp #ACTKEY
        beq dspj
        cmp #ACTGREN
        beq dspj
        cmp #ACTAMMO
        beq dspj
        cmp #ACTLOCK
        beq dslock
        cmp #ACTGATE
        beq dsgate
        ; start, goal, story, switch, save point: the cell has the action
dsact   lda k
        clc
        adc #1
        ldx #<cac
        ldy #>cac
        jsr putcell
!ifdef OBJECTS
        jsr dsafter
!endif
dsnext  inc k
        lda p2
        clc
        adc #7
        sta p2
        bcc +
        inc p2+1
+       jmp dsloop
dspj    jmp dspick
dsflag  ldx #<cfl
        ldy #>cfl
        jsr orcell
        jmp dsnext
dsdoor  ldy #3
        lda story               ; open from story point n?
        cmp (p2),y
        bcc +
        iny
        lda (p2),y              ; … and closed again from the other one on?
        beq ++
        cmp story
        beq +
        bcs ++
+       lda #1
        jmp dsflag
++      lda #DCHR
        ldx #DCOL
        jsr drawcell
        jmp dsnext
dslock  ldy #3                  ; locked door: opened?
        lda (p2),y
        jsr isconsumed
        bne dsopen
        lda #4                  ; a wall until he comes with the key (see trylock)
        ldx #<cfl
        ldy #>cfl
        jsr orcell
        jmp dsact
dsopen  lda #DCHR
        ldx #DCOL
        jsr drawcell
        jmp dsnext
dsgate  ldy #3                  ; gate: its switch touched?
        lda (p2),y
        jsr swtest
        bne dsopen
        lda #1
        jmp dsflag
dspick  ldy #3                  ; pickup: collected?
        lda (p2),y
        jsr isconsumed
        bne +
        jmp dsact
+       ldy #2
        lda (p2),y
        cmp #ACTLIFE
        beq +
        lda #ECHR
        ldx #ECOL
        jsr drawcell
        jmp dsnext
+       lda #LCHR
        ldx #LCOL
        jsr drawcell
        jmp dsnext

!ifdef OBJECTS
dsafter
        ldy #5                  ; an object that looks different when it is done?
        lda (p2),y
        sta t2
        and #2
        beq dsaftx
        dey
        lda (p2),y
        sta t3
        ldy #2
        lda (p2),y
        cmp #ACTSTORY
        bne +
        iny
        lda story
        cmp (p2),y
        bcc dsaftx
        bcs dsaft
+       cmp #ACTSWITCH
        bne +
        iny
        lda (p2),y
        jsr swtest
        beq dsaftx
        bne dsaft
+       iny                     ; a station that works once
        lda (p2),y
        jsr isconsumed
        beq dsaftx
dsaft   ldy t3
        ldx colt,y
        tya
        jmp drawcell
dsaftx  rts
!endif

inc2    inc p2
        bne +
        inc p2+1
+       rts

; (base x/y + p0) = a
putcell sta t0
        txa
        clc
        adc p0
        sta p1
        tya
        adc p0+1
        sta p1+1
        ldy #0
        lda t0
        sta (p1),y
        rts
; (base + p0) |= a
orcell  sta t0
        txa
        clc
        adc p0
        sta p1
        tya
        adc p0+1
        sta p1+1
        ldy #0
        lda (p1),y
        ora t0
        sta (p1),y
        rts

; draw character a with colour x at the cell p0 (index in the play field)
drawcell
        sta t0
        stx t1
        lda p0                  ; row and column of the cell
        sta tmpw
        lda p0+1
        sta tmpw+1
        ldx #0
-       lda tmpw+1              ; row = index / FW (subtract)
        bne +
        lda tmpw
        cmp #FW
        bcc ++
+       lda tmpw
        sec
        sbc #FW
        sta tmpw
        bcs +
        dec tmpw+1
+       inx
        jmp -
++      lda scrl+FOY,x          ; screen address of the row + FOX + column
        clc
        adc #FOX
        adc tmpw
        sta p1
        lda scrh+FOY,x
        adc #0
        sta p1+1
        ldy #0
        lda t0
        sta (p1),y
        lda p1+1
        clc
        adc #>($d800-SCR)
        sta p1+1
        lda t1
        sta (p1),y
        rts

; pickup a collected? (z clear: yes)
isconsumed
        pha
        lsr
        lsr
        lsr
        tax
        pla
        and #7
        tay
        lda consum,x
        and bits,y
        rts
setconsumed
        pha
        lsr
        lsr
        lsr
        tax
        pla
        and #7
        tay
        lda consum,x
        ora bits,y
        sta consum,x
        rts
bits    !byte 1, 2, 4, 8, 16, 32, 64, 128
nbits   !byte $fe, $fd, $fb, $f7, $ef, $df, $bf, $7f

; the enemies of the section, no shots
spawn
        ldx #NOBJ-1
        lda #0
-       sta oact,x
        dex
        bne -
        lda #1
        sta k                   ; next enemy slot
        ldx secn
!ifdef GONE
        lda secen,x
        sta spidx
!endif
        lda salo,x
        sta p2
        lda sahi,x
        sta p2+1
        ldy #0
        lda (p2),y
        sta cnt
        jsr inc2
spl     lda cnt
        bne +
        rts
+       ldy #2
        lda (p2),y
        cmp #ACTENEMY
        beq +
        jmp spn
+
!ifdef GONE
        lda spidx               ; his number: that of the room and his place in its list
        cmp #255
        beq +
        inc spidx
        pha
        lsr
        lsr
        lsr
        tay
        pla
        sta baseid
        and #7
        tax
        lda killed,y
        and bits,x
        beq ++
        jmp spn                 ; defeated before
+       sta baseid
++
!endif
        ldx k
        cpx #7
        bcc +
        jmp spn
+       ldy #4                  ; defeated for good?
        lda (p2),y
        cmp #AISTORY
        beq +
        dey
        lda (p2),y
        beq +
        lda story
        cmp (p2),y
        bcc +
        jmp spn
+
        lda #1
        sta oact,x
!ifdef GONE
        lda baseid
        sta eid,x
!endif
        ldy #5
        lda (p2),y              ; type 0..4 → 1..5
        clc
        adc #1
        sta otyp,x
        tay
        lda thits,y
        sta ohp,x
        ldy #4                  ; behaviour (bit 7: a story figure that can be shot)
        lda (p2),y
        sta emort,x
        and #127
        sta oai,x
!ifdef GONE
        ldy otyp,x
        lda tboss,y
        beq +
        jsr bossback
+
!endif
        ldy #6                  ; speed in 1/4 pixels
        lda (p2),y
        sta ospd,x
        lda #0
        sta oacc,x
        ldy #3
        lda (p2),y
        sta ostory,x
        ldy #0                  ; x = column * 8 - 8: he stands in the middle of the cell
        lda (p2),y
        sta oxl,x
        lda #0
        sta oxh,x
        asl oxl,x
        rol oxh,x
        asl oxl,x
        rol oxh,x
        asl oxl,x
        rol oxh,x
        ldy otyp,x
        lda oxl,x
        clc
        adc #4
        sec
        sbc tcxo,y
        sta oxl,x
        bcs +
        dec oxh,x
+       ldy #1                  ; … on its bottom line
        lda (p2),y
        asl
        asl
        asl
        clc
        adc #32+7
        ldy otyp,x
        sec
        sbc tby1,y
        sta oy,x
        lda #DSTAND
        sta odir,x
        lda #0
        sta otim,x
        sta ost,x
        sta oanim,x
        sta ophase,x
        sta eair,x
        sta ealert,x
        sta efy,x
        sta ocy,x
        lda oxl,x               ; his place; he looks to the player
        sta ehxl,x
        lda oxh,x
        sta ehxh,x
        lda px
        sec
        sbc oxl,x
        lda px+1
        sbc oxh,x
        lda #0
        bcs +
        lda #1
+       sta eface,x
        sta ehome,x
        inc k
spn     dec cnt
        lda p2
        clc
        adc #7
        sta p2
        bcc +
        inc p2+1
+       jmp spl

; ---- cells ---------------------------------------------------------------------
; flags of the point (px16, py8): a ($80 outside); p0 = index of the cell
cellat
        lda px16+1
        bmi caout
        cmp #>FWPX
        bcc +
        bne caout
        lda px16
        cmp #<FWPX
        bcs caout
+       lda py8
        sec
        sbc #32
        bcc caout
        cmp #FHPX
        bcs caout
        lsr
        lsr
        lsr
        tay
        lda px16+1
        lsr
        lda px16
        ror
        lsr
        lsr
        clc
        adc rowl,y
        sta p0
        lda rowh,y
        adc #0
        sta p0+1
        lda p0
        clc
        adc #<cfl
        sta p1
        lda p0+1
        adc #>cfl
        sta p1+1
        ldy #0
        lda (p1),y
        rts
caout   lda #$80
        rts

; ---- moving --------------------------------------------------------------------
; move object cur by mdx, mdy (pixels, signed), stopped by walls; moved = pixels moved
trymove lda #0
        sta moved
        ldx cur
        lda otyp,x
        sta ttyp
        lda mdx
        sta cnt
tmx     lda cnt
        beq tmy
        jsr stepx
        bcs tmy
        inc moved
        lda cnt
        bmi +
        dec cnt
        jmp tmx
+       inc cnt
        jmp tmx
tmy     lda mdy
        sta cnt
tmy2    lda cnt
        beq tmend
        jsr stepy
        bcs tmend
        inc moved
        lda cnt
        bmi +
        dec cnt
        jmp tmy2
+       inc cnt
        jmp tmy2
tmend   rts

; one pixel across (cnt: direction); c set: blocked
stepx   ldx cur
        ldy ttyp
        lda cnt
        bmi +
        lda tbx1,y
        clc
        adc #1
        jmp ++
+       lda tbx0,y
        sec
        sbc #1
++      jsr addx                ; px16 = x + signed a
        lda px16                ; the edge stays in its column of cells: free (it stands there)
        and #7
        ldy cnt
        bmi +
        cmp #0
        bne sxfree0
        beq ++
+       cmp #7
        bne sxfree0
++      lda #0
        sta blk
        lda ttyp
        asl
        asl
        sta t2
        lda #4
        sta t3
-       ldx cur
        ldy t2
        lda oy,x
        clc
        adc tey,y
        sta py8
        jsr cellat
        ora blk
        sta blk
        inc t2
        dec t3
        bne -
        ldx cur
        lda #$85                ; walls, locked doors, outside
        and blk
        beq sxfree
        jmp sxblk
sxblk   sec
        rts
sxfree0 ldx cur
sxfree  lda cnt
        bmi +
        inc oxl,x
        bne ++
        inc oxh,x
        jmp ++
+       lda oxl,x
        bne +
        dec oxh,x
+       dec oxl,x
++      clc
        rts

; px16 = x of object cur + signed a
addx    ldx cur
        sta t0
        clc
        adc oxl,x
        sta px16
        lda t0
        bmi +
        lda oxh,x
        adc #0
        sta px16+1
        rts
+       lda oxh,x
        adc #$ff
        sta px16+1
        rts

; one pixel up / down
stepy   ldx cur
        ldy ttyp
        lda cnt
        bmi +
        lda tby1,y
        clc
        adc #1
        jmp ++
+       lda tby0,y
        sec
        sbc #1
++      clc
        adc oy,x
        sta py8
        and #7                  ; the edge stays in its row of cells: free
        ldy cnt
        bmi +
        cmp #0
        bne syfree
        beq ++
+       cmp #7
        bne syfree
++      lda #0
        sta blk
        lda ttyp
        asl
        asl
        sta t2
        lda #4
        sta t3
-       ldy t2
        lda tex,y
        jsr addx
        jsr cellat
        ora blk
        sta blk
        inc t2
        dec t3
        bne -
        ldx cur
        lda #$85
        and blk
        beq syfree
        jmp syblk
syblk   sec
        rts
syfree  lda cnt
        bmi +
        inc oy,x
        clc
        rts
+       dec oy,x
        clc
        rts

; action a (index in the list of the section) of the cell p0
action  sta acid
        jsr actptr
        ldy #2
        lda (p2),y
!ifdef OBJECTS
        ldy #5                  ; it waits for down
        lda (p2),y
        and #1
        beq ++
        lda usea
        bne +
        ldx acid
        inx
        stx usea
        lda p0
        sta usep
        lda p0+1
        sta usep+1
+       rts
++      ldy #2
        lda (p2),y
!endif
                                ; start, goal, story and save point: once per touch
        cmp #ACTSTART
        beq +
        cmp #ACTGOAL
        beq +
        cmp #ACTSTORY
        beq +
        cmp #ACTCHECK
        bne ++
+       lda acid                ; note it; was it touched in the last frame?
        clc
        adc #1
        ldx acn
        cpx #6
        bcs +
        sta acnow,x
        inc acn
+       ldx atfirst
        bne acrts
        ldx atn
-       dex
        bmi +
        cmp atouch,x
        bne -
acrts   rts
+       ldy #2
        lda (p2),y
++      jmp acdo
; p2 = action a in the list of the section
actptr  sta t0
        asl                     ; p2 = list + 1 + 7 * a
        asl
        asl
        sec
        sbc t0
        clc
        adc #1
        ldx secn
        clc
        adc salo,x
        sta p2
        lda sahi,x
        adc #0
        sta p2+1
        rts
acdo
!ifdef OBJECTS
        pha
        ldy #6                  ; only from a story point on?
        lda (p2),y
        beq +
        cmp story
        beq +
        bcc +
        pla
        jmp hint
+       pla
        cmp #ACTSTAT
        bne +
        jmp acstat
+
!endif
        cmp #ACTSTART
        beq acstart
        cmp #ACTGOAL
        beq acgoal
        cmp #ACTSTORY
        beq acstory
        cmp #ACTENERGY
        beq acenergy
        cmp #ACTAMMO
        bne +
        jmp acammo
+
        cmp #ACTGREN
        bne +
        jmp acgren
+
        cmp #ACTLIFE
        bne +
        jmp aclife
+       cmp #ACTKEY
        bne +
        jmp ackey
+       cmp #ACTSWITCH
        bne +
        jmp acswitch
+       cmp #ACTCHECK
        bne +
        jmp accheck
+       rts
acstart ldy #4                  ; back to the goal the player came from
        lda (p2),y
        beq +
        tax
        jmp gogoal
+       rts
acgoal  lda #SNDGOAL
        jsr sound
        ldy #4
        lda (p2),y
        bne +
        lda #2                  ; won
        sta gstate
        rts
+       sta rstart
        tax
        jmp gostart
acstory
!ifdef OBJECTS
        ldy #5                  ; used with down: also again
        lda (p2),y
        and #1
        bne +
!endif
        ldy #3                  ; by touch: only when it is new
        lda (p2),y
        sec
        sbc #1
        cmp story
        bcc acstorx
+       ldy #3
        lda (p2),y
        jmp storypt
acstorx rts
acenergy
        ldy #3
        lda (p2),y
        jsr setconsumed
        jsr clrcac
        lda energy
        clc
        adc #ENAMT
        bcs +
        cmp #EMAX
        bcc ++
+       lda #EMAX
++      sta energy
        lda #1
        sta hdirty
        lda #ECHR
        ldx #ECOL
        jsr drawcell
        lda #SNDENERGY
        jmp sound
aclife  ldy #3
        lda (p2),y
        jsr setconsumed
        jsr clrcac
        lda lives
        cmp #99
        bcs +
        inc lives
+       lda #1
        sta hdirty
        lda #LCHR
        ldx #LCOL
        jsr drawcell
        lda #SNDLIFE
        jmp sound
; grenades
acgren  ldy #3
        lda (p2),y
        jsr setconsumed
        jsr clrcac
        lda grenn
        clc
        adc #GADD
        cmp #99
        bcc +
        lda #99
+       sta grenn
        lda #1
        sta hdirty
        lda #ECHR
        ldx #ECOL
        jsr drawcell
        lda #SNDLIFE
        jmp sound
; ammunition
acammo  ldy #3
        lda (p2),y
        jsr setconsumed
        jsr clrcac
        lda ammo
        clc
        adc #AADD
        cmp #99
        bcc +
        lda #99
+       sta ammo
        lda #1
        sta hdirty
        lda #ECHR
        ldx #ECOL
        jsr drawcell
        lda #SNDLIFE
        jmp sound
!ifdef OBJECTS
; a station: fills up what is missing (t3: its flags)
acstat  ldy #5
        lda (p2),y
        sta t3
        and #4
        beq +
        ldy #3                  ; used already?
        lda (p2),y
        jsr isconsumed
        beq +
        rts
+       lda #0
        sta t2
        lda t3
        and #16
        beq +
        lda energy
        cmp #EMAX
        bcs +
        lda #EMAX
        sta energy
        inc t2
+
!ifdef GRENADES
        lda t3
        and #32
        beq +
        lda grenn
        cmp #GFULL
        bcs +
        lda #GFULL
        sta grenn
        inc t2
+
!endif
!ifdef AMMO
        lda t3
        and #64
        beq +
        lda ammo
        cmp #AFULL
        bcs +
        lda #AFULL
        sta ammo
        inc t2
+
!endif
        lda t2
        bne +
        rts                     ; nothing is missing
+       lda #1
        sta hdirty
        lda t3
        and #4
        beq +
        ldy #3
        lda (p2),y
        jsr setconsumed
        jsr redraw
+       lda #SNDENERGY
        jmp sound
!endif
; a key: colour in byte 4 (1..3)
ackey   ldy #3
        lda (p2),y
        jsr setconsumed
        jsr clrcac
        ldy #4
        lda (p2),y
        tax
        lda keybit,x
        ora keys
        sta keys
        lda #1
        sta hdirty
        lda #ECHR
        ldx #ECOL
        jsr drawcell
        lda #SNDLIFE
        jmp sound
keybit  !byte 0, 1, 2, 4
; a switch: its gates open (once)
acswitch
        ldy #3
        lda (p2),y
        jsr swtest
        beq +
        rts
+       ldy #3
        lda (p2),y
        jsr swset
        lda #SNDDOOR
        jsr sound
        jmp redraw
; switch a (1..16): z clear when touched
swtest  sec
        sbc #1
        and #15
        tay
        lda bits,y
        cpy #8
        bcs +
        and swon
        rts
+       and swon+1
        rts
swset   sec
        sbc #1
        and #15
        tay
        lda bits,y
        cpy #8
        bcs +
        ora swon
        sta swon
        rts
+       ora swon+1
        sta swon+1
        rts
; a save point: here after losing a life
accheck lda #1
        sta rcp
        lda secn
        sta rsec
        lda px
        sta rpxl
        lda px+1
        sta rpxh
        lda py
        sta rpy
        lda #SNDSTORY
        jmp sound
clrcac
        lda p0
        clc
        adc #<cac
        sta p1
        lda p0+1
        adc #>cac
        sta p1+1
        ldy #0
        tya
        sta (p1),y
        rts

; story point a reached? (only right after the one before)
storypt sta t0
        sec
        sbc #1
        cmp story
        beq +
        bcs hint                ; not yet
        lda #0                  ; already done: show the dialog again
        sta dlgq
        lda t0
        jmp dlgopen
; not its turn: what to do first (the text of the next story point; not again while he stays there)
hint
!ifdef HINTS
        ldx hintc
        lda #20
        sta hintc
        cpx #0
        bne +++
        ldx story
        lda htlo,x
        sta dlgp
        lda hthi,x
        sta dlgp+1
        ora dlgp
        beq +++
        lda #0
        sta dlgq
        jmp dlgshow
!endif
+++     rts
+       ldx t0
        lda stq-1,x             ; a question: counts only with "yes"
        beq +
        lda #1
        sta dlgq
        lda #0
        sta dlgch
        lda t0
        sta dlgpend
        jmp dlgopen
+       lda #0
        sta dlgq
        lda t0
        pha
        jsr stcount
        pla
        jmp dlgopen
; story point a counts: doors open
stcount sta story
        lda #1
        sta hdirty
        lda #SNDSTORY
        jsr sound
        jmp redraw              ; doors that open now

; the section again (doors, pickups), the player keeps his place
redraw
        jsr drawsec
        jmp drawhud

loselife
        lda #1
        sta hdirty
        dec lives
        bne +
        lda #1
        sta gstate
        rts
+       lda #EMAX
        sta energy
        lda #100
        sta invul
!ifdef BACKROOM
        lda rrok                ; the place where he came into the room
        beq +
        lda rroom
        sta secn
        lda rrx
        sta px
        lda rrx+1
        sta px+1
        lda rry
        sta py
        jsr preset
        jmp enter
+
!endif
        lda rcp
        beq +
        lda rsec
        sta secn
        lda rpxl
        sta px
        lda rpxh
        sta px+1
        lda rpy
        sta py
        jsr preset
        jmp enter
+       ldx rstart
        jmp gostart

; shot of type a (6 player, 7 enemy) in slot x from object cur in direction y
shoot   sta otyp,x
        sty t0
        lda #1
        sta oact,x
        lda #0
        sta oanim,x
        sta ophase,x
        sta odir,x
        ldy cur                 ; centre of the shooter - centre offset of the shot
        lda otyp,y
        tay
        lda tcxo,y
        sta t1
        lda tcyo,y
        sta t2
        ldy otyp,x
        lda t1
        sec
        sbc tcxo,y
        sta t1                  ; (signed)
        lda t2
        sec
        sbc tcyo,y
        sta t2
        ldy cur
        lda oxl,y
        clc
        adc t1
        sta oxl,x
        lda t1
        bmi +
        lda oxh,y
        adc #0
        jmp ++
+       lda oxh,y
        adc #$ff
++      sta oxh,x
        lda oy,y
        clc
        adc t2
        sta oy,x
        ldy t0
        lda otyp,x
        cmp #6
        bne +
        lda sdx,y
        sta odx,x
        lda sdy,y
        sta ody,x
        lda #SNDSHOT
        jmp sound
+       lda edx,y
        sta odx,x
        lda edy,y
        sta ody,x
        rts

; ---- the enemies ---------------------------------------------------------------
enemies lda #1
        sta cur
enl     ldx cur
        lda oact,x
        bne +
        jmp ennext
+       lda #0
        sta mdx
        sta mdy
        lda oai,x
        cmp #AISTORY
        bne +
        lda #DSTAND
        sta odir,x
        lda #0
        sta ophase,x
        jmp ennext
+       cmp #AIWALK
        bcc +
        jmp egnd
+       cmp #AICHASE
        beq enchase
        cmp #AIFLEE
        beq enflee
        cmp #AIWAIT
        beq enwait
        cmp #AIPATROLH
        bcc +
        jmp enpatrol
+
        ; walk at random
enrand  lda otim,x
        bne +
        jsr newdir
+       dec otim,x
        jmp enwalk
enwait  lda otim,x
        bne ++
        lda ost,x               ; walk ↔ wait
        eor #1
        sta ost,x
        beq +
        jsr rand
        and #63
        clc
        adc #30
        sta otim,x
        jmp ++
+       jsr newdir
++      dec otim,x
        lda ost,x
        beq enwalk
        lda #DSTAND
        sta odir,x
        lda #0
        sta ophase,x
        jmp enshoot
enchase jsr towards
        jmp enmove
enflee  jsr towards
        lda #0
        sec
        sbc mdx
        sta mdx
        lda #0
        sec
        sbc mdy
        sta mdy
        jmp enmove
enwalk  ldy odir,x
        cpy #DSTAND
        bcs enmove
        lda dxt,y
        sta mdx
        lda dyt,y
        sta mdy
enmove  ldx cur                 ; direction of the sprite, speed
        lda mdx
        clc
        adc #1
        sta t0
        lda mdy
        clc
        adc #1
        asl
        adc mdy
        adc #1
        clc
        adc t0
        tay
        lda dirof,y
        sta odir,x
        cmp #DSTAND
        bne +
        lda #0
        sta ophase,x
        jmp enshoot
+       lda ospd,x
        jsr angrysp
        clc
        adc oacc,x              ; quarter pixels: whole pixels this frame, the rest later
        tay
        and #3
        sta oacc,x
        tya
        lsr
        lsr
        sta t0
        beq enan                ; slower than 1 pixel: no step in this frame
        jsr mulsp
        jsr trymove
        ldx cur
        lda moved
        beq +
        sta emoved
        bne enan
+       lda #0                  ; blocked: new direction next time
        sta otim,x
enan    ldx cur
        inc oanim,x
        lda oanim,x
        lsr
        lsr
        lsr
        and #3
        sta ophase,x
enshoot ldx cur
        ldy otyp,x
        lda tshoot,y
        bne +
        jmp ennext
+
        jsr angry
        lda #4                  ; chance per frame: 4/256, angry boss 12/256
        bcc +
        lda #12
+       sta t3
        jsr rand
        cmp t3
        bcc +
        jmp ennext
+
        jsr towards             ; the direction to the player
        lda mdx
        clc
        adc #1
        sta t0
        lda mdy
        clc
        adc #1
        asl
        adc mdy
        adc #1
        clc
        adc t0
        tay
        lda dirof,y
        sta t3                  ; (DSTAND: on top of the player)
        ldx cur
        ldy otyp,x
        lda tpat,y
        tay
        lda patn,y              ; shots of the pattern
        sta espn
        lda pato,y
        sta espi                ; index in patd
-       ldy espi
        lda patd,y
        bpl +                   ; relative to the direction to the player
        and #7                  ; absolute direction
        jmp ++
+       ldx t3
        cpx #DSTAND
        beq esnext
        clc
        adc t3
        and #7
++      sta t1
        ldx #10                 ; a free enemy shot?
--      lda oact,x
        beq +
        inx
        cpx #NSHT
        bne --
        jmp ennext
+       stx esps
        ldy t1
        lda #7
        jsr shoot
        ldx esps
        ldy cur
        lda otyp,y
        tay
        lda tdmg,y
        sta odmg,x
esnext  inc espi
        dec espn
        bne -
ennext  inc cur
        lda cur
        cmp #7
        beq +
        jmp enl
+       rts

; patrol: on one axis, turn when blocked (otim = 0 after a blocked step)
enpatrol
        lda otim,x
        bne +
        lda ost,x
        eor #1
        sta ost,x
        lda #255
        sta otim,x
+       lda oai,x
        cmp #AIPATROLV
        beq +
        lda ost,x               ; 0 left, 1 right
        tay
        lda ptrh,y
        sta odir,x
        jsr enfloor             ; at an edge: turn
        bcc ++
        ldx cur
        lda ost,x
        eor #1
        sta ost,x
        tay
        lda ptrh,y
        sta odir,x
++      ldx cur
        jmp enwalk
+       ldy ost,x               ; 0 up, 1 down
        lda ptrv,y
        sta odir,x
        jmp enwalk
; walks enemy cur on a floor that ends in front of him? (c set: yes)
enfloor ldx cur
        ldy otyp,x
        lda tcxo,y
        jsr enunder
        and #9
        beq +                   ; he flies: no edges
        ldx cur
        ldy otyp,x
        lda ost,x
        bne ++
        lda tbx0,y
        jmp +++
++      lda tbx1,y
+++     jsr enunder
        and #$89
        bne +
        sec
        rts
+       clc
        rts
; flags of the cell under him at x + a
enunder jsr addx
        ldx cur
        ldy otyp,x
        lda oy,x
        clc
        adc tby1,y
        adc #1
        sta py8
        jmp cellat
ptrh    !byte 6, 2
ptrv    !byte 0, 4
; the speed a of enemy cur, or that of an angry boss (x: cur)
angrysp pha
        jsr angry
        pla
        bcc +
        lda tangry,y
+       rts
; enemy cur a boss with half its hits (or less) left? (c set: yes)
angry   ldx cur
        ldy otyp,x
        lda tboss,y
        beq +
        lda ohp,x
        asl
        cmp thits,y
        beq ++
        bcc ++
+       clc
        rts
++      sec
        rts
; shot patterns: number of shots, first entry; entries: direction relative to the player,
; or absolute (bit 7)
patn    !byte 1, 3, 4, 4
pato    !byte 0, 1, 4, 8
patd    !byte 0
        !byte 0, 1, 7
        !byte $80, $82, $84, $86
        !byte $81, $83, $85, $87

; mdx / mdy = -1, 0, 1 times the speed in t0
mulsp   lda mdx
        beq +
        bmi ++
        lda t0
        jmp +
++      lda #0
        sec
        sbc t0
+       sta mdx
        lda mdy
        beq +
        bmi ++
        lda t0
        jmp +
++      lda #0
        sec
        sbc t0
+       sta mdy
        rts

; mdx / mdy = direction from enemy cur to the player (-1, 0, 1)
towards ldx cur
        lda #0
        sta mdx
        sta mdy
        lda ocx
        sec
        sbc ocx,x
        beq ++
        bcc +
        cmp #2
        bcc ++
        lda #1
        sta mdx
        jmp ++
+       cmp #$fe
        bcs ++
        lda #$ff
        sta mdx
++      lda ocy
        sec
        sbc ocy,x
        beq ++
        bcc +
        cmp #2
        bcc ++
        lda #1
        sta mdy
        rts
+       cmp #$fe
        bcs ++
        lda #$ff
        sta mdy
++      rts

; a random direction for 30..93 frames
newdir  jsr rand
        and #7
        sta odir,x
        jsr rand
        and #63
        clc
        adc #30
        sta otim,x
        rts

rand    lda rnd
        asl
        rol rnd+1
        bcc +
        eor #$2d
+       sta rnd
        eor rnd+1
        rts

; ---- shots ---------------------------------------------------------------------
shots   ldx #7
shl     lda oact,x
        bne +
        jmp shnext
+       stx cur
!ifdef GRENADES
        lda otyp,x
        cmp #8
        bcc +
        jsr gstep
        ldx cur
        jmp shnext
+
!endif
        lda odx,x               ; x += dx
        clc
        adc oxl,x
        sta oxl,x
        lda odx,x
        bmi +
        lda oxh,x
        adc #0
        jmp ++
+       lda oxh,x
        adc #$ff
++      sta oxh,x
        lda oy,x
        clc
        adc ody,x
        sta oy,x
        inc oanim,x
        lda oanim,x
        lsr
        lsr
        and #3
        sta ophase,x
        ldy otyp,x              ; the centre hits a wall or leaves the field?
        lda tcxo,y
        jsr addx
        ldx cur
        ldy otyp,x
        lda oy,x
        clc
        adc tcyo,y
        sta py8
        jsr cellat
        ldx cur
        and #$85
        beq shnext
        lda #0
        sta oact,x
shnext  inx
        cpx #NSHT
        bne shl
        rts

; ---- collisions ----------------------------------------------------------------
; centres of all objects
centres lda px                  ; the player: the middle of his body
        sta t0
        lda px+1
        bpl +
        lda #0
        sta t0
+       lsr
        ror t0
        lda t0
        sta ocx
        lda py
        sec
        sbc thh
        sta ocy
        ldx #1
-       lda oact,x
        beq +
        ldy otyp,x
        lda oxl,x
        clc
        adc tcxo,y
        sta t0
        lda oxh,x
        adc #0
        lsr
        ror t0
        lda t0
        sta ocx,x
        lda oy,x
        clc
        adc tcyo,y
        sta ocy,x
+       inx
        cpx #NOBJ
        bne -
        rts

; objects x and y overlap? (c set: yes)
overlap stx t0
        sty t1
        lda otyp,x
        tax
        lda otyp,y
        tay
        lda thw,x
        clc
        adc thw,y
        sta t2
        lda thh,x
        clc
        adc thh,y
        sta t3
        ldx t0
        ldy t1
        lda ocx,x
        sec
        sbc ocx,y
        bcs +
        eor #$ff
        adc #1
+       cmp t2
        bcs ovno
        lda ocy,x
        sec
        sbc ocy,y
        bcs +
        eor #$ff
        adc #1
+       cmp t3
        bcs ovno
        ldx t0
        ldy t1
        sec
        rts
ovno    ldx t0
        ldy t1
        clc
        rts

collide jsr centres
        lda dead
        beq +
        rts
+
        lda #0
        sta t3
        ; the player and the enemies
        ldy #1
cpl     lda oact,y
        beq cpn
        ldx #0
        jsr overlap
        bcc cpn
        lda oai,y
        cmp #AISTORY
        bne cphit
        lda #1
        sta t3
        cpy touch               ; a story figure: dialog once per touch
        beq cpn
        sty touch
        lda ostory,y
        beq cpn
        jsr storypt
        rts
cphit   ldx otyp,y
        lda tdmg,x
        jsr hurt
cpn     iny
        cpy #7
        bne cpl
        lda t3
        bne +
        lda #0
        sta touch
+       ; enemy shots and the player
        ldy #10
-       lda oact,y
        beq +
        ldx #0
        jsr overlap
        bcc +
        lda #0
        sta oact,y
        lda odmg,y
        jsr hurt
+       iny
        cpy #NSHT
        bne -
        ; the player's shots and the enemies
        ldy #7
csl     lda oact,y
        beq csn
        lda otyp,y
        cmp #9                  ; (an explosion has hit already)
        beq csn
        ldx #1
-       lda oact,x
        beq +
        lda oai,x
        cmp #AISTORY
        bne ++
        lda emort,x
        bpl +
++      jsr overlap
        bcc +
!ifdef GRENADES
        lda otyp,y
        cmp #8
        bne ++
        sty cur
        tya
        pha
        jsr gboom
        pla
        tay
        jmp csn
++
!endif
        lda #0
        sta oact,y
        lda #1
        jsr enhit
        jmp csn
+       inx
        cpx #7
        bne -
csn     iny
        cpy #10
        beq +
        jmp csl
+
        rts

; the player loses a energy (unless just hurt)
hurt    sta t0
        tya
        pha
        jsr hurt2
        pla
        tay
        rts
hurt2   ldx invul
        bne ++
        ldx #GOD                ; the test without damage
        bne ++
        ldx dead
        bne ++
        lda t0
        pha
        pla
        lda #50
        sta invul
        lda #1
        sta hdirty
        lda energy
        sec
        sbc t0
        beq +
        bcc +
        sta energy
        lda #SNDPHIT
        jmp sound
+       lda #0
        sta energy
        jmp die
++      rts

addscore
        tax
        sed
        clc
        lda score+2
        adc tpl,x
        sta score+2
        lda score+1
        adc tph,x
        sta score+1
        lda score
        adc #0
        sta score
        cld
        lda #1
        sta hdirty
        rts

; ---- the HUD -------------------------------------------------------------------
drawhud ldx #0
-       lda hudc,x
        sta t0
        lda hudk,x
        sta t1
        lda hudal,x
        sta p1
        lda hudah,x
        sta p1+1
        ldy #0
        lda t0
        sta (p1),y
        lda p1+1
        clc
        adc #>($d800-SCR)
        sta p1+1
        lda t1
        sta (p1),y
        inx
        cpx #HUDCELLS
        bne -
        lda #1
        sta hfull
        jsr hud
        lda #0
        sta hfull
        rts

; two digits of a (0..99) at (p1)
dec2    ldx #0
-       cmp #10
        bcc +
        sbc #10
        inx
        bne -
+       pha
        txa
        clc
        adc #DIG0
        ldy #0
        sta (p1),y
        pla
        clc
        adc #DIG0
        iny
        sta (p1),y
        rts

; a BCD byte at (p1),y
bcd2    pha
        lsr
        lsr
        lsr
        lsr
        clc
        adc #DIG0
        sta (p1),y
        iny
        pla
        and #15
        clc
        adc #DIG0
        sta (p1),y
        iny
        rts

; ---- dialogs -------------------------------------------------------------------
; dialog of story point a
dlgopen
        tax
        dex
        lda stlo,x
        sta dlgp
        lda sthi,x
        sta dlgp+1
        ora dlgp
        bne dlgshow
        rts
dlgshow lda #1
        sta dlg
        lda #1
        sta dlgfire
        lda #$0f                ; directions held now do not choose
        sta dlgold
        jmp dlgpage

; fire (newly pressed): next page or close; a question: left / right choose
dlgstep lda joy                 ; directions pressed in this frame
        eor dlgold
        and joy
        sta dlgnew
        lda joy
        sta dlgold
        lda dlglast
        beq dlgfn
        lda dlgq
        beq dlgfn
        lda dlgnew
        and #4
        beq +
        lda #0
        sta dlgch
        jsr dlgshowch
+       lda dlgnew
        and #8
        beq dlgfn
        lda #1
        sta dlgch
        jsr dlgshowch
dlgfn   lda joy
        and #$10
        beq +
        lda dlgfire
        bne ++
        lda #1
        sta dlgfire
        lda dlglast
        bne dlgclose
        lda #SNDDIALOG
        jsr sound
        jmp dlgpage
+       lda #0
        sta dlgfire
++      rts
dlgclose
        lda #0
        sta dlg
        lda #1                  ; what he touches now does not trigger once more
        sta atfirst
        jsr drawsec
        jsr drawhud
        lda dlgq
        beq +
        lda #0
        sta dlgq
        lda dlgch
        bne +
        lda dlgpend             ; "yes": the story point counts
        jmp stcount
+       rts

; the answers of a question in the last line of the box: > YES   NO
dlgshowch
        lda scrl+BOXR0+BOXH-2
        clc
        adc #ANSX
        sta p1
        lda scrh+BOXR0+BOXH-2
        adc scradd
        sta p1+1
        ldy #ANSW-1
-       lda dlgans,y
        sta (p1),y
        dey
        bpl -
        ldy #0                  ; the marker
        lda dlgch
        beq +
        ldy #ANSNO
+       lda #ANSMARK
        sta (p1),y
        rts

; the box with its frame (dlgfr: runs of count, character, colour) and the lines of the next page
dlgpage lda #<dlgfr
        sta lzsrc
        lda #>dlgfr
        sta lzsrc+1
        ldx #0
dprow
!ifdef DLGSPLIT
        lda scrl+BOXR0,x        ; these lines show the C64 letters: empty beside the box
        sta p1
        lda scrh+BOXR0,x
        clc
        adc scradd
        sta p1+1
        ldy #39
        lda #$20
-       sta (p1),y
        dey
        bpl -
!endif
        lda scrl+BOXR0,x
        clc
        adc #BOXX
        sta p1
        sta p2
        lda scrh+BOXR0,x
        adc #0
        pha
        clc
        adc scradd
        sta p1+1
        pla
        clc
        adc #>($d800-SCR)
        sta p2+1
        ldy #0
dprun   sty t4
        ldy #2
        lda (lzsrc),y
        sta t1
        dey
        lda (lzsrc),y
        sta t0
        dey
        lda (lzsrc),y
        sta t3
        lda lzsrc
        clc
        adc #3
        sta lzsrc
        bcc +
        inc lzsrc+1
+       ldy t4
-       lda t0
        sta (p1),y
        lda t1
        sta (p2),y
        iny
        dec t3
        bne -
        cpy #BOXW
        bne dprun
        inx
        cpx #BOXH
        bne dprow
        lda #1                  ; the lines
        sta t2
dpline  ldy #0
        lda (dlgp),y
        cmp #$ff
        beq dpend
        cmp #$fe
        beq dplast
        sta t0
        jsr incdp
        ldx t2
        lda scrl+BOXR0,x
        clc
        adc #BOXX+2
        sta p1
        lda scrh+BOXR0,x
        adc scradd
        sta p1+1
        ldy #0
-       cpy t0
        beq +
        lda (dlgp),y
        sta (p1),y
        iny
        bne -
+       lda dlgp
        clc
        adc t0
        sta dlgp
        bcc +
        inc dlgp+1
+       inc t2
        jmp dpline
dpend   jsr incdp
        ldy #0                  ; another page follows unless the end comes now
        lda (dlgp),y
        cmp #$fe
        beq dplast
        lda #0
        sta dlglast
        rts
dplast  lda #1
        sta dlglast
        lda dlgq
        beq +
        jmp dlgshowch
+       rts
incdp   inc dlgp
        bne +
        inc dlgp+1
+       rts

; ---- sprite list and raster events -----------------------------------------------
sprites lda evbase
        eor #32
        sta wb
        beq +
        lda #24
+       sta sb
        lda #0
        sta nvis
        lda dlg                 ; no sprites over a dialog
        beq +
        jmp spsort
+
        ldx #0
spc     lda oact,x
        beq spn2
        cpx #0                  ; the player blinks while hurt
        beq +
        cpx #15
        bne ++
+       lda dead
!ifdef PAIRS
        bne ++                  ; (his fall has pictures of its own)
!else
        bne +
!endif
        lda invul
+       and #4
        bne spn2
++      lda #0
        sta spart
spcp    lda oy,x
        ldy spart               ; the other sprites of a big figure: above the first?
        beq +
        ldy otyp,x
        lda tp2,y
        asl
        asl
        ora spart
        tay
        lda oy,x
        sec
        sbc partup,y
+       clc
        adc #SPYB
        bcs spn1                ; below the picture
        cmp #SPBOT
        bcs spn1
!ifdef HUDTOP
        cmp #SPTOP-20
        bcc spn1
!endif
        ldy nvis
        cpy #24
        bcs spsort
        sta vy,y
        lda spart               ; object, bits 6 and 7: which of its sprites
        lsr
        ror
        ror
        sta t0
        txa
        ora t0
        sta vo,y
        inc nvis
spn1    cpx #0
        beq spn2
        cpx #7
        bcs spn2
        ldy otyp,x
        lda tp2,y
        beq spn2
        tay
        lda spart
        cmp partn,y
        bcs spn2
        inc spart
        bne spcp
spn2    inx
        cpx #NOBJ
        beq spsort
        jmp spc
spsort  ldx #1                  ; insertion sort by y
--      cpx nvis
        bcs spout
        lda vy,x
        cmp vy-1,x              ; in order already
        bcs spsnx
        sta t0
        lda vo,x
        sta t1
        txa
        tay
-       lda vo-1,y
        sta vo,y
        lda vy-1,y
        sta vy,y
        dey
        beq +
        lda vy-1,y
        cmp t0
        beq +
        bcs -
+       lda t0
        sta vy,y
        lda t1
        sta vo,y
spsnx   inx
        jmp --

spout   ldx #0                  ; the shadow
--      cpx nvis
        bne +
        jmp spev
+
        stx k
        txa
        clc
        adc sb
        tay                     ; y: place in the shadow
        lda vy,x
        sta spry,y
        txa
        and #7
        sta shh,y
        lda vo,x
        and #$c0
        asl
        rol
        rol
        sta spart
        lda vo,x
        and #$3f
        tax                     ; x: object
        sty t3
        lda pspr0               ; the player: his pose
        cpx #0
        beq sphave
        lda pspr1
        cpx #15
        beq sphave
        lda otyp,x              ; the sprite: frame table of the type + 4 * dir + phase
        tay
        lda spart
        bne +
        lda tfl,y
        sta p0
        lda tfh,y
        jmp ++
+       cmp #2
        bcs +
        lda tf2l,y
        sta p0
        lda tf2h,y
        jmp ++
+       bne +
        lda tf3l,y
        sta p0
        lda tf3h,y
        jmp ++
+       lda tf4l,y
        sta p0
        lda tf4h,y
++      sta p0+1
        lda odir,x
        asl
        asl
        clc
        adc ophase,x
        tay
        lda (p0),y
sphave  ldy t3
        sta shp,y
        sec
        sbc #PTR0
        stx t2
        tax
        lda spcol,x
        sta shc,y
        lda spmc,x
        sta t0
        ldx t2
        lda oxl,x               ; x on the screen
        clc
        adc #<SPX0
        sta sprx,y
        lda oxh,x
        adc #>SPX0
        sta t1
        lda spart               ; the other sprites of a big figure: beside the first?
        beq +
        ldy otyp,x
        lda tp2,y
        asl
        asl
        ora spart
        tay
        lda partrt,y
        ldy t3
        clc
        adc sprx,y
        sta sprx,y
        bcc +
        inc t1
+       ldx k
        lda shh,y
        tax
        lda t1
        and #1
        beq +
        lda bits,x
+       sta shxh,y
        lda t0
        beq +
        lda bits,x
+       sta shm,y
        ldx k
        inx
        jmp --
spev    lda nvis                ; the events: fixed splits, then the sprites 8..
        ldx sb
        beq +
        sta shn+1
        jmp ++
+       sta shn
++      ldx wb
        lda #0
        sta nev
SPLITS
!ifdef DLGSPLIT
        lda dlg
        beq +
        lda #BOXLINE0
        ldy #D18SYS
        jsr addev
        lda #BOXLINE1
        ldy #D18DEND
        jsr addev
+
!endif
        ldx #8
--      cpx nvis
        bcs spevs
        stx k
        txa
        clc
        adc sb
        tay                     ; y: place in the shadow
        lda spry-8,y             ; the last line of the sprite 8 places before (the write
        clc                     ; lands ~2 lines after the interrupt)
        adc #20
        bcs ++
        sta t0
        adc #2
        bcs ++
        cmp spry,y
        beq +
        bcs ++                  ; too close: this one is not shown
+       lda t0
        cmp #SPLAST
        bcs ++
        pha
        lda nev
        clc
        adc wb
        tax
        pla
        sta evline,x
        lda #1
        sta evtype,x
        tya
        sta evarg,x
        inc nev
++      ldx k
        inx
        jmp --
spevs   ldx #1                  ; sort the events by line
--      cpx nev
        bcs spend
        stx k
        txa
        clc
        adc wb
        tax
        lda evline,x
        sta t0
        lda evtype,x
        sta t1
        lda evarg,x
        sta t2
-       cpx wb
        beq +
        lda evline-1,x
        cmp t0
        bcc +
        beq +
        sta evline,x
        lda evtype-1,x
        sta evtype,x
        lda evarg-1,x
        sta evarg,x
        dex
        jmp -
+       lda t0
        sta evline,x
        lda t1
        sta evtype,x
        lda t2
        sta evarg,x
        ldx k
        inx
        jmp --
spend   lda nev                 ; last: the end of the frame
        clc
        adc wb
        tax
        lda #FEND
        sta evline,x
        lda #2
        sta evtype,x
        lda #1
        sta ready
        rts

; an event: line a, charset y
addev   pha
        lda nev
        clc
        adc wb
        tax
        pla
        sta evline,x
        lda #0
        sta evtype,x
        tya
        sta evarg,x
        inc nev
        rts

; ---- raster interrupt ----------------------------------------------------------
irq     pha
        txa
        pha
        tya
        pha
        lda #$ff
        sta $d019
        lda mode
        bne irqgame
        jsr frame0
        lda #251
        sta $d012
        jmp irqx
irqgame
irqev   ldx evi
        lda evtype,x
        beq evcs
        cmp #1
        beq evspr
        jsr frame1              ; end of the frame
        jmp irqx
evcs
!ifdef HUDBOT
        lda evline,x            ; (the dialog box also changes the characters)
        cmp #SPBOT-1
        beq +
        lda evarg,x
        sta $d018
        jmp evnext
+
!endif
        lda evarg,x
!ifdef HUDBOT
        pha                     ; the figures end at the HUD: under the left border
        lda #0
        sta $d010
        sta $d000
        sta $d002
        sta $d004
        sta $d006
        sta $d008
        sta $d00a
        sta $d00c
        sta $d00e
        ldx #7                  ; to the end of the line
-       dex
        bne -
        pla
!endif
        sta $d018
!ifdef HUDTOP
        lda #1                  ; figures that began behind the HUD show from here on
        jsr hidetop
!endif
        jmp evnext
!ifdef HUDTOP
; the first 8 sprites that start above the field: a = 1 show, 0 hide them
hidetop sta i2
        lda evbase
        beq +
        lda #24
+       tay
        ldx #0
-       cpx i1
        beq +
        cpx #8
        beq +
        lda spry,y
        cmp #SPTOP
        bcs ++
        txa
        pha
        lda i2
        beq hthide
        jsr hwspr
        jmp htnext
hthide  lda $d010
        and nbits,x
        sta $d010
        txa
        asl
        tax
        lda #0
        sta $d000,x
htnext  pla
        tax
++      iny
        inx
        jmp -
+       rts
!endif
evspr   ldy evarg,x
        jsr hwspr
evnext  inc evi
        ldx evi
        lda $d012               ; the next one now already?
        clc
        adc #1
        cmp evline,x
        bcs irqev
        lda evline,x
        sta $d012
irqx    pla
        tay
        pla
        tax
        pla
        rti

; sprite from shadow y into its hardware sprite
hwspr   ldx shh,y
        lda shp,y
        sta SCR+$3f8,x
        lda shc,y
        sta $d027,x
        lda $d010
        and nbits,x
        ora shxh,y
        sta $d010
        lda $d01c
        and nbits,x
        ora shm,y
        sta $d01c
        txa
        asl
        tax
        lda sprx,y
        sta $d000,x
        lda spry,y
        sta $d001,x
        rts

frame0  inc fflag
        jsr musplay
        jmp sfxplay

; end of a game frame: the next list, the first 8 sprites, music
frame1  inc fflag
        lda ready
        beq +
        lda evbase
        eor #32
        sta evbase
        lda #0
        sta ready
        lda showr
        beq +
        lda #0
        sta showr
        lda $d011
        and #$7f
        ora #$10
        sta $d011
+
        lda #D18TOP
        sta $d018
        lda #D16MAP
        sta $d016
        lda evbase
        beq +
        lda #24
+       sta i0
        lda shn
        ldx i0
        beq +
        lda shn+1
+       sta i1
        tax
        cpx #9
        bcc +
        ldx #8
+       lda enmask,x
        sta $d015
        ldx #0
-       cpx i1
        beq +
        cpx #8
        beq +
        stx i2
        txa
        clc
        adc i0
        tay
        jsr hwspr
        ldx i2
        inx
        jmp -
+
!ifdef HUDTOP
        lda #0
        jsr hidetop
!endif
        ldx evbase
        stx evi
        lda evline,x
        sta $d012
        jsr musplay
        jmp sfxplay
enmask  !byte 0, 1, 3, 7, 15, 31, 63, 127, 255
`
