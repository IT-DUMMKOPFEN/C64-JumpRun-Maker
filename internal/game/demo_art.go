package game

import "math"

// The figures of the test room are drawn by code (own artwork): limbs are capsules on a 24 × 21
// sprite, sampled for multicolour (12 × 21 double-wide pixels). Figures look to the right; the left
// side is mirrored by the generator, as the editor will do it.

// Sprite colour slots: 1 = multicolour 1 (skin), 2 = the colour of the sprite, 3 = multicolour 2 (dark).
const (
	cSkin = 1
	cMain = 2
	cDark = 3
)

type pic [21][12]byte

func (p *pic) capsule(x1, y1, x2, y2, r float64, c byte) {
	for y := range p {
		for x := range p[y] {
			px, py := float64(x)*2+1, float64(y)+0.5
			dx, dy := x2-x1, y2-y1
			t := 0.0
			if l := dx*dx + dy*dy; l > 0 {
				t = math.Max(0, math.Min(1, ((px-x1)*dx+(py-y1)*dy)/l))
			}
			ex, ey := px-x1-t*dx, py-y1-t*dy
			if ex*ex+ey*ey <= r*r {
				p[y][x] = c
			}
		}
	}
}

func (p *pic) box(x1, y1, x2, y2 int, c byte) { // hires pixels, inclusive
	for y := max(0, y1); y <= min(20, y2); y++ {
		for x := max(0, x1/2); x <= min(11, x2/2); x++ {
			p[y][x] = c
		}
	}
}

func (p *pic) over(q pic) {
	for y := range p {
		for x := range p[y] {
			if q[y][x] != 0 {
				p[y][x] = q[y][x]
			}
		}
	}
}

func (p *pic) shifted(dy int) (q pic) {
	for y := range p {
		if y+dy >= 0 && y+dy < 21 {
			q[y+dy] = p[y]
		}
	}
	return
}

func (p *pic) mirror() (q pic) {
	for y := range p {
		for x := range p[y] {
			q[y][11-x] = p[y][x]
		}
	}
	return
}

func (p *pic) bytes() []byte {
	out := make([]byte, 64)
	for y := range p {
		for x, c := range p[y] {
			// slot 1 = bits 01, 2 = bits 10 (sprite colour), 3 = bits 11
			out[y*3+x/4] |= c << (6 - 2*(x%4))
		}
	}
	return out
}

// leg: thigh and shin from the hip; angles forward from straight down, knee bends back.
func leg(hx, hy, l, thigh, knee float64) (kx, ky, fx, fy float64) {
	kx, ky = hx+l*math.Sin(thigh), hy+l*math.Cos(thigh)
	a := thigh - knee
	return kx, ky, kx + l*math.Sin(a), ky + l*math.Cos(a)
}

// legs with the lowest foot on the bottom line; near and far: thigh, knee.
func legs(l, r float64, near, far [2]float64, main byte) (p pic) {
	_, _, _, f1 := leg(12, 0, l, near[0], near[1])
	_, _, _, f2 := leg(12, 0, l, far[0], far[1])
	hy := 19.4 - math.Max(f1, f2)
	draw := func(a [2]float64, c byte) {
		kx, ky, fx, fy := leg(12, hy, l, a[0], a[1])
		p.capsule(12, hy, kx, ky, r, c)
		p.capsule(kx, ky, fx, fy, r*0.9, c)
		p.capsule(fx, fy+0.2, fx+2.6*math.Cos(a[0]-a[1]), fy+0.3-2*math.Sin(math.Max(0, a[1]-a[0]-0.4)), 1.3, cDark)
	}
	draw(far, cDark)
	draw(near, main)
	return
}

func runLegs(l, r float64, n, of int, main byte) pic {
	f := func(ph float64) [2]float64 {
		return [2]float64{0.15 + 0.75*math.Sin(ph), 0.25 + 1.0*math.Max(0, math.Cos(ph))}
	}
	ph := 2 * math.Pi * float64(n) / float64(of)
	return legs(l, r, f(ph), f(ph+math.Pi), main)
}

