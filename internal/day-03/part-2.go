package day03

import (
	"aoc-2025/pkg/input"
	"strings"
)

func Part2() int64 {
	lines := input.ReadFile("inputs/day-03.txt")
	return SolvePart2(lines)
}

func SolvePart2(lines []string) int64 {

	// Part two is basically just modularising my implementation for scalability.
	var sum int64 = 0
	batteries := 12

	for _, bank := range lines {

		str := strings.TrimSpace(bank)

		digits := SplitDigits(str)

		chosen_subsequence := LargestSubsequenceK(digits, batteries)

		sum += ConcatIntsToInt64(chosen_subsequence)
	}
	return sum
}

// LargestSubsequenceK returns the lexicographically largest subsequence
// of length k from the input digits, preserving order.
func LargestSubsequenceK(digits []int, k int) []int {
	n := len(digits)
	if k <= 0 || n == 0 || k > n {
		return nil
	}

	drop := n - k
	stack := make([]int, 0, n)

	for _, x := range digits {
		// Pop while beneficial and allowed
		for drop > 0 && len(stack) > 0 && stack[len(stack)-1] < x {
			stack = stack[:len(stack)-1]
			drop--
		}
		stack = append(stack, x)
	}

	// Ensure exactly k digits (stack may be longer if sequence is non-increasing)
	if len(stack) > k {
		stack = stack[:k]
	}
	return stack
}

// A helper function to take our 12 numbers and form the voltage.
func ConcatIntsToInt64(nums []int) int64 {
	var result int64
	for _, n := range nums {
		result = result*10 + int64(n)
	}
	return result
}
