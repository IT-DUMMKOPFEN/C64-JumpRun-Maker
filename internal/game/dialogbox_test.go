package game

import (
	"testing"

	"c64jumprun/internal/c64emu"
	"c64jumprun/internal/charmap"
)

// sys: the character of the C64 letters that screen cell x, y of the picture shows (by its pixels).
func (p *play) looksLike(x, y int, c byte) bool {
	want := p.p.SysCharset()[int(c)*8 : int(c)*8+8]
	for yy := 0; yy < 8; yy++ {
		var b byte
		for xx := 0; xx < 8; xx++ {
			if p.m.Pixels[(y*8+yy+35)*c64emu.ScreenW+x*8+xx+32]&15 != p.p.BG&15 {
				b |= 0x80 >> xx
			}
		}
		if b != want[yy] {
			return false
		}
	}
	return true
}

// The box in every place, size and HUD position, with the room beside it, and when the set of the
// map has no room for its letters.
func TestDialogBox(t *testing.T) {
	for _, full := range []bool{false, true} {
		for hud := HUDTop; hud <= HUDLeft; hud++ {
			for pos := 0; pos < DlgPlaces; pos++ {
				if full && pos%3 != 0 && pos != DlgFree {
					continue
				}
				p := Demo(DemoAction, pos%2 == 1, hud, 2, 2)
				p.Story[0] = "HELLO WORLD THIS IS A TEST.\nLINE TWO.\n? YES OR NO"
				p.Actions = append(p.Actions, Action{X: 5, Y: fhOf(hud) + 5, Kind: ActStory, N: 1})
				fw, fh := FieldSize(hud)
				d := &p.Dialog
				d.Pos, d.Centre = pos, pos == DlgTop
				d.X, d.Y = 3, fh-6
				d.Resize(20+pos, 6)
				d.SetFrame(pos%FrameKinds, 7, 1)
				p.fixDialog()
				if full { // 240 characters on the map
					for i := 0; i < 230; i++ {
						c := uint16(64 + i%192)
						if i >= 192 {
							c = uint16(i - 192)
						}
						p.Map.Chars[c][0] ^= byte(i)
						p.Map.Set(fw+i%fw, i/fw, c)
					}
				}
				q := startGame(t, p)
				q.m.RAM[q.n["pendst"]] = 1
				q.hold(0, 8)
				q.want("dialog", q.b("dlg"), 1)
				q.hold(0, 4)
				bx, by := p.DialogAt()
				fox, foy := FieldOrigin(hud)
				page := p.DialogPage(p.Story[0])
				for y := 0; y < d.H; y++ {
					for x := 0; x < d.W; x++ {
						if c := page[y*d.W+x]; !q.looksLike(fox+bx+x, foy+by+y, c) {
							q.shot("dlgbad")
							t.Fatalf("full %v hud %d place %d: cell %d,%d is not $%02x", full, hud, pos, x, y, c)
						}
					}
				}
				if hud == HUDBottom || hud == HUDRight {
					q.shot("dlg_" + map[bool]string{true: "f", false: ""}[full] + string(rune('0'+hud)) + string(rune('0'+pos)))
				}
				q.closeDialog()
			}
		}
	}
}

func fhOf(hud int) int { _, h := FieldSize(hud); return h }

// The characters 0..63 are the font of the game: old graphics there move, changed letters show in
// the HUD and the dialogs.
func TestReservedFont(t *testing.T) {
	p := New()
	if p.Map.Chars[1] != letter(1) || p.Map.Chars[63] != letter(63) || p.Map.Chars[64] != [8]byte{} {
		t.Fatal("no letters in a new game")
	}
	m := p.Map
	block := [8]byte{255, 129, 129, 129, 129, 129, 129, 255}
	m.Chars[5], m.Colors[5] = block, 7
	m.SetProp(5, PropWall)
	m.Set(3, 3, 5)
	m.Chars[64] = [8]byte{1}
	m.SetTileSize(1, 1)
	m.AddTile([]uint16{5})
	for i := 8; i < 11; i++ {
		m.Chars[i] = [8]byte{byte(i), 9}
	}
	m.Anims = []charmap.Anim{{Base: 8, Count: 3, Speed: 4}}
	m.Set(4, 3, 8)
	m.Set(5, 3, 2) // a letter on the map stays one
	p.DoorChar = 5
	p.reserveFont()
	c := m.At(3, 3)
	if c < 64 || m.Chars[c] != block || m.Colors[c] != 7 || m.Prop(c) != PropWall || m.Prop(5) != 0 || m.Chars[5] != letter(5) {
		t.Fatalf("character 5 → %d", c)
	}
	if m.Tiles[0][0] != c || uint16(p.DoorChar) != c || m.At(5, 3) != 2 {
		t.Fatal("block, door or letter")
	}
	b := m.At(4, 3)
	if b < 64 || m.Anims[0].Base != b || m.Chars[b+2] != [8]byte{10, 9} || m.Chars[8] != letter(8) {
		t.Fatalf("animation → %d", b)
	}
	m.Chars[1] = [8]byte{1, 2, 3}
	if s := p.SysCharset(); s[8] != 1 || s[129*8] != 254 {
		t.Fatal("the HUD does not show the letters")
	}
}