// Aim directions.
const (
	aimUp = iota
	aimDiagUp
	aimFront
	aimDiagDown
	aimDown
)

var aimVec = [5][2]float64{{0.15, -1}, {0.78, -0.72}, {1, 0}, {0.78, 0.72}, {0.15, 1}}

func head(p *pic, x, y, r float64) {
	p.capsule(x, y, x, y, r, cSkin)
	// hair and a band
	for yy := range p {
		for xx := range p[yy] {
			px, py := float64(xx)*2+1, float64(yy)+0.5
			d := math.Hypot(px-x, py-y)
			if d <= r+0.6 && (py < y-r*0.25 || px < x-r*0.45) {
				p[yy][xx] = cDark
			}
		}
	}
	// the eye
	if ey, ex := int(y+0.3), int((x+r*0.55)/2); ey < 21 && ex < 12 {
		p[ey][ex] = cDark
	}
}

// torso with its hip at y = hip; s: size (1 = the tall figure). aim < 0: no gun, arms swing by sw.
func torso(hip, s float64, aim int, sw float64) (p pic) {
	sh := hip - 7.5*s
	if aim < 0 {
		// far arm
		p.capsule(12, sh+1, 12-3.5*sw-0.5, sh+5.5*s, 1.3*s, cSkin)
	}
	p.capsule(12, hip-0.5, 12.3, sh+1.2, 3.1*s, cMain)
	p.box(9, int(hip-0.5), 14, int(hip), cDark) // belt
	head(&p, 12.8, sh-4.6*s, 3.6*s)
	if aim >= 0 {
		v := aimVec[aim]
		sx, sy := 12.5, sh+2.5*s
		hx, hy := sx+4*v[0]*s, sy+4*v[1]*s
		if v[0] < 0.5 { // straight up or down: the gun beside the body
			hx, v[0] = 12.5+5.6*s, 0
		}
		p.capsule(hx, hy, hx+5.5*v[0], hy+5.5*v[1], 1.15, cDark)
		p.capsule(sx, sy, hx, hy, 1.3*s, cSkin)
	} else {
		ex, ey := 12+2.5*sw, sh+4.5*s
		p.capsule(12, sh+1.5, ex, ey, 1.4*s, cSkin)
		p.capsule(ex, ey, ex+2.4*s*math.Max(0.2, sw), ey+1.2*s-math.Max(0, sw)*2, 1.2*s, cSkin)
	}
	return
}

// duck: kneeling, 16 lines high.
func duck(gun bool) (p pic) {
	p.capsule(10, 15.5, 6.5, 19, 1.8, cDark)
	p.capsule(6.5, 19.2, 4, 19.4, 1.3, cDark)
	p.capsule(10, 15.5, 14.5, 15, 1.9, cMain)
	p.capsule(14.5, 15, 14, 19, 1.7, cMain)
	p.capsule(14, 19.6, 16.4, 19.6, 1.3, cDark)
	p.capsule(10.2, 15, 11, 12.8, 2.9, cMain)
	head(&p, 12, 8.4, 3.2)
	if gun {
		p.capsule(15.5, 12.6, 21.5, 12.6, 1.15, cDark)
		p.capsule(11.5, 12.8, 15.5, 12.8, 1.3, cSkin)
	} else {
		p.capsule(11, 12.8, 14.5, 14.5, 1.3, cSkin)
	}
	return
}

// crawl: on hands and knees.
func crawl(f int) (p pic) {
	d := 2.2
	if f == 1 {
		d = -2.2
	}
	p.capsule(15, 13, 15-d, 19.2, 1.3, cDark)
	p.capsule(7, 14, 8-d, 18.8, 1.8, cDark)
	p.capsule(8-d, 19.2, 4-d, 19.3, 1.2, cDark)
	p.capsule(7.5, 13, 15, 12, 2.9, cMain)
	p.capsule(7, 14, 8+d, 18.8, 1.9, cMain)
	p.capsule(8+d, 19.2, 4+d, 19.4, 1.3, cDark)
	p.capsule(15, 13, 15.5+d, 18.8, 1.4, cSkin)
	head(&p, 18.5, 8.9, 3.1)
	return
}

