package app

import (
	"image"
	"image/color"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/game"
	"c64jumprun/internal/sheet"
)

// Pictures for the short guides about the import: the films have no files, so they are drawn here.

// howPic draws a picture; dot gives the C64 colour of a pixel (-1: transparent).
func (a *App) howPic(name string, w, h int, dot func(x, y int) int) *sheet.Pic {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if c := dot(x, y); c >= 0 {
				v := a.pal.Colors[c&15]
				img.SetNRGBA(x, y, color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255})
			}
		}
	}
	return sheet.Load(name, img, a.pal)
}

// howSheet: four pictures of a figure of two sprites: the running figure of the example, legs and
// upper body put together.
func (a *App) howSheet() *sheet.Pic {
	p := a.ge.p
	h := &p.Hero
	legs, up := h.Poses[game.PoseRun], h.Poses[game.PoseUpperRun]
	top := 21 - h.Split
	return a.howPic("figure", 4*48, 42, func(x, y int) int {
		sx := x%48 - 12
		if sx < 0 || sx >= 24 {
			return -1
		}
		if n := len(up); n > 0 && y >= top && y < top+21 {
			if c := spriteDot(&p.Sprites[up[x/48%n]], p, sx, y-top); c >= 0 {
				return c
			}
		}
		if n := len(legs); n > 0 && y >= 21 {
			return spriteDot(&p.Sprites[legs[x/48%n]], p, sx, y-21)
		}
		return -1
	})
}

// spriteDot: the colour of a pixel of a sprite (-1: transparent).
func spriteDot(s *c64.Sprite, p *game.Project, x, y int) int {
	if !s.Multi {
		if s.Get(x, y) == 0 {
			return -1
		}
		return int(s.Color)
	}
	switch s.Get(x/2, y) {
	case 1:
		return int(s.Color)
	case 2:
		return int(p.SprMC1)
	case 3:
		return int(p.SprMC2)
	}
	return -1
}

// howTiles: a wall of bricks, 4 × 2 characters, with a line of its palette below.
func (a *App) howTiles() *sheet.Pic {
	m := a.ge.p.Map
	return a.howPic("wall", 32, 18, func(x, y int) int {
		if y >= 16 {
			return x / 8
		}
		sh := x
		if y/8 == 1 {
			sh += 8
		}
		switch {
		case y%8 == 7 || sh%16 >= 14:
			return int(m.MC1)
		case y%8 == 0:
			return 7
		}
		return int(m.MC2)
	})
}
