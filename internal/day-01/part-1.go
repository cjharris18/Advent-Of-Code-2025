package day01

import (
	"aoc-2025/pkg/input"
	"fmt"
	"strconv"
	"strings"
)

func Part1() int {
	// Read input file for Day 1
	lines := input.ReadFile("inputs/day-01.txt")

	return SolvePart1(lines)
}

func SolvePart1(lines []string) int {

	var pointer int = 50
	var count int = 0

	for _, line := range lines {
		dir, dist, err := parseLine(line)

		if err != nil {
			panic(err)
		}

		switch dir {
		case "L":
			pointer -= dist
		case "R":
			pointer += dist
		default:
			panic(fmt.Sprintf("invalid direction: %s", dir))
		}

		// Wrap around 0–99
		pointer = (pointer + 100) % 100

		if pointer == 0 {
			count++
		}
	}

	return count
}

func parseLine(line string) (string, int, error) {
	direction := string(line[0])
	dist := line[1:]

	distance, err := strconv.Atoi(strings.TrimSpace(dist))

	if err != nil {
		return "", 0, err
	}

	return direction, distance, err
}