// climb: seen from behind; the upper (tall figure) and lower part, or one small figure.
func climbUp() (p pic) {
	p.capsule(9, 11, 6.5, 4, 1.5, cSkin)
	p.capsule(15, 11, 18, 10.5, 1.5, cSkin)
	p.capsule(18, 10.5, 17.5, 7.5, 1.5, cSkin)
	p.capsule(12, 11.5, 12, 18, 3.6, cMain)
	p.box(8, 18, 15, 19, cDark)
	p.capsule(12, 6.8, 12, 6.8, 3.7, cDark)
	return
}

func climbLow() (p pic) {
	p.capsule(10, 7, 9, 13, 2, cMain)
	p.capsule(9, 13, 9.5, 18.5, 1.8, cMain)
	p.capsule(9.5, 19.6, 9.5, 19.6, 1.6, cDark)
	p.capsule(14, 7, 17, 10, 2, cMain)
	p.capsule(17, 10, 15.5, 14, 1.8, cMain)
	p.capsule(15.5, 15, 15.5, 15, 1.6, cDark)
	return
}

func climbSmall() (p pic) {
	p.capsule(9.5, 8.5, 7, 3.5, 1.3, cSkin)
	p.capsule(14.5, 8.5, 17, 7.5, 1.3, cSkin)
	p.capsule(17, 7.5, 17, 5.5, 1.3, cSkin)
	p.capsule(10.5, 14, 9.5, 18.5, 1.7, cMain)
	p.capsule(9.5, 19.6, 9.5, 19.6, 1.4, cDark)
	p.capsule(13.5, 14, 15.5, 16, 1.7, cMain)
	p.capsule(15.5, 17, 15.5, 17, 1.4, cDark)
	p.capsule(12, 9, 12, 13, 2.9, cMain)
	p.box(9, 13, 14, 13, cDark)
	p.capsule(12, 4.6, 12, 4.6, 3, cDark)
	return
}

func bullet() (p pic) {
	p.capsule(12, 10.5, 12, 10.5, 2.2, cDark)
	p.capsule(12, 10.5, 12, 10.5, 1.2, cSkin)
	return
}

// sheet: all sprites; first[name] is the index of the first sprite of a group (looking right). The
// mirrored groups follow after sideN sprites.
type sheet struct {
	pics  []pic
	first map[string]int
	sideN int
}

const (
	bigRun   = 6
	smallRun = 4
)

