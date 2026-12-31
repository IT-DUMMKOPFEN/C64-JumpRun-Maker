// Package charmap holds a character map project for the map editor: a hires
// character set (256 characters like one C64 set, or more like CharPad Pro,
// one colour per character), blocks of characters ("tiles", all of the same
// size) and a map made of characters. Blocks are stamped onto the map freely;
// when the project is saved as a CharPad file (.ctm) the map is cut into
// blocks again.
package charmap

import "fmt"

// Limits of a project.
const (
	SetChars   = 256   // characters of one C64 character set
	MaxChars   = 65536 // characters of a project (as in CharPad files)
	MaxTileDim = 16
	MaxMapDim  = 4096
)

// Project: one map with its character set and blocks.
type Project struct {
	Chars  [][8]byte // the pixels of each character; at least 256
	Colors []byte    // colour of each character (colour RAM, 0..15; multicolour: 8..15 = MC, colour 0..7)
	BG     byte      // $D021
	Border byte      // $D020
	Multi  bool      // multicolour project: characters with colour 8..15 show in multicolour
	MC1    byte      // $D022 (multicolour 1)
	MC2    byte      // $D023 (multicolour 2)

	TileW, TileH int        // size of a new block in characters (and of all that have none of their own)
	Tiles        [][]uint16 // block k: its characters, row by row (see TileSize)
	TileNames    []string   // name of each block (may be shorter than Tiles)
	TileFlags    []byte     // 8 flag bits of each block (may be shorter than Tiles)
	TileInfos    []TileInfo `json:",omitempty"` // colours, pictures 2 … 8 and door of each block (may be shorter than Tiles)

	W, H int      // map size in characters
	Map  []uint16 // character of each map cell, row by row
	// CellColors: own colour of each map cell (NoColor: that of its character); nil: none has one
	CellColors []byte `json:",omitempty"`
	Events     []byte // event layer: one byte per map cell (0 = none); nil when unused
	Empty      uint16 // character of empty cells (for new rows and padding)

	Anims []Anim // animated characters
	// ColAnims: characters whose colour changes
	ColAnims []ColAnim `json:",omitempty"`
	// CharFlags: 8 flag bits of each character (from CharPad;
	// the low 4 bits are the CharPad material).
	CharFlags []byte
	// Props: what a cell with this character is in the game (0 nothing; see package game)
	Props []byte `json:",omitempty"`
}

// Anim: a character that shows the pixels of Count characters from Base on, one after the
// other, Speed frames (1/50 s) each. The map uses the character Base.
type Anim struct {
	Base  uint16 `json:"base"`
	Count int    `json:"count"`
	Speed int    `json:"speed"`
}

// ColAnim: a character that takes the colours one after the other, Speed frames (1/50 s) each.
type ColAnim struct {
	Char   uint16 `json:"char"`
	Colors []byte `json:"colors"`
	Speed  int    `json:"speed"`
}

// MaxAnimColors: the most colours of a ColAnim.
const MaxAnimColors = 8

// ColAnimOf: the colour animation of character c (nil if none).
func (p *Project) ColAnimOf(c uint16) *ColAnim {
	for i := range p.ColAnims {
		if p.ColAnims[i].Char == c {
			return &p.ColAnims[i]
		}
	}
	return nil
}

// SetColAnim sets the colours of character c (fewer than 2: no animation).
func (p *Project) SetColAnim(c uint16, colors []byte, speed int) {
	var keep []ColAnim
	for _, a := range p.ColAnims {
		if a.Char != c {
			keep = append(keep, a)
		}
	}
	if len(colors) >= 2 {
		keep = append(keep, ColAnim{Char: c, Colors: append([]byte(nil), colors[:min(len(colors), MaxAnimColors)]...), Speed: clamp(speed, 1, 255)})
	}
	p.ColAnims = keep
}

// AnimColor: the colour character c shows at frame t (1/50 s).
func (p *Project) AnimColor(c uint16, t int) byte {
	if a := p.ColAnimOf(c); a != nil && len(a.Colors) > 0 {
		return a.Colors[(t/max(1, a.Speed))%len(a.Colors)]
	}
	if int(c) < len(p.Colors) {
		return p.Colors[c]
	}
	return 0
}

