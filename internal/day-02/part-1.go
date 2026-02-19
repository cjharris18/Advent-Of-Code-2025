package day02

import (
	"aoc-2025/pkg/input"
	"strconv"
	"strings"
)

func Part1() int {
	// Read input file for Day 2
	lines := input.ReadFileCommas("inputs/day-02.txt")

	return SolvePart1(lines)
}

func SolvePart1(lines []string) int {

	var incorrect_entries int = 0
	// loop through each entry.
	for _, l := range lines {
		parts := strings.Split(l, "-")
		// convert them to integers for numeric comparisons.
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		// get the length of start/end.
		minLen := len(parts[0])
		maxLen := len(parts[1])

		// Check all even digit lengths between minLen and maxLen
		for length := minLen; length <= maxLen; length++ {
			if length%2 != 0 {
				continue // Skip odd lengths as these can't be invalid.
			}

			halfLen := length / 2
			// Compute lower and upper bounds for the first half for efficiency.
			// Example: for halfLen = 2 → lowerHalf = 10, upperHalf = 100
			lowerHalf := intPow(10, halfLen-1)
			upperHalf := intPow(10, halfLen)

			// Generate candidates by repeating the first half twice
			for firstHalf := lowerHalf; firstHalf < upperHalf; firstHalf++ {
				candidateStr := strconv.Itoa(firstHalf) + strconv.Itoa(firstHalf)
				candidate, _ := strconv.Atoi(candidateStr)

				// Check if candidate falls within the current range
				if candidate >= start && candidate <= end {
					incorrect_entries += candidate
				}
			}
		}
	}

	return incorrect_entries
}
