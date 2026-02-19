package input

// Offset represents a relative movement in the grid (dy, dx).
type Offset struct{ Dy, Dx int }

// Predefined direction sets.
var (
	dirs8 = []Offset{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}
	dirs4 = []Offset{
		{-1, 0}, {1, 0}, {0, -1}, {0, 1},
	}
)

// Dirs8 returns a copy of the 8-direction offsets.
// Returning a copy prevents accidental modification by callers.
func Dirs8() []Offset {
	out := make([]Offset, len(dirs8))
	copy(out, dirs8)
	return out
}

// Dirs4 returns a copy of the 4-direction offsets.
func Dirs4() []Offset {
	out := make([]Offset, len(dirs4))
	copy(out, dirs4)
	return out
}

// InBounds checks whether (y,x) is valid for the given grid.
func InBounds(grid [][]byte, y, x int) bool {
	return y >= 0 && y < len(grid) &&
		x >= 0 && x < len(grid[y])
}

// CountNeighbours counts how many neighbours around (y,x) equal `symbol`,
func CountNeighbours(grid [][]byte, y, x int, symbol byte, dirs []Offset) int {
	count := 0
	for _, off := range dirs {
		ny := y + off.Dy
		nx := x + off.Dx
		if InBounds(grid, ny, nx) && grid[ny][nx] == symbol {
			count++
		}
	}
	return count
}
