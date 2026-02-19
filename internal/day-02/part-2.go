package day02

import (
	"aoc-2025/pkg/input"
)

func Part2() int64 {
	lines := input.ReadFileCommas("inputs/day-02.txt")
	return SolvePart2(lines)
}

func SolvePart2(lines []string) int64 {
	// This solution uses some shared functions to stop repeated code from Part1.
	var total int64 = 0

	for _, line := range lines {
		start, end := parseRange(line)

		// to stop duplicates, use a set structure.
		seen := make(map[int64]struct{})

		// same logic as part one.
		minL := digits(start)
		maxL := digits(end)

		for L := minL; L <= maxL; L++ {
			// Limit to numbers with exactly L digits.
			lowL := max64(start, int64(intPow(10, L-1)))
			highL := min64(end, int64(intPow(10, L))-1)
			if lowL > highL {
				continue
			}

			// Consider ALL r >= 2 that divide L.
			for _, r := range divisorsAtLeast2(L) {
				// Block length (the repeated chunk) must be an integer.
				blockLen := L / r

				// Repetition multiplier:
				// K = (10^L - 1) / (10^blockLen - 1)
				// So candidate = h * K, where h is the block with exactly blockLen digits.
				denom := int64(intPow(10, blockLen)) - 1
				K := (int64(intPow(10, L)) - 1) / denom // exact division

				// Bound the block h by the range [lowL..highL] mapped through K:
				// lowL <= h*K <= highL => ceil(lowL/K) <= h <= floor(highL/K)
				hMin := ceilDiv64(lowL, K)
				hMax := highL / K

				// Enforce that h is exactly blockLen digits with NO leading zero.
				hDigitMin := int64(intPow(10, blockLen-1))
				hDigitMax := int64(intPow(10, blockLen)) - 1

				// Intersect the bounds.
				Hlo := max64(hMin, hDigitMin)
				Hhi := min64(hMax, hDigitMax)
				if Hlo > Hhi {
					continue
				}

				// Generate candidates for this (L, r) and sum once per candidate.
				for h := Hlo; h <= Hhi; h++ {
					cand := h * K
					if _, dup := seen[cand]; dup {
						continue // Prevent double-count across different (L, r).
					}
					// add the key to the set.
					seen[cand] = struct{}{}
					total += cand
				}
			}
		}
	}

	return total
}
