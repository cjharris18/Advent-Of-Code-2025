package day02

import (
	"strconv"
	"strings"
)

// Used for Part 1.
func intPow(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

// Convenience helpers for int64 math.
func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// Digits count for positive numbers (input ranges are positive).
func digits(n int64) int {
	if n == 0 {
		return 1
	}
	d := 0
	for x := n; x > 0; x /= 10 {
		d++
	}
	return d
}

// Ceil division for positive int64 values: ceil(a / b).
func ceilDiv64(a, b int64) int64 {
	return (a + b - 1) / b
}

// Parse "start-end" from a line; same as Part 1.
func parseRange(line string) (int64, int64) {
	parts := strings.Split(line, "-")
	start, _ := strconv.ParseInt(parts[0], 10, 64)
	end, _ := strconv.ParseInt(parts[1], 10, 64)
	return start, end
}

// Divisors r ≥ 2 of L (Part 2 only logic).
func divisorsAtLeast2(L int) []int {
	var ds []int
	for r := 2; r <= L; r++ {
		if L%r == 0 {
			ds = append(ds, r)
		}
	}
	return ds
}