// New makes an empty project: 256 empty characters, light blue on blue.
func New(w, h, tw, th int) *Project {
	p := &Project{BG: 6, Border: 14, MC1: 11, MC2: 12, TileW: clamp(tw, 1, MaxTileDim), TileH: clamp(th, 1, MaxTileDim), Empty: 32}
	p.SetCount(SetChars)
	p.W, p.H = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	p.Map = make([]uint16, p.W*p.H)
	for i := range p.Map {
		p.Map[i] = p.Empty
	}
	return p
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// Prop: the property of character c.
func (p *Project) Prop(c uint16) byte {
	if int(c) < len(p.Props) {
		return p.Props[c]
	}
	return 0
}

// SetProp sets the property of character c.
func (p *Project) SetProp(c uint16, v byte) {
	if int(c) >= p.N() {
		return
	}
	for len(p.Props) <= int(c) {
		p.Props = append(p.Props, 0)
	}
	p.Props[c] = v
}

// N: the number of characters of the set.
func (p *Project) N() int { return len(p.Chars) }

// SetCount changes the size of the character set (at least 256); new characters are empty
// and light blue.
func (p *Project) SetCount(n int) {
	n = clamp(n, SetChars, MaxChars)
	for len(p.Chars) < n {
		p.Chars = append(p.Chars, [8]byte{})
		p.Colors = append(p.Colors, 14)
	}
	if len(p.Props) > n {
		p.Props = p.Props[:n]
	}
	for len(p.CharFlags) < len(p.Chars) {
		p.CharFlags = append(p.CharFlags, 0)
	}
	p.Chars, p.Colors, p.CharFlags = p.Chars[:n], p.Colors[:n], p.CharFlags[:n]
}

// Clone makes a deep copy (for undo).
func (p *Project) Clone() *Project {
	q := *p
	q.Chars = append([][8]byte(nil), p.Chars...)
	q.Colors = append([]byte(nil), p.Colors...)
	q.Map = append([]uint16(nil), p.Map...)
	q.CellColors = append([]byte(nil), p.CellColors...)
	q.TileInfos = make([]TileInfo, len(p.TileInfos))
	for i := range p.TileInfos {
		q.TileInfos[i] = p.TileInfos[i].clone()
	}
	q.Tiles = make([][]uint16, len(p.Tiles))
	for i, t := range p.Tiles {
		q.Tiles[i] = append([]uint16(nil), t...)
	}
	q.TileNames = append([]string(nil), p.TileNames...)
	q.TileFlags = append([]byte(nil), p.TileFlags...)
	if p.Events != nil {
		q.Events = append([]byte(nil), p.Events...)
	}
	q.Anims = append([]Anim(nil), p.Anims...)
	q.ColAnims = nil
	for _, a := range p.ColAnims {
		a.Colors = append([]byte(nil), a.Colors...)
		q.ColAnims = append(q.ColAnims, a)
	}
	q.CharFlags = append([]byte(nil), p.CharFlags...)
	q.Props = append([]byte(nil), p.Props...)
	return &q
}

// TileName and TileFlag: the name and flags of block k ("" and 0 when not set).
func (p *Project) TileName(k int) string {
	if k < len(p.TileNames) {
		return p.TileNames[k]
	}
	return ""
}

func (p *Project) TileFlag(k int) byte {
	if k < len(p.TileFlags) {
		return p.TileFlags[k]
	}
	return 0
}

// SetTileInfo sets name and flags of block k.
func (p *Project) SetTileInfo(k int, name string, flags byte) {
	for len(p.TileNames) <= k {
		p.TileNames = append(p.TileNames, "")
	}
	for len(p.TileFlags) <= k {
		p.TileFlags = append(p.TileFlags, 0)
	}
	p.TileNames[k], p.TileFlags[k] = name, flags
}

// AddTile appends a block (without name and flags) and returns its number.
func (p *Project) AddTile(t []uint16) int {
	p.Tiles = append(p.Tiles, t)
	return len(p.Tiles) - 1
}

// DeleteTile removes block k with its name and flags.
func (p *Project) DeleteTile(k int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	p.Tiles = append(p.Tiles[:k], p.Tiles[k+1:]...)
	if k < len(p.TileNames) {
		p.TileNames = append(p.TileNames[:k], p.TileNames[k+1:]...)
	}
	if k < len(p.TileFlags) {
		p.TileFlags = append(p.TileFlags[:k], p.TileFlags[k+1:]...)
	}
	if k < len(p.TileInfos) {
		p.TileInfos = append(p.TileInfos[:k], p.TileInfos[k+1:]...)
	}
}

// Event and SetEvent: the event layer.
func (p *Project) Event(x, y int) byte {
	if p.Events == nil || x < 0 || y < 0 || x >= p.W || y >= p.H {
		return 0
	}
	return p.Events[y*p.W+x]
}

func (p *Project) SetEvent(x, y int, v byte) {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return
	}
	if p.Events == nil {
		if v == 0 {
			return
		}
		p.Events = make([]byte, p.W*p.H)
	}
	p.Events[y*p.W+x] = v
}

