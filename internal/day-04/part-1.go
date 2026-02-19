package day04

import (
	"aoc-2025/pkg/input"
)

func Part1() int64 {
	grid := input.ReadGridInput("inputs/day-04.txt")

	return SolvePart1(grid)
}

func SolvePart1(grid [][]byte) int64 {
	var total int64
	dirs := input.Dirs8() // 8 adjacent positions

	for y, row := range grid {
		for x, cell := range row {
			if cell == '@' {
				neighbours := input.CountNeighbours(grid, y, x, '@', dirs)
				if neighbours < 4 {
					total++
				}
			}
		}
	}
	return total
}
