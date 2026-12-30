package game

import "c64jumprun/internal/c64"

// --- Figures from a sheet of the sprite tool --------------------------------------------------------
//
// The tool draws 21 rows of 4 pictures: every movement to the left and to the right, climbing last.

// SheetRows, SheetCols: the size of such a sheet.
const (
	SheetRows = 21
	SheetCols = 4
)

// the rows looking to the right
const (
	rowStand = 1 + 2*iota
	rowRun
	rowRunShoot
	rowShoot
	rowDuck
	rowDuckShoot
	rowCrawl
	rowCrawlShoot
	rowJump
	rowFall
	rowClimb = 20
)

// SheetHero makes the pictures of a sheet the player. first: the sprite of every picture.
func (p *Project) SheetHero(first []int) {
	if len(first) != SheetRows*SheetCols {
		return
	}
	row := func(r int, cols ...int) []int {
		if len(cols) == 0 {
			cols = []int{0, 1, 2, 3}
		}
		var l []int
		for _, c := range cols {
			if v := first[r*SheetCols+c]; v >= 0 {
				l = append(l, v)
			}
		}
		return l
	}
	h := &p.Hero
	h.SetTall(false)
	h.Poses = [Poses][]int{}
	h.Poses[PoseStand] = row(rowStand)
	h.Poses[PoseRun] = row(rowRun)
	h.Poses[PoseRunAimSide] = row(rowRunShoot)
	h.Poses[PoseAimSide] = row(rowShoot)
	h.Poses[PoseDuck] = row(rowDuck)
	h.Poses[PoseDuckShoot] = row(rowDuckShoot)
	h.Poses[PoseCrawl] = row(rowCrawl)
	h.Poses[PoseJump] = row(rowJump, 1)
	h.Poses[PoseFall] = row(rowJump, 2)
	h.Poses[PoseDead] = row(rowFall)
	h.Poses[PoseClimb] = row(rowClimb)
	p.HeroSize()
}

// HeroSize: the body of a whole figure as high as its picture (one sprite or two).
func (p *Project) HeroSize() {
	h := &p.Hero
	if h.Tall {
		return
	}
	h.Height, h.Low, h.Step = 20, 15, 5
	if h.Pairs(p.Sprites) {
		h.Height, h.Low, h.Step = 36, 20, 8
	}
}

// SheetEnemy makes the running pictures of a sheet enemy type i.
func (p *Project) SheetEnemy(i int, first []int) {
	if len(first) != SheetRows*SheetCols || i < 0 || i >= len(p.Enemies) {
		return
	}
	e := &p.Enemies[i]
	e.clearFrames()
	e.Mirror, e.Size = true, SizeOne
	for k := 0; k < 3; k++ {
		if v := first[rowRun*SheetCols+k]; v >= 0 {
			e.SetPicture(p.Sprites, DirRight, k, v)
		}
	}
}

func (a *Actor) clearFrames() {
	for _, f := range []*[Dirs]Frames{&a.Frames, &a.Second, &a.Third, &a.Fourth} {
		for d := range f {
			f[d] = Frames{-1, -1, -1}
		}
	}
}

// SetPicture gives an enemy sprite v for a direction and phase; a figure of two sprites brings the
// second one with it and makes the enemy as large.
func (a *Actor) SetPicture(sp []c64.Sprite, d, k, v int) {
	if !IsPair(sp, v) {
		a.Frames[d][k] = v
		return
	}
	if sp[v].Pair == c64.PairOver {
		a.Size = SizeTall
		a.Frames[d][k], a.Second[d][k] = v+1, v
		return
	}
	a.Size = SizeLong
	a.Frames[d][k], a.Second[d][k] = v, v+1
}
