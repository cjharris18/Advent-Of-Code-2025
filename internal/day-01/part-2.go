package day01

import (
	"aoc-2025/pkg/input"
)

func Part2() int {
	// Read input file for Day 1
	lines := input.ReadFile("inputs/day-01.txt")

	return SolvePart2(lines)
}

func SolvePart2(lines []string) int {
	var pointer int = 50
	var count int = 0

	for _, line := range lines {
		dir, dist, err := parseLine(line)
		if err != nil {
			panic(err)
		}

		step := 1
		if dir == "L" {
			step = -1
		}

		for i := 0; i < dist; i++ {
			pointer += step
			// Wrap around 0–99
			pointer = (pointer + 100) % 100

			if pointer == 0 {
				count++
			}
		}
	}

	return count
}