// HasEvents: the event layer holds something.
func (p *Project) HasEvents() bool {
	for _, v := range p.Events {
		if v != 0 {
			return true
		}
	}
	return false
}

// AnimOf: the animation whose characters include c (nil if none).
func (p *Project) AnimOf(c uint16) *Anim {
	for i := range p.Anims {
		a := &p.Anims[i]
		if c >= a.Base && int(c) < int(a.Base)+a.Count {
			return a
		}
	}
	return nil
}

// AnimFrame: the character whose pixels character c shows at frame t (1/50 s).
func (p *Project) AnimFrame(c uint16, t int) uint16 {
	for i := range p.Anims {
		a := &p.Anims[i]
		if c == a.Base && a.Count > 1 {
			return a.Base + uint16((t/max(1, a.Speed))%a.Count)
		}
	}
	return c
}

// At returns the character of a map cell (Empty outside the map).
func (p *Project) At(x, y int) uint16 {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return p.Empty
	}
	return p.Map[y*p.W+x]
}

// Set changes a map cell; it takes the colour of the character (cells outside the map are ignored).
func (p *Project) Set(x, y int, c uint16) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.Map[y*p.W+x] = c
		if len(p.CellColors) == len(p.Map) {
			p.CellColors[y*p.W+x] = NoColor
		}
	}
}

// Stamp puts block k with its top left corner at (x, y).
func (p *Project) Stamp(k, x, y int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	w, _ := p.TileSize(k)
	ph := p.Phase(k, 0)
	for i, c := range ph.Cells {
		p.SetWith(x+i%w, y+i/w, c, ph.Colors[i])
	}
}

// Resize changes the map size; the map keeps its top left part, new cells are empty.
func (p *Project) Resize(w, h int) {
	w, h = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	m := make([]uint16, w*h)
	var ev, cc []byte
	if len(p.CellColors) == p.W*p.H {
		cc = make([]byte, w*h)
	}
	if p.Events != nil {
		ev = make([]byte, w*h)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m[y*w+x] = p.At(x, y)
			if cc != nil {
				cc[y*w+x] = p.CellColor(x, y)
			}
			if ev != nil {
				ev[y*w+x] = p.Event(x, y)
			}
		}
	}
	p.W, p.H, p.Map, p.Events, p.CellColors = w, h, m, ev, cc
}

// TileSize: the size of block k in characters.
func (p *Project) TileSize(k int) (w, h int) {
	if k >= 0 && k < len(p.TileInfos) {
		if in := &p.TileInfos[k]; in.W > 0 && in.H > 0 {
			return in.W, in.H
		}
	}
	return max(1, p.TileW), max(1, p.TileH)
}

// SetTileSize changes the size of new blocks; the blocks there keep theirs.
func (p *Project) SetTileSize(tw, th int) {
	for k := range p.Tiles {
		in := p.Info(k)
		in.W, in.H = p.TileSize(k)
	}
	p.TileW, p.TileH = clamp(tw, 1, MaxTileDim), clamp(th, 1, MaxTileDim)
}

// ResizeTile changes the size of block k; its pictures keep their top left part.
func (p *Project) ResizeTile(k, tw, th int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	tw, th = clamp(tw, 1, MaxTileDim), clamp(th, 1, MaxTileDim)
	ow, oh := p.TileSize(k)
	fit := func(ph TilePhase) TilePhase {
		n, c := make([]uint16, tw*th), blankColors(tw*th)
		for y := 0; y < th; y++ {
			for x := 0; x < tw; x++ {
				n[y*tw+x] = p.Empty
				if x < ow && y < oh {
					n[y*tw+x], c[y*tw+x] = ph.Cells[y*ow+x], ph.Colors[y*ow+x]
				}
			}
		}
		ph.Cells, ph.Colors = n, c
		return ph
	}
	in := p.Info(k)
	first := fit(p.Phase(k, 0))
	var more []TilePhase
	for i := range in.More {
		more = append(more, fit(p.Phase(k, i+1)))
	}
	p.Tiles[k], in.Colors = first.Cells, first.Colors
	in.More = more
	in.W, in.H = tw, th
}

// NewTile adds a block of the size of new blocks from the map area at (x, y).
func (p *Project) NewTile(x, y int) int { return p.NewTileOf(x, y, p.TileW, p.TileH) }

