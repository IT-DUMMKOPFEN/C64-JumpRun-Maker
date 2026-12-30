package sheet

import (
	"image/png"
	"os"
	"testing"

	"c64jumprun/internal/c64"
)

func pal() *c64.Palette { return &c64.Palettes[c64.FindPalette(c64.DefaultPalette)] }

func load(t *testing.T, name string) *Pic {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return Load(name, img, pal())
}

func TestSheets(t *testing.T) {
	d := PalDist(pal())
	for _, c := range []struct {
		name          string
		layout, multi int
		used          int
	}{{"robot1", Single, 1, 0}, {"hires", Single, 0, 0}, {"robot2", Double, 1, 0}, {"heroine2", Double, 1, 0}, {"worker2", Double, 1, 0}} {
		p := load(t, c.name)
		if got := Detect(p); got != c.layout {
			t.Errorf("%s: layout %d", c.name, got)
			continue
		}
		o := Options{Layout: c.layout, Multi: -1}
		fs := Figures(p, o, nil)
		if len(fs) != 84 {
			t.Fatalf("%s: %d figures", c.name, len(fs))
		}
		kinds := [5]int{}
		cut := 0
		for i, f := range fs {
			kinds[f.Skip]++
			if f.Cut {
				cut++
			}
			if f.Row < 20 && f.Row%2 == 0 && f.Skip != Mirror {
				t.Errorf("%s: figure %d is not known as mirrored (%d)", c.name, i, f.Skip)
			}
		}
		r := Convert(p, fs, o, d)
		t.Logf("%s: used %d empty %d mirrored %d same %d cut %d, %d sprites, colours %d changed %v mc %d %d", c.name, kinds[0], kinds[1], kinds[2], kinds[3], cut, len(r.Sprites), r.Colors, r.Changed, r.MC1, r.MC2)
		if cut > 0 || r.Changed || r.Multi != (c.multi == 1) || kinds[Mirror] != 40 {
			t.Errorf("%s: cut %d changed %v multi %v", c.name, cut, r.Changed, r.Multi)
		}
		// every figure put together again is the picture
		w, h := Size(o.Layout)
		for i, f := range fs {
			if f.Skip != Used {
				continue
			}
			got := map[[2]int]int{}
			for k, q := range f.Parts {
				s := &r.Sprites[r.First[i]+k]
				for y := 0; y < 21; y++ {
					for x := 0; x < 24; x++ {
						xx := x
						if s.Multi {
							xx /= 2
						}
						if v := s.Get(xx, y); v != 0 {
							got[[2]int{q[0] + x, q[1] + y}] = []int{0, int(s.Color), int(r.MC1), int(r.MC2)}[v]
						}
					}
				}
			}
			for y := f.Y; y < f.Y+h; y++ {
				for x := f.X; x < f.X+w; x++ {
					v, ok := got[[2]int{x, y}]
					if c := p.At(x, y); ok != (c >= 0) || ok && v != int(c) {
						t.Fatalf("figure %d differs at %d,%d: %d, want %d", i, x-f.X, y-f.Y, v, c)
					}
				}
			}
		}
	}
}

func TestCharSheets(t *testing.T) {
	d := PalDist(pal())
	var ps []*Pic
	for _, n := range []string{"stone", "wood", "ladder", "barrel", "terrain", "fan"} {
		p := load(t, n)
		ps = append(ps, p)
		out, a, b := Chars([]*Pic{p}, CharOptions{Multi: true, BG: 0}, d)
		w, h := Cells(p)
		if len(out[0]) != w*h {
			t.Errorf("%s: %d", n, len(out[0]))
		}
		t.Logf("%s %d×%d mc %d %d", n, w, h, a, b)
	}
	_, a, b := Chars(ps, CharOptions{Multi: true, BG: 0}, d)
	t.Logf("all: %d %d", a, b)
	if w, h := Cells(ps[5]); w != 24 || h != 4 {
		t.Error("the line with the palette is not left out")
	}
}
