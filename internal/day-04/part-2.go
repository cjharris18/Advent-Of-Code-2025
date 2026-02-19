package day04

import (
	"aoc-2025/pkg/input"
)

func Part2() int64 {
	grid := input.ReadGridInput("inputs/day-04.txt")

	return SolvePart2(grid)
}

func findAccessible(grid [][]byte) [][2]int {
	var positions [][2]int
	dirs := input.Dirs8() // 8 adjacent positions

	for y, row := range grid {
		for x, cell := range row {
			if cell == '@' && input.CountNeighbours(grid, y, x, '@', dirs) < 4 {
				positions = append(positions, [2]int{y, x})
			}
		}
	}
	return positions
}

func SolvePart2(grid [][]byte) int64 {
	var total int64

	for {
		accessible := findAccessible(grid)
		if len(accessible) == 0 {
			break
		}

		for _, pos := range accessible {
			y, x := pos[0], pos[1]
			grid[y][x] = '.' // remove it.
		}

		total += int64(len(accessible))
	}

	return total
}
