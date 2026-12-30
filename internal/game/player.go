package game

// playerVars, playerCode: the player of a jump and run – run, jump, climb, duck, crawl, aim and shoot, fall, change
// rooms (ACME syntax, part of the engine). The generator writes the constants and the tables.
//
// px: middle of the figure (pixels in the field), py: the line below his feet + 32.
// Cell flags: FWALL (1 wall, 4 locked door), FDEAD (2), FTHRU (8: carries, open from below),
// FLAD (16: ladder).
const playerVars = `
FWALL   = 5
FDEAD   = 2
FTHRU   = 8
FLAD    = 16
FSUP    = 13
; ---- zero page of the player ----
t4      = $53
t5      = $54
t6      = $55
pjold   = $56           ; joystick of the last frame
joyp    = $57           ; newly pressed
jhold   = $58           ; the jump control is held
jbuf    = $59           ; frames the jump press is remembered
pxf     = $5a           ; middle x (fraction, 2 bytes, signed)
px      = $5b
pyf     = $5d           ; line below the feet + 32
py      = $5e
vxl     = $5f           ; speed in 1/256 pixels
vxh     = $60
vyl     = $61
vyh     = $62
pst     = $63           ; 0 on the ground, 1 in the air, 2 on a ladder
low     = $64           ; 1: ducked
ph      = $65           ; height now
pside   = $66           ; 0 looks right, 1 left
coy     = $67           ; frames a jump still works after an edge
jumping = $68           ; 1: rising by a jump (letting go makes it shorter)
aim     = $69           ; 0 up, 1 up + side, 2 side, 3 down + side, 4 down
paiming = $6a
aimt    = $6b           ; frames the gun is still shown
stepw   = $6c           ; way since the last step
step    = $6d           ; 0 .. 119
poy     = $6e
vtl     = $6f           ; wanted speed
vth     = $70
dead    = $71           ; frames until the life is lost
fallh   = $72           ; pixels fallen since the highest point
lcol    = $73           ; the ladder he is on: a column, its middle x (2 bytes)
lcx     = $74
lock    = $76           ; no catching of a ladder: 1 jumped in front of it, 2 jumped off it
sup     = $77           ; what carried him before this step
spxf    = $78           ; his place before this step (3 bytes)
spx     = $79
lfar    = $7b
lkcol   = $7c
; ---- buffers of the player ----
rtop    = $b720         ; flags of the rows above and below the room
rbot    = $b760
newroom = $bf80         ; 1: the next landing is the place to come back to
rrok    = $bf81         ; the place to come back to is set: room, x (2 bytes), y
rroom   = $bf82
rrx     = $bf83
rry     = $bf85
atfirst = $bf86         ; 1: the first frame in a room
acid    = $bf87
atn     = $bf95         ; starts, goals, story and save points touched in the last frame
atouch  = $bf96         ; (6)
acn     = $bf9c         ; … in this frame
acnow   = $bf9d         ; (6)
entered = $bf88         ; a room was shown
sr      = $bf89         ; the scan of the cells: row, last row, columns, column
srt     = $bf8a
sc0     = $bf8b
sc1     = $bf8c
sc      = $bf8d
pspr0   = $bf8e         ; sprites of the figure: whole or legs, upper body
pspr1   = $bf8f
lkc     = $bf90
pmr     = $bf48         ; figures of two sprites: 1 mirrored; the picture in the free places, which of them; picture
mirc    = $bf49
mirb    = $bf4a
pfi     = $bf4b
xmin    = $bf91
xmax    = $bf93
`

