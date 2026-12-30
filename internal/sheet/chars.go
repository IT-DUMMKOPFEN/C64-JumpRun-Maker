package sheet

// Char: a character made of 8 × 8 pixels.
type Char struct {
	Glyph [8]byte
	Color byte // colour RAM: in a multicolour set 8..15 for multicolour
}

// CharOptions: the colours of the character set.
type CharOptions struct {
	Multi    bool // the set is multicolour
	BG       uint8
	KeepMC   bool // else the best multicolours for the pictures are looked for
	MC1, MC2 uint8
}

// Cells: the characters of a picture across and down (a rest at the right and below is not used).
func Cells(p *Pic) (w, h int) { return p.W / 8, p.H / 8 }

// cellInfo: the colours of 8 × 8 pixels.
type cellInfo struct {
	px    [64]uint8
	count [16]int
	cols  []int
}

func cellOf(p *Pic, x, y int, bg uint8) *cellInfo {
	c := &cellInfo{}
	for i := range c.px {
		v := p.At(x*8+i%8, y*8+i/8)
		if v < 0 {
			v = int8(bg)
		}
		c.px[i] = uint8(v)
		c.count[v]++
	}
	for k, n := range c.count {
		if n > 0 {
			c.cols = append(c.cols, k)
		}
	}
	return c
}

// fit: how bad a cell looks with the colours to; every colour of the cell gets the nearest one.
// Two colours that fall together cost extra, so that a drawing stays visible.
func (c *cellInfo) fit(to []int, dist Dist) (cost int, use [16]int) {
	for i, a := range c.cols {
		best := -1
		for k, t := range to {
			if d := dist(a, t); best < 0 || d < best {
				best, use[a] = d, k
			}
		}
		cost += best * c.count[a]
		for _, b := range c.cols[:i] {
			if use[a] == use[b] {
				cost += dist(a, b) * min(c.count[a], c.count[b]) * lost
			}
		}
	}
	if n := len(c.cols); n < 2 || n > 4 || cost == 0 {
		return
	}
	// other ways to give the colours away, so that none is lost
	var now [16]int
	var try func(i, sum int)
	try = func(i, sum int) {
		if sum >= cost {
			return
		}
		if i == len(c.cols) {
			cost, use = sum, now
			return
		}
		a := c.cols[i]
		for k, t := range to {
			s := sum + dist(a, t)*c.count[a]
			for _, b := range c.cols[:i] {
				if now[b] == k {
					s += dist(a, b) * min(c.count[a], c.count[b]) * lost
				}
			}
			now[a] = k
			try(i+1, s)
		}
	}
	try(0, 0)
	return
}

const lost = 3 // what it costs when two colours of a cell become the same

// wide: the cell can be shown with pixels of double width.
func (c *cellInfo) wide() bool {
	for i := 0; i < 64; i += 2 {
		if c.px[i] != c.px[i+1] {
			return false
		}
	}
	return true
}

func (c *cellInfo) best(o CharOptions, dist Dist) (int, Char) {
	bg := int(o.BG)
	bestCost := -1
	var out Char
	try := func(own int, multi bool) {
		to := []int{bg, own}
		if multi {
			to = []int{bg, int(o.MC1), int(o.MC2), own}
		}
		cost, use := c.fit(to, dist)
		if multi && !c.wide() {
			cost = cost*5/4 + 64
		}
		if bestCost >= 0 && cost >= bestCost {
			return
		}
		bestCost = cost
		out = Char{Color: byte(own)}
		if multi {
			out.Color |= 8
		}
		for i := 0; i < 64; i++ {
			if multi {
				if i&1 == 0 {
					out.Glyph[i/8] |= byte(use[c.px[i]]) << (6 - i%8)
				}
			} else if use[c.px[i]] == 1 {
				out.Glyph[i/8] |= 0x80 >> (i % 8)
			}
		}
	}
	if !o.Multi {
		for own := 0; own < 16; own++ {
			try(own, false)
		}
		return bestCost, out
	}
	for own := 0; own < 8; own++ {
		try(own, true)
	}
	for own := 0; own < 8; own++ {
		try(own, false)
	}
	return bestCost, out
}

// Chars makes the characters of pictures, row by row; mc1 and mc2: the multicolours they need.
func Chars(ps []*Pic, o CharOptions, dist Dist) (out [][]Char, mc1, mc2 uint8) {
	var cells [][]*cellInfo
	uniq := map[[64]uint8]*cellInfo{}
	num := map[*cellInfo]int{}
	have := [16]bool{}
	for _, p := range ps {
		w, h := Cells(p)
		var l []*cellInfo
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				c := cellOf(p, x, y, o.BG)
				if u := uniq[c.px]; u != nil {
					c = u
				} else {
					uniq[c.px] = c
				}
				num[c]++
				for _, k := range c.cols {
					have[k] = true
				}
				l = append(l, c)
			}
		}
		cells = append(cells, l)
	}
	if o.Multi && !o.KeepMC && len(uniq) > 0 {
		best := -1
		b1, b2 := o.MC1, o.MC2
		for a := 0; a < 16; a++ {
			for b := a + 1; b < 16; b++ {
				if !have[a] && !have[b] || a == int(o.BG) || b == int(o.BG) {
					continue
				}
				q := o
				q.MC1, q.MC2 = uint8(a), uint8(b)
				sum := 0
				for c := range num {
					n, _ := c.best(q, dist)
					sum += n
				}
				if best < 0 || sum < best {
					best, b1, b2 = sum, q.MC1, q.MC2
				}
			}
		}
		o.MC1, o.MC2 = b1, b2
	}
	done := map[*cellInfo]Char{}
	for _, l := range cells {
		r := make([]Char, len(l))
		for i, c := range l {
			ch, ok := done[c]
			if !ok {
				_, ch = c.best(o, dist)
				done[c] = ch
			}
			r[i] = ch
		}
		out = append(out, r)
	}
	return out, o.MC1, o.MC2
}

// Phases guesses how many pictures of an animation lie side by side in a picture: they are as wide
// and have many equal characters at the same place, but are not all the same.
func Phases(p *Pic) int {
	w, h := Cells(p)
	for n := 8; n > 1; n-- {
		if w%n != 0 || w/n < 2 {
			continue
		}
		fw := w / n
		ok, moves := true, false
		for f := 1; f < n && ok; f++ {
			same := 0
			for y := 0; y < h; y++ {
				for x := 0; x < fw; x++ {
					if p.same(x*8, y*8, (f*fw+x)*8, y*8, 8, 8, false) {
						same++
					}
				}
			}
			ok = same*4 >= fw*h
			moves = moves || same < fw*h
		}
		if ok && moves {
			return n
		}
	}
	return 1
}

// Colourful: a picture has characters with more than two colours (bg is the background).
func Colourful(ps []*Pic, bg uint8) bool {
	for _, p := range ps {
		w, h := Cells(p)
		for i := 0; i < w*h; i++ {
			if len(cellOf(p, i%w, i/w, bg).cols) > 2 {
				return true
			}
		}
	}
	return false
}