func makeSheet() *sheet {
	s := &sheet{first: map[string]int{}}
	add := func(name string, ps ...pic) {
		s.first[name] = len(s.pics)
		s.pics = append(s.pics, ps...)
	}
	// ---- tall figure: legs and torso are two sprites
	const L, R = 6.6, 2.1
	add("L_STAND", legs(L, R, [2]float64{0.22, 0.12}, [2]float64{-0.12, 0.12}, cMain))
	var run []pic
	for i := 0; i < bigRun; i++ {
		run = append(run, runLegs(L, R, i, bigRun, cMain))
	}
	add("L_RUN", run...)
	add("L_JUMP", legs(L, R, [2]float64{1.1, 1.5}, [2]float64{-0.2, 0.5}, cMain))
	add("L_FALL", legs(L, R, [2]float64{0.6, 0.7}, [2]float64{-0.45, 0.3}, cMain))
	var aim []pic
	for a := aimUp; a <= aimDown; a++ {
		aim = append(aim, torso(19, 1, a, 0))
	}
	add("T_AIM", aim...)
	add("T_FREE", torso(19, 1, -1, 0), torso(19, 1, -1, 1), torso(19, 1, -1, -1))
	// ---- both
	add("DUCK", duck(true), duck(false))
	add("CRAWL", crawl(0), crawl(1))
	// ---- small figure: one sprite, legs and torso are put together here
	const l, r, sz, hip = 3.6, 1.7, 0.72, 13.4
	join := func(lg pic, aim int, sw float64) pic { lg.over(torso(hip, sz, aim, sw)); return lg }
	st := legs(l, r, [2]float64{0.25, 0.1}, [2]float64{-0.25, 0.1}, cMain)
	jp := legs(l, r, [2]float64{1.0, 1.2}, [2]float64{-0.3, 0.6}, cMain)
	var ps []pic
	for a := aimUp; a <= aimDown; a++ {
		ps = append(ps, join(st, a, 0))
	}
	add("S_AIM", ps...)
	ps = nil
	for _, a := range []int{aimDiagUp, aimFront, aimDiagDown} {
		for i := 0; i < smallRun; i++ {
			ps = append(ps, join(runLegs(l, r, i, smallRun, cMain), a, 0))
		}
	}
	add("S_RUN", ps...)
	ps = nil
	for a := aimUp; a <= aimDown; a++ {
		ps = append(ps, join(jp, a, 0))
	}
	add("S_AIR", ps...)
	add("S_FREE", join(st, -1, 0))
	ps = nil
	for i := 0; i < smallRun; i++ {
		ps = append(ps, join(runLegs(l, r, i, smallRun, cMain), -1, math.Sin(2*math.Pi*float64(i)/smallRun+math.Pi)))
	}
	add("S_FRUN", ps...)
	add("S_FAIR", join(jp, -1, 1))
	s.sideN = len(s.pics)
	for i := 0; i < s.sideN; i++ {
		s.pics = append(s.pics, s.pics[i].mirror())
	}
	// ---- seen from behind: the second frame is the first one mirrored
	u, w, c := climbUp(), climbLow(), climbSmall()
	add("C_UP", u, u.mirror())
	add("C_LOW", w, w.mirror())
	add("C_SMALL", c, c.mirror())
	add("BULLET", bullet())
	return s
}

// walker: a small round guard robot on two feet (own artwork), 16 lines high.
func walker(f int) (p pic) {
	d := 1.6
	if f == 1 {
		d = -1.6
	}
	p.capsule(9, 16, 8+d, 19.3, 1.4, cDark)
	p.capsule(15, 16, 16-d, 19.3, 1.4, cDark)
	p.capsule(12, 11.5, 12, 12.5, 5.2, cMain)
	p.capsule(13.5, 10, 16, 10, 1.6, cSkin)
	p[10][8] = cDark
	p.capsule(12, 6, 12, 4.5, 0.9, cDark)
	return
}

// drone: hovers and turns towards the player.
func drone(f int) (p pic) {
	p.capsule(6, 10, 18, 10, 2.6, cMain)
	p.capsule(12, 8.5, 12, 11, 3.4, cMain)
	p.capsule(12, 10.5, 14, 10.5, 1.4, cSkin)
	if f == 0 {
		p.capsule(4, 5.5, 20, 5.5, 0.8, cDark)
	} else {
		p.capsule(9, 5.5, 15, 5.5, 0.8, cDark)
	}
	p.capsule(12, 6, 12, 7, 0.8, cDark)
	return
}

// stranger: a figure that only stands there (story).
func stranger() pic {
	p := legs(3.6, 1.7, [2]float64{0.2, 0.1}, [2]float64{-0.2, 0.1}, cMain)
	p.over(torso(13.4, 0.72, -1, 0))
	return p
}

// throwing: the arm stretched up and forward.
func throwing(hip, s float64) pic {
	p := torso(hip, s, -1, -0.8)
	sh := hip - 7.5*s
	p.capsule(12.5, sh+1.5, 17, sh-1.5, 1.4*s, cSkin)
	p.capsule(17, sh-1.5, 18.5, sh-4, 1.3*s, cSkin)
	return p
}

// duckThrow: ducked, the arm to the front.
func duckThrow() pic {
	p := duck(false)
	p.capsule(11.5, 12, 16.5, 10.5, 1.4, cSkin)
	p.capsule(16.5, 10.5, 19.5, 9.5, 1.2, cSkin)
	return p
}