// playerCode: the routines (behind the engine; the variables above must come first).
const playerCode = `
; ---- the player: cells -----------------------------------------------------------
; column (0 .. FW-1) of px + signed a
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
        cmp #FW
        bcc +
        lda #FW-1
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

; or of the flags of row x (0 = row -4), columns t5 .. t6
rowor   lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        ldy t5
        lda #0
-       ora (p0),y
        cpy t6
        beq +
        iny
        bne -
+       rts

; flags of the cell in the middle of the player at line a (+ 32)
midcell lsr
        lsr
        lsr
        tax
        lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        lda #0
        jsr colat
        tay
        lda (p0),y
        rts

; flags of the ladder's column at line a (+ 32)
ladcell lsr
        lsr
        lsr
        tax
        lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        ldy lcol
        lda (p0),y
        and #FLAD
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
        and #FLAD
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
        and #FLAD
        rts
; a ladder at the middle of the player at line a?
onlad   sta t3
        jsr midcell
        and #FLAD
        bne lfound
        rts
lfound  sty lcol
        dey                     ; the right half?
        bmi +
        lda (p0),y
        and #FLAD
        beq +
        lda lcol
        ldx #0
        beq lmid
+       iny
        iny
        cpy #FW
        bcs +
        lda (p0),y
        and #FLAD
        beq +
        tya
        ldx #0
        beq lmid
+       lda lcol                ; one character wide
        ldx #4
lmid    stx t2
        jsr cmul8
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
-       lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        ldy t2
        lda (p0),y
        and #FWALL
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
        lda py
        sec
        sbc #HSTAND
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
        and #FWALL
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
        and #FSUP+FLAD
        rts
+       lda #0
        rts

; ---- the player ------------------------------------------------------------------
player  lda dead                ; he lies there for a moment, then a life less
        beq +
        dec dead
        bne ++
        jmp loselife
++      jmp ppose
+       jsr jinput
        lda joy                 ; where he looks
        and #12
        beq pstate
        cmp #12
        beq pstate
        ldx #0
        and #4
        beq +
        inx
+       lda pst
        cmp #2
        beq pstate
        stx pside
pstate  jsr pmove
        lda dead
        ora dlg
        bne +
        jsr pscan               ; actions of the cells he touches
        lda gstate
        ora dlg
        bne +
        jsr paim
!ifdef GRENADES
        jsr pgren
!endif
+       jmp ppose

pmove   lda pst
        bne +
        jmp ground
+       cmp #1
        bne +
        jmp air
+       jmp climb

!ifdef OBJECTS
; down in front of an object: it does its work
useit   lda #1
        sta usehold
        lda usep
        sta p0
        lda usep+1
        sta p0+1
        lda #0
        sta hintc
        ldx usea
        dex
        txa
        jsr actptr
        ldy #2
        lda (p2),y
        jmp acdo
!endif

; the jump: pressed anew (remembered for 6 frames), held
jinput  lda pjold
        eor #$ff
        and joy
        sta joyp
        lda joy
        sta pjold
!ifdef OBJECTS
        and #2
        bne +
        sta usehold
+
!endif
!ifdef FIREJUMP
        lda joy
        and #16
        sta jhold
        lda joyp
        and #16
        beq nojump
!else
        lda joy                 ; up; with fire held up aims
        and #1
        sta jhold
        lda joy
        and #16
        bne nojump
        lda joyp
        and #1
        beq nojump
!endif
        lda #6
        sta jbuf
        rts
nojump  lda jbuf
        beq +
        dec jbuf
+       rts

setheight
        lda low
        beq +
        lda #HLOW
        jmp ++
+       lda #HSTAND
++      sta ph
        lsr                     ; half of it for the collisions
        sta thh
        rts

; ---- on the ground
ground
!ifdef OBJECTS
        lda usehold             ; used an object: down does nothing until he lets go
        beq +
        jmp gup
+       lda joyp
        and #2
        beq +
        lda usea
        beq +
        lda low
        ora paiming
        bne +
        jmp useit
+
!endif
        lda joy                 ; up alone in front of a ladder: climb
        and #$0f
        cmp #1
        bne gdown
        lda paiming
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
        lda paiming
        beq +
        lda joy
        and #12
        bne gwalk
+       lda #1
        sta low
        jsr setheight
        jmp gwalk
gup     lda low                 ; (not down)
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
        and #FSUP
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
        sta pst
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
        sec
        sbc #JVL
        sta vyl
        lda #0
        sbc #JVH
        sta vyh
        ldx #0                  ; (from a ladder: 2, else 1)
        stx fallh
        inx
        lda pst
        cmp #2
        bne +
        inx
+       stx lock
        lda #1
        sta pst
        sta jumping
        lda #SNDJUMP
        jmp sound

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

; ---- in the air
; a ladder in reach of his feet or hands: he holds on to it. Not with down held, and not at once
; after a jump from the ladder or in front of it (up alone always does).
catch   lda low
        bne ctx
        lda joy
        and #$0f
        cmp #1
        bne +
        lda paiming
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
        lda pst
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
        sta poy
        lda pyf
        clc
        adc vyl
        sta pyf
        lda py
        adc vyh
        sta py
        bit vyh                 ; (never over 255)
        bmi +
        cmp poy
        bcs +
        lda #255
        sta py
+       jsr bodycols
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
        and #FWALL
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
        cmp poy
        bcc afell
        sta t4
        lsr
        lsr
        lsr
        tax
        jsr rowor
        and #FSUP+FLAD
        beq afell
        and #FSUP
        bne aland
        lda #<(-REACH-1)        ; a ladder through a platform: carried beside it?
        jsr colat
        sta t5
        lda #REACH
        jsr colat
        sta t6
        jsr rowor
        and #FSUP
        bne aland
afell   lda py                  ; the way down
        sec
        sbc poy
        clc
        adc fallh
        bcc +
        lda #255
+       sta fallh
        jmp aend
aland   lda t4
        sta py
        sec
        sbc poy
        clc
        adc fallh
        bcc +
        lda #255
+       sta fallh
        lda vyh                 ; a sound after a longer fall
        cmp #2
        bcc +
        lda #SNDLAND
        jsr sound
+       lda #0
        sta pyf
        sta vyl
        sta vyh
        sta pst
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
landed
!ifdef FALLHURT
        lda fallh
        sec
        sbc #FALLPX
        bcc ldx0
        lsr                     ; FALLDMG, and an eighth of the full energy for every character more
        lsr
        lsr
        tax
        lda #FALLDMG
-       dex
        bmi +
        clc
        adc #FALLMORE
        bcc -
        lda #255
+       ldx #0
        stx fallh
        jmp hurt
!endif
!ifdef FALLDEAD
        lda fallh
        cmp #FALLPX
        bcc ldx0
        lda #0
        sta fallh
        jmp die
!endif
ldx0    lda #0
        sta fallh
        rts

; ---- on a ladder
grab    lda #2
        sta pst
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
        lda paiming             ; fire and a side: shoots from the ladder
        beq +
        lda joy
        and #12
        beq +
        jmp cdir
+       lda joy                 ; a side alone: off the ladder where something carries him
        and #$0f
        cmp #4
        beq coff
        cmp #8
        beq coff
        jmp cmove
coff    lda py                  ; the nearest row
        sta poy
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
        and #FSUP
        beq cstay
        lda #0
        sta pst
        sta fallh
        beq cdir
cstay   lda poy                ; nothing there: he stays on the ladder
        sta py
        rts
cdir    ldx #0
        lda joy
        and #4
        beq +
        inx
+       stx pside
cdone   rts
cmove   lda fflag               ; 1 and 2 pixels in turn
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
        and #FWALL
        beq +
        inc py
        rts
+       jsr ladhold
        bne cnext
        lda #0                  ; the top: he stands
        sta pst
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
        and #FWALL
        beq +
        lda #0
        sta pst
        rts
+       inc py
        jsr ladhold
        bne cnext
        lda #1                  ; the ladder ends
        sta pst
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

; ---- walking: the wanted speed, one step nearer to it, the walls
walk    lda #SPL
        sta vtl
        lda #SPH
        sta vth
        lda low
        beq +
        lda #CRAWL
        sta vtl
        lda #CRAWLH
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
        adc stepw
        cmp #STEPPX
        bcc +
        sbc #STEPPX
        inc step
        ldx step
        cpx #120
        bcc +
        ldx #0
        stx step
+       sta stepw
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
        jsr cmul8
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
        lda t2
        clc
        adc #1
        jsr cmul8
        lda t0
        clc
        adc #HALF
        sta px
        lda t1
        adc #0
        sta px+1
whit    lda t2
        sta lkcol
        jsr trylock             ; a locked door?
        lda #0
        sta vxl
        sta vxh
        sta pxf
wx      rts

; t0/t1 = a * 8
cmul8    sta t0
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
        and #FDEAD
        bne die
        cpx t4
        beq +
        dex
        jmp -
+       rts
die     lda #GOD
        beq +
        rts
+       lda dead
        bne +
        lda #45
        sta dead
        lda #SNDPDEAD
        jmp sound
+       rts

; the place to come back to
remember
        lda px
        sta rrx
        lda px+1
        sta rrx+1
        lda py
        sta rry
        lda secn
        sta rroom
        lda #0
        sta newroom
        lda #1
        sta rrok
        rts

; ---- the next room ---------------------------------------------------------------
; the room at side x (0 up, 1 right, 2 down, 3 left): c set: there is one, and the edge is open
nextroom
        ldy secn
        lda edgtab,y
        and bits,x
        bne nrno
        txa
        beq nrup
        cmp #1
        beq nrright
        cmp #2
        beq nrdown
        lda secx
        beq nrno
        dec secn
        sec
        rts
nrright lda secx
        cmp #NSX-1
        bcs nrno
        inc secn
        sec
        rts
nrup    lda secy
        beq nrno
        lda secn
        sec
        sbc #NSX
        sta secn
        sec
        rts
nrdown  lda secy
        cmp #NSY-1
        bcs nrno
        lda secn
        clc
        adc #NSX
        sta secn
        sec
        rts
nrno    clc
        rts

goroom  jsr enter
        lda #SNDSECTION
        jmp sound

sides   jsr xclamp
        lda px                  ; left of XLEFT? (signed)
        sec
        sbc #<XLEFT
        lda px+1
        sbc #>XLEFT
        bpl +
        ldx #3
        jsr nextroom
        bcc sdleft
        lda px
        clc
        adc #<XSHIFT
        sta px
        lda px+1
        adc #>XSHIFT
        sta px+1
        jmp goroom
+       lda px                  ; right of XRIGHT?
        sec
        sbc #<XRIGHT
        lda px+1
        sbc #>XRIGHT
        bmi sdedge
        ldx #1
        jsr nextroom
        bcc sdright
        lda px
        sec
        sbc #<XSHIFT
        sta px
        lda px+1
        sbc #>XSHIFT
        sta px+1
        jmp goroom
sdedge  rts
sdleft
sdright rts

; a closed side: the figure stops there (xmin, xmax from flagrows; signed)
xclamp  lda px
        sec
        sbc xmin
        lda px+1
        sbc xmin+1
        bpl +
        lda xmin
        sta px
        lda xmin+1
        jmp ++
+       lda xmax
        sec
        sbc px
        lda xmax+1
        sbc px+1
        bpl +++
        lda xmax
        sta px
        lda xmax+1
++      sta px+1
        lda #0
        sta pxf
        sta vxl
        sta vxh
+++     rts

; up: more than half of the figure is above the room; down: HYS lines more than half below it
updown  lda ph
        lsr
        clc
        adc #32
        cmp py
        bcc uddown
        beq uddown
        ldx #0
        jsr nextroom
        bcc udx1
        lda py
        clc
        adc #FHPX
        sta py
        lda pst                 ; jumping: enough swing to land beside the hole
        cmp #1
        bne +
        lda vyh
        cmp #$fc
        bcc +
        lda #$fc
        sta vyh
        lda #0
        sta vyl
        sta jumping
+       jmp goroom
udx1    rts
uddown  lda ph
        lsr
        clc
        adc #32+FHPX+HYS
        cmp py
        bcs udx1
        ldx #2
        jsr nextroom
        bcs +
        jmp die                 ; no room below: he fell out of the world
+       lda py
        sec
        sbc #FHPX
        sta py
        jsr goroom
        lda pst                  ; a platform in the rows he fell past while out of sight
        cmp #1
        bne udx
        jsr bodycols
        lda py
        lsr
        lsr
        lsr
        sta t4
        ldx #6                  ; from the third row on
-       cpx t4
        beq +
        bcs udx
+       jsr rowor
        and #FSUP
        bne +
        inx
        bne -
+       txa
        asl
        asl
        asl
        sta py
        lda #0
        sta pst
        sta pyf
        sta vyl
        sta vyh
        jmp landed
udx     rts

 
; ---- the start of the figure at a place (px, py are set)
preset  lda #0
        sta vxl
        sta vxh
        sta vyl
        sta vyh
        sta pxf
        sta pyf
        sta pst
        sta low
        sta jbuf
        sta jumping
        sta coy
        sta lock
        sta dead
        sta mirb
        sta fallh
        sta paiming
        sta aimt
        sta stepw
        sta step
        lda #$ff
        sta mirc
        lda joy
        sta pjold
        lda #2
        sta aim
        jmp setheight

; flags of the rows above and below the room: ladders go on; above: a wall without a room there,
; below: a floor when the edge is closed
flagrows
!ifdef BLOCKS
        jsr blall
!endif
!ifdef CANIM
        jsr calist
!endif
        lda #<(-100)            ; the sides: open, or closed
        sta xmin
        lda #>(-100)
        sta xmin+1
        lda #<(FWPX+100)
        sta xmax
        lda #>(FWPX+100)
        sta xmax+1
        ldy secn
        lda edgtab,y
        and #8
        bne +
        lda secx
        bne ++
+       lda #<XWALL0
        sta xmin
        lda #>XWALL0
        sta xmin+1
++      lda edgtab,y
        and #2
        bne +
        lda secx
        cmp #NSX-1
        bcc ++
+       lda #<XWALL1
        sta xmax
        lda #>XWALL1
        sta xmax+1
++      lda #0
        sta t0
        sta t1
        ldy secn
        lda edgtab,y
        and #1
        bne +
        lda secy
        bne ++
+       lda #1
        sta t0
++      lda edgtab,y
        and #4
        beq +
        lda #1
        sta t1
+       ldx #FW-1
-       lda cfl,x
        and #FLAD
        ora t0
        sta rtop,x
        lda cfl+(FH-1)*FW,x
        and #FLAD
        ora t1
        sta rbot,x
        dex
        bpl -
        rts

; ---- the cells he touches: actions
pscan   lda #0
        sta acn
        sta entered
        sta usea
        lda hintc
        beq +
        dec hintc
+
        jsr bodycols
        lda t5
        sta sc0
        lda t6
        sta sc1
        jsr bodyrows
        lda t3
        sta sr
        lda t4
        sta srt
psrow   ldx sr
        cpx #4
        bcc psend
        cpx #4+FH
        bcs psnext
        jsr psaddr
        ldy sc0
pscol   lda (p1),y
        bne pshit
pscol2  cpy sc1
        beq psnext
        iny
        bne pscol
psnext  lda sr
        cmp srt
        beq psend
        dec sr
        jmp psrow
pshit   sta t0
        sty sc
        tya
        clc
        adc rowl-4,x
        sta p0
        lda rowh-4,x
        adc #0
        sta p0+1
        lda t0
        sec
        sbc #1
        jsr action
        lda entered
        bne psent
        lda gstate
        ora dlg
        bne psend
        ldx sr
        jsr psaddr
        ldy sc
        jmp pscol2
psend   ldx #5
-       lda acnow,x
        sta atouch,x
        dex
        bpl -
        lda acn
        sta atn
        lda #0
        sta atfirst
psent   rts
psaddr  lda rowl-4,x
        clc
        adc #<cac
        sta p1
        lda rowh-4,x
        adc #>cac
        sta p1+1
        rts

; he walked against column lkcol: a locked door there?
trylock ldx t3
-       cpx #4
        bcc tlno
        cpx #4+FH
        bcs +
        lda crl,x
        sta p0
        lda crh,x
        sta p0+1
        ldy lkcol
        lda (p0),y
        and #4
        bne tlhit
+       cpx t4
        beq tlno
        dex
        jmp -
tlno    rts
tlhit   jsr psaddr
        ldy lkcol
        lda (p1),y
        beq tlno
        sec
        sbc #1
        jsr actptr
        ldy #4                  ; its colour: a key?
        lda (p2),y
        sta lkc
        tax
        lda keybit,x
        and keys
        beq tlno
        eor #$ff                ; the key is used up, all doors of the colour in this room open
        and keys
        sta keys
        ldx secn
        lda salo,x
        sta p2
        lda sahi,x
        sta p2+1
        ldy #0
        lda (p2),y
        sta cnt
        jsr inc2
tll     lda cnt
        beq tldone
        ldy #2
        lda (p2),y
        cmp #ACTLOCK
        bne +
        ldy #4
        lda (p2),y
        cmp lkc
        bne +
        ldy #3
        lda (p2),y
        jsr setconsumed
+       dec cnt
        lda p2
        clc
        adc #7
        sta p2
        bcc tll
        inc p2+1
        jmp tll
tldone  lda #1
        sta hdirty
        lda #SNDDOOR
        jsr sound
        jmp redraw

; ---- aiming and shooting
paim
!ifdef FIREJUMP
        rts
!else
        lda fcool
        beq +
        dec fcool
+       lda joy
        and #16
        sta paiming
        bne +
        lda aimt
        beq ++
        dec aimt
++      rts
+       ldx #2
        lda pst
        cmp #2
        bne +
        lda joy                 ; on a ladder: only to a side
        and #12
        bne pashoot
        rts
+       lda low
        bne pashoot
        lda joy
        and #$0f
        tax
        lda aimtab,x
        tax
        cpx #4                  ; straight down only in the air
        bne pashoot
        lda pst
        bne pashoot
        ldx #2
pashoot stx aim
        lda #12
        sta aimt
        lda fcool
        bne paend
        ldx #7                  ; a free shot
-       lda oact,x
        beq +
        inx
        cpx #10
        bne -
paend   rts
+
!ifdef AMMO
        lda ammo
        beq paend
        dec ammo
        lda #1
        sta hdirty
!endif
        lda #FIRERATE
        sta fcool
        lda #1
        sta oact,x
        lda #6
        sta otyp,x
        lda #0
        sta oanim,x
        sta ophase,x
        lda aim                 ; tables: aim, + 5 ducked, + 10 to the left
        ldy low
        beq +
        lda #7
+       ldy pside
        beq +
        clc
        adc #10
+       tay
        lda shmx,y
        bmi +
        clc
        adc px
        sta oxl,x
        lda px+1
        adc #0
        jmp ++
+       clc
        adc px
        sta oxl,x
        lda px+1
        adc #$ff
++      sta oxh,x
        lda py
        sec
        sbc shmy,y
        sta oy,x
        lda shdr,y
        sta odir,x
        tay
        lda sdx,y
        sta odx,x
        lda sdy,y
        sta ody,x
        lda #SNDSHOT
        jmp sound
;                   -  u  d  ud l  lu ld -  r  ru rd -  -  -  -  -
aimtab  !byte       2, 0, 4, 2, 2, 1, 3, 2, 2, 1, 3, 2, 2, 2, 2, 2
!endif

; ---- the pictures of the figure and his place among the objects
ppose   lda px                  ; sprite places
        sec
        sbc #12
        sta oxl
        sta oxl+15
        lda px+1
        sbc #0
        sta oxh
        sta oxh+15
        lda py
        sec
        sbc #21
        sta oy
        sbc #TOPOFF
        sta oy+15
        lda #1
        sta oact
        lda #0
        sta oact+15
        sta otyp+15
        lda dead
        beq +
        lda #0
        ldx #POSEDEAD
        jmp ppwhole
+       lda pst
        cmp #2
        bne pplow
        lda py                  ; climbing
        lsr
        lsr
        lsr
!ifdef TALL
        pha
        ldx #POSECLIMB
        jsr gpose
        sta pspr0
        pla
        ldx #POSECLIMBUP
        jmp ppupper
!else
        ldx #POSECLIMB
        jmp ppwhole
!endif
pplow   lda low
        beq ppup
        lda vxl
        ora vxh
        beq +
        lda step
        ldx #POSECRAWL
        jmp ppwhole
+
!ifdef GRENADES
        ldx #POSEDUCKTH
        lda gthr
        bne +
!endif
        ldx #POSEDUCK
        lda aimt
        beq +
        ldx #POSEDUCKSH
+       lda #0
        jmp ppwhole
ppup    lda pst
        beq ++
        lda #0
        ldx #POSEJUMP
        ldy vyh
        bmi +
        ldx #POSEFALL
+       jmp pplegs
++      lda vxl
        ora vxh
        beq +
        lda #1
        sta pmoved
        lda step
        ldx #POSERUN
        jmp pplegs
+       lda fflag               ; standing: slowly
        lsr
        lsr
        lsr
        lsr
        ldx #POSESTAND
pplegs
!ifdef TALL
        jsr gpose
        sta pspr0
!ifdef GRENADES
        ldx #POSETHROW          ; the upper body
        lda gthr
        beq +
        lda #0
        jmp ppupper
+
!endif
        lda aimt
        beq +
        lda aim
        clc
        adc #POSEAIM
        tax
        lda #0
        jmp ppupper
+       lda pst
        beq +
        lda #0
        ldx #POSEUPAIR
        jmp ppupper
+       lda vxl
        ora vxh
        beq +
        lda step
        ldx #POSEUPRUN
        jmp ppupper
+       lda fflag
        lsr
        lsr
        lsr
        lsr
        ldx #POSEUPSTAND
ppupper jsr gpose
        sta pspr1
        lda #1
        sta oact+15
        rts
!else
!ifdef GRENADES
        ldy gthr
        beq +
        ldx #POSETHROW
        lda #0
        jmp ppwhole
+
!endif
        ldy aimt
        beq ppwhole
        cpx #POSERUN            ; aiming while running: own pictures
        bne +
        ldy aim
        beq +
        cpy #4
        beq +
        tya
        clc
        adc #POSERUNAIM-1
        tax
        lda step
        jmp ppwhole
+       lda aim
        clc
        adc #POSEAIM
        tax
        lda #0
!endif
!ifdef PAIRS
; a picture of one or two sprites; to the left it is mirrored into one of two pairs of free places
ppwhole ldy dead                ; losing a life: the pictures once, the last one stays
        beq +
        lda #45
        sec
        sbc dead
        bcs ++
        lda #0
++      lsr
        lsr
        lsr
        cmp pscn,x
        bcc +
        lda pscn,x
        sec
        sbc #1
+       jsr gpose
        sty pfi
        lda pside
        and pfm,y
        sta pmr
        lda pfdx,y
        jsr ppx
        sta oxh
        lda t0
        sta oxl
        lda py
        sec
        sbc #21
        sta oy+15
        sec
        sbc pfdy,y
        sta oy
        lda pfr2,y
        beq +
        sta oact+15
        lda pfdx2,y
        jsr ppx
        sta oxh+15
        lda t0
        sta oxl+15
+       lda pmr
        bne +
        lda pfr,y
        sta pspr0
        lda pfr2,y
        sta pspr1
        rts
+       cpy mirc                ; mirrored already?
        beq ppmhave
        sty mirc
        lda mirb
        eor #2
        sta mirb
        clc
        adc #MIRBUF
        sta t4
        adc #1
        sta t5
        lda pfr,y
        sta t2
        lda pfr2,y
        bne ++
        lda t2                  ; (a single sprite)
++      sta t3
        jsr mirspr
ppmhave lda mirb
        clc
        adc #MIRBUF
        sta pspr0
        adc #1
        sta pspr1
        rts
; px - 12 + a (mirrored: - a): t0 and a
ppx     ldx pmr
        beq +
        eor #$ff
        clc
        adc #1
+       ldx #0
        cmp #0
        bpl +
        dex
+       clc
        adc px
        sta t0
        txa
        adc px+1
        tax
        lda t0
        sec
        sbc #12
        sta t0
        txa
        sbc #0
        rts
; the sprites t2 and t3 mirrored into the sprites t4 and t5, with their colours
; (they are never below the I/O, see gen.sprites)
mirspr
        lda t2
        jsr mirad
        sta mra0+1
        stx mra0+2
        stx mra1+2
        stx mra2+2
        clc
        adc #1
        sta mra1+1
        adc #1
        sta mra2+1
        lda t4
        jsr mirad
        sta mwa2+1
        stx mwa0+2
        stx mwa1+2
        stx mwa2+2
        clc
        adc #1
        sta mwa1+1
        adc #1
        sta mwa0+1
        lda t2               ; its colour, and the order of its pixels
        sec
        sbc #PTR0
        tax
        lda t4
        sec
        sbc #PTR0
        tay
        lda spcol,x
        sta spcol,y
        lda spmc,x
        sta spmc,y
        tax
        lda mirtl,x
        sta mta0+1
        sta mta1+1
        sta mta2+1
        lda mirth,x
        sta mta0+2
        sta mta1+2
        sta mta2+2
        lda t3
        jsr mirad
        sta mrb0+1
        stx mrb0+2
        stx mrb1+2
        stx mrb2+2
        clc
        adc #1
        sta mrb1+1
        adc #1
        sta mrb2+1
        lda t5
        jsr mirad
        sta mwb2+1
        stx mwb0+2
        stx mwb1+2
        stx mwb2+2
        clc
        adc #1
        sta mwb1+1
        adc #1
        sta mwb0+1
        lda t3               ; its colour, and the order of its pixels
        sec
        sbc #PTR0
        tax
        lda t5
        sec
        sbc #PTR0
        tay
        lda spcol,x
        sta spcol,y
        lda spmc,x
        sta spmc,y
        tax
        lda mirtl,x
        sta mtb0+1
        sta mtb1+1
        sta mtb2+1
        lda mirth,x
        sta mtb0+2
        sta mtb1+2
        sta mtb2+2
        ldy #0
mrloop
mra0    ldx $ffff,y
mta0    lda $ffff,x
mwa0    sta $ffff,y
mra1    ldx $ffff,y
mta1    lda $ffff,x
mwa1    sta $ffff,y
mra2    ldx $ffff,y
mta2    lda $ffff,x
mwa2    sta $ffff,y
mrb0    ldx $ffff,y
mtb0    lda $ffff,x
mwb0    sta $ffff,y
mrb1    ldx $ffff,y
mtb1    lda $ffff,x
mwb1    sta $ffff,y
mrb2    ldx $ffff,y
mtb2    lda $ffff,x
mwb2    sta $ffff,y
        iny
        iny
        iny
        cpy #63
        bne mrloop
        rts
mirtl   !byte <revh, <revm
mirth   !byte >revh, >revm
; address of sprite a: a (low), x (high)
mirad   pha
        lsr
        lsr
        ora #$c0
        tax
        pla
        lsr
        ror
        ror
        and #$c0
        rts
!else
ppwhole jsr gpose
        sta pspr0
        rts
!endif

; the sprite of pose x at step a, for the side he looks to
gpose   sta t0
        lda pscn,x
        cmp #2
        bcc +
        sta t1
        lda t0
-       cmp t1
        bcc ++
        sbc t1
        jmp -
+       lda #0
++      ldy pside
        bne +
        clc
        adc psr,x
        tay
        lda pfr,y
        rts
+       clc
        adc psl,x
        tay
        lda pfr,y
        rts
`
