package jump

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// ART=<file.png>: all figures, enlarged.
func TestSheet(t *testing.T) {
	s := makeSheet()
	if len(s.pics) > 126 {
		t.Fatalf("%d sprites, 126 fit", len(s.pics))
	}
	t.Log(len(s.pics), "sprites", s.first)
	path := os.Getenv("ART")
	if path == "" {
		return
	}
	cols := []color.RGBA{{0x70, 0x6d, 0xeb, 255}, {0xc4, 0x6c, 0x71, 255}, {0x55, 0xa0, 0x49, 255}, {0, 0, 0, 255}}
	const z, n = 4, 12
	im := image.NewRGBA(image.Rect(0, 0, n*26*z, (len(s.pics)/n+1)*23*z))
	for i, p := range s.pics {
		for y := 0; y < 21*z; y++ {
			for x := 0; x < 24*z; x++ {
				im.Set(i%n*26*z+x, i/n*23*z+y, cols[p[y/z][x/z/2]])
			}
		}
	}
	f, _ := os.Create(path)
	png.Encode(f, im)
	f.Close()
}