// NewTileOf adds a block from the map area at (x, y) with its colours (outside: empty) and returns
// its number.
func (p *Project) NewTileOf(x, y, tw, th int) int {
	tw, th = clamp(tw, 1, MaxTileDim), clamp(th, 1, MaxTileDim)
	t, c := make([]uint16, tw*th), blankColors(tw*th)
	for i := range t {
		t[i], c[i] = p.At(x+i%tw, y+i/tw), p.CellColor(x+i%tw, y+i/tw)
	}
	k := p.AddTileOf(tw, th, t)
	p.Info(k).Colors = c
	return k
}

// AddTileOf adds a block of tw × th characters.
func (p *Project) AddTileOf(tw, th int, cells []uint16) int {
	k := p.AddTile(cells)
	in := p.Info(k)
	in.W, in.H = tw, th
	return k
}

// oneSize: a copy whose blocks all have the most common size (CharPad files know only one); the
// others are left out.
func (p *Project) oneSize() *Project {
	count := map[[2]int]int{}
	best := [2]int{p.TileW, p.TileH}
	for k := range p.Tiles {
		w, h := p.TileSize(k)
		count[[2]int{w, h}]++
	}
	if len(p.Tiles) == 0 || len(count) == 1 && count[best] > 0 {
		return p
	}
	for k := range p.Tiles { // (in their order: the first of the most common ones)
		w, h := p.TileSize(k)
		if s := [2]int{w, h}; count[s] > count[best] {
			best = s
		}
	}
	q := p.Clone()
	for k := len(q.Tiles) - 1; k >= 0; k-- {
		if w, h := q.TileSize(k); w != best[0] || h != best[1] {
			q.DeleteTile(k)
		}
	}
	q.TileW, q.TileH = best[0], best[1]
	return q
}

// HighChar: the highest character used on the map or in a block.
func (p *Project) HighChar() int {
	hi := int(p.Empty)
	for _, c := range p.Map {
		hi = max(hi, int(c))
	}
	for _, t := range p.Tiles {
		for _, c := range t {
			hi = max(hi, int(c))
		}
	}
	for _, in := range p.TileInfos {
		for _, ph := range in.More {
			for _, c := range ph.Cells {
				hi = max(hi, int(c))
			}
		}
	}
	return hi
}

// UsedChars: the number of characters to save: the whole set (256 or more).
func (p *Project) UsedChars() int { return max(p.N(), p.HighChar()+1) }

// Wide: the project needs 16 bit character numbers (more than 256 characters in use).
func (p *Project) Wide() bool { return p.HighChar() >= SetChars }

// Pixel returns the colour (0..15) of map pixel (x, y).
func (p *Project) Pixel(x, y int) byte {
	c := p.At(x/8, y/8)
	return p.PixelIn(c, p.ColorOf(c, p.CellColor(x/8, y/8)), x&7, y&7)
}

// CharPixel returns the colour of pixel (x, y) of character c: hires, or in a multicolour
// project for a character with colour 8..15 one of background, MC1, MC2 and colour 0..7
// for each pair of pixels.
func (p *Project) CharPixel(c uint16, x, y int) byte { return p.FramePixel(c, c, x, y) }

func (p *Project) String() string {
	return fmt.Sprintf("map %d×%d, %d characters, %d blocks", p.W, p.H, p.UsedChars(), len(p.Tiles))
}

// commonChar: the character used most often on the map (the usual "empty" character).
func (p *Project) commonChar() uint16 {
	n := map[uint16]int{}
	best := uint16(0)
	for _, c := range p.Map {
		n[c]++
		if n[c] > n[best] {
			best = c
		}
	}
	return best
}

// CharFlag: the flags of character c.
func (p *Project) CharFlag(c uint16) byte {
	if int(c) < len(p.CharFlags) {
		return p.CharFlags[c]
	}
	return 0
}

// SetCharFlag sets the flags of character c.
func (p *Project) SetCharFlag(c uint16, f byte) {
	if int(c) < p.N() {
		for len(p.CharFlags) < p.N() {
			p.CharFlags = append(p.CharFlags, 0)
		}
		p.CharFlags[c] = f
	}
}

// BlockFlagsToChars gives every character the flags of the blocks it is used in (or-ed);
// characters in no block with flags keep theirs. Returns the number of characters changed.
func (p *Project) BlockFlagsToChars() int {
	acc := map[uint16]byte{}
	for k, t := range p.Tiles {
		f := p.TileFlag(k)
		if f == 0 {
			continue
		}
		for _, c := range t {
			acc[c] |= f
		}
	}
	n := 0
	for c, f := range acc {
		if c != p.Empty && p.CharFlag(c) != f {
			p.SetCharFlag(c, f)
			n++
		}
	}
	return n
}
