package day03

import (
	"aoc-2025/pkg/input"
	"strings"
)

func Part1() int64 {
	lines := input.ReadFile("inputs/day-03.txt")
	return SolvePart1(lines)
}

func SolvePart1(lines []string) int64 {
	var sum int64

	for _, bank := range lines {
		s := strings.TrimSpace(bank)

		d := SplitDigits(s)

		// Left digit: must be before last index
		bestLeftIndex, bestLeft := FindLargestBeforeLast(d)

		// Right digit: can be anywhere in the suffix after bestLeftIndex,
		// including the last element
		suffix := d[bestLeftIndex+1:]

		// Ignore indexRight with _, only keep the value
		_, bestRight := FindLargestInRange(suffix, 0, len(suffix))

		sum += int64(bestLeft*10 + bestRight)
	}

	return sum
}

func SplitDigits(s string) []int {
	digits := make([]int, len(s))
	for i, r := range s {
		digits[i] = int(r - '0')
	}
	return digits
}

// FindLargestBeforeLast returns the largest digit and its earliest index among indices [0 .. len(d)-2].
// This ensures the left digit has at least one element after it.
func FindLargestBeforeLast(d []int) (int, int) {
	bestNum := -1
	bestIdx := -1
	for i := 0; i < len(d)-1; i++ { // note the -1: stop at N-2
		if d[i] > bestNum {
			bestNum = d[i]
			bestIdx = i
			if bestNum == 9 {
				break
			}
		}
	}
	return bestIdx, bestNum
}

// FindLargestInRange returns the largest digit and its index in d[start:end).
// Use end=len(d) to include the last element.
func FindLargestInRange(d []int, start, end int) (int, int) {
	bestNum := -1
	bestIdx := -1
	for i := start; i < end; i++ { // inclusive of the last element via end=len(d)
		if d[i] > bestNum {
			bestNum = d[i]
			bestIdx = i
			if bestNum == 9 {
				break
			}
		}
	}
	return bestIdx, bestNum
}
