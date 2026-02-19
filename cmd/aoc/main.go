package main

import (
	day01 "aoc-2025/internal/day-01"
	day02 "aoc-2025/internal/day-02"
	day03 "aoc-2025/internal/day-03"
	day04 "aoc-2025/internal/day-04"
	"flag"
	"fmt"
	"log"
)

func main() {
	day := flag.Int("day", 1, "Day number (1-12)")
	part := flag.Int("part", 1, "Part number (1 or 2)")
	flag.Parse()

	switch {
	case *day == 1 && *part == 1:
		fmt.Println(day01.Part1())
	case *day == 1 && *part == 2:
		fmt.Println(day01.Part2())
	case *day == 2 && *part == 1:
		fmt.Println(day02.Part1())
	case *day == 2 && *part == 2:
		fmt.Println(day02.Part2())
	case *day == 3 && *part == 1:
		fmt.Println(day03.Part1())
	case *day == 3 && *part == 2:
		fmt.Println(day03.Part2())
	case *day == 4 && *part == 1:
		fmt.Println(day04.Part1())
	case *day == 4 && *part == 2:
		fmt.Println(day04.Part2())
	default:
		log.Fatalf("Day %d Part %d not implemented yet", *day, *part)
	}
}