// soldier: a tall enemy, two sprites on top of each other (legs f: 0 standing, 1 .. 6 running).
func soldier(sh *sheet, f int) (low, top pic) {
	body := sh.pics[sh.first["T_AIM"]+aimSide]
	low = sh.pics[sh.first["L_STAND"]+f]
	low.over(body.shifted(-12))
	return low, body.shifted(9)
}

// aimSide: the index of the pose that aims to the side in the sheet.
const aimSide = aimFront

// hound: a robot dog, two sprites long (rear, front).
func hound(f int) (rear, front pic) {
	both := func(x1, y1, x2, y2, r float64, c byte) {
		rear.capsule(x1, y1, x2, y2, r, c)
		front.capsule(x1-24, y1, x2-24, y2, r, c)
	}
	d := 3.0
	if f == 1 {
		d = -3
	}
	both(13, 13, 13+d, 19.2, 1.5, cDark)
	both(33, 13, 33-d, 19.2, 1.5, cDark)
	both(12, 11, 35, 10.5, 3.4, cMain)
	both(12, 13, 12-d, 19.2, 1.6, cMain)
	both(34, 13, 34+d, 19.2, 1.6, cMain)
	both(9, 10, 4, 5.5, 1.1, cDark)
	both(36, 9, 39, 6, 2.4, cMain)
	both(39.5, 5.5, 41, 5.5, 3, cMain)
	both(43, 6.8, 45, 6.8, 1.5, cSkin)
	both(39, 1.5, 38.5, 3, 1.1, cDark)
	front[5][8] = cDark
	return
}

// colossus: a boss of 2 × 2 sprites, a walking machine: rear and front below, rear and front above.
func colossus(f int) (o [4]pic) {
	at := func(x1, y1, x2, y2, r float64, c byte) { // 48 × 42 pixels
		for i := range o {
			dx, dy := float64(i%2)*24, 21.0
			if i > 1 {
				dy = 0
			}
			o[i].capsule(x1-dx, y1-dy, x2-dx, y2-dy, r, c)
		}
	}
	d := 5.0
	if f == 1 {
		d = -5
	}
	// the leg behind, the body, the head, the leg in front, the gun
	at(23, 25, 23-d, 32, 2.2, cDark)
	at(23-d, 32, 23-d, 39.5, 1.8, cDark)
	at(20-d, 40, 28-d, 40, 1.4, cDark)
	at(16, 18, 30, 18, 8.5, cMain)
	at(11, 13, 11, 21, 4.5, cDark)
	at(30, 7, 35, 7, 5.2, cMain)
	at(35, 6.5, 38.5, 6.5, 1.8, cSkin)
	at(29, 1, 27, 4, 0.9, cDark)
	at(16, 14, 27, 14, 1, cDark)
	at(16, 18, 27, 18, 1, cDark)
	at(24, 26, 24+d, 32, 2.6, cMain)
	at(24+d, 32, 24+d, 39.5, 2.2, cMain)
	at(22+d, 40, 31+d, 40, 1.4, cDark)
	at(30, 20, 43, 20, 2.4, cDark)
	at(41, 20, 45.5, 20, 1.6, cSkin)
	return
}

func grenade(f int) (p pic) {
	p.capsule(12, 11, 12, 11, 2.4, cDark)
	if f%2 == 0 {
		p[9][6] = cSkin
	} else {
		p[11][5] = cSkin
	}
	return
}

// blast: an explosion in four pictures.
func blast(f int) (p pic) {
	r := []float64{4.5, 8.5, 10.4, 9}[f]
	for y := range p {
		for x := range p[y] {
			px, py := float64(x)*2+1-12, float64(y)+0.5-10.5
			d := math.Hypot(px, py)
			j := float64((x*7+y*13+f*5)%5) * 0.8
			switch {
			case d+j > r:
			case f == 3 && d < r*0.7:
			case d < r*0.45 && f < 2:
				p[y][x] = cSkin
			case d+j < r*0.8:
				p[y][x] = cMain
			default:
				p[y][x] = cDark
			}
		}
	}
	return
}
