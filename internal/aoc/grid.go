package aoc

type Point struct{ X, Y int }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

var (
	Up    = Point{0, -1}
	Down  = Point{0, 1}
	Left  = Point{-1, 0}
	Right = Point{1, 0}

	Dirs4 = []Point{Up, Right, Down, Left}
	Dirs8 = []Point{Up, {1, -1}, Right, {1, 1}, Down, {-1, 1}, Left, {-1, -1}}
)

type Grid struct {
	Cells         [][]byte
	Width, Height int
}

func ParseGrid(s string) Grid {
	lines := Lines(s)
	cells := make([][]byte, len(lines))
	for i, l := range lines {
		cells[i] = []byte(l)
	}
	return Grid{Cells: cells, Width: len(cells[0]), Height: len(cells)}
}

func (g Grid) InBounds(p Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < g.Width && p.Y < g.Height
}

func (g Grid) At(p Point) byte { return g.Cells[p.Y][p.X] }

func (g Grid) Set(p Point, b byte) { g.Cells[p.Y][p.X] = b }

// Find returns the first point holding b, scanning row by row.
func (g Grid) Find(b byte) (Point, bool) {
	for y, row := range g.Cells {
		for x, c := range row {
			if c == b {
				return Point{x, y}, true
			}
		}
	}
	return Point{}, false
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
