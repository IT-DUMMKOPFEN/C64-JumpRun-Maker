// Package sheet reads pictures made of sprites (24 × 21 pixels, or figures of two and four of them)
// or characters (8 × 8 pixels) that lie side by side without gaps.
package sheet

import (
	"image"

	"c64jumprun/internal/c64"
)

// None: a transparent pixel.
const None = int8(-1)

// Pic is a picture in the colours of the C64.
type Pic struct {
	Name string
	W, H int
	Px   []int8 // 0..15 or None
}

// At: the colour at (x, y); None outside.
func (p *Pic) At(x, y int) int8 {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return None
	}
	return p.Px[y*p.W+x]
}

// Load turns an image into the nearest colours of a palette. bg: a colour that is transparent too
// (-1: none). An image without transparent pixels keeps all of them.
func Load(name string, img image.Image, pal *c64.Palette) *Pic {
	b := img.Bounds()
	p := &Pic{Name: name, W: b.Dx(), H: b.Dy(), Px: make([]int8, b.Dx()*b.Dy())}
	seen := map[[3]uint32]int8{}
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			r, g, bl, al := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if al < 0x8000 {
				p.Px[y*p.W+x] = None
				continue
			}
			k := [3]uint32{r * 0xffff / al >> 8, g * 0xffff / al >> 8, bl * 0xffff / al >> 8}
			c, ok := seen[k]
			if !ok {
				c = int8(pal.Nearest(int(k[0]), int(k[1]), int(k[2])))
				seen[k] = c
			}
			p.Px[y*p.W+x] = c
		}
	}
	return p
}

// Transparent: the picture has transparent pixels.
func (p *Pic) Transparent() bool {
	for _, c := range p.Px {
		if c == None {
			return true
		}
	}
	return false
}

// Without: the picture with colour c transparent.
func (p *Pic) Without(c int8) *Pic {
	if c < 0 {
		return p
	}
	q := *p
	q.Px = append([]int8(nil), p.Px...)
	for i, v := range q.Px {
		if v == c {
			q.Px[i] = None
		}
	}
	return &q
}

// Corner: the colour that is in most corners (a picture without transparency: its background).
func (p *Pic) Corner() int8 {
	n := [16]int{}
	best := int8(0)
	for _, c := range []int8{p.At(0, 0), p.At(p.W-1, 0), p.At(0, p.H-1), p.At(p.W-1, p.H-1)} {
		if c >= 0 {
			if n[c]++; n[c] > n[best] {
				best = c
			}
		}
	}
	return best
}

// Dist: how different two colours look.
type Dist func(a, b int) int

// PalDist: the differences of a palette.
func PalDist(pal *c64.Palette) Dist {
	return func(a, b int) int {
		x, y := pal.Colors[a&15], pal.Colors[b&15]
		return c64.ColorDist(int(x>>16&255), int(x>>8&255), int(x&255), int(y>>16&255), int(y>>8&255), int(y&255))
	}
}
