package input

import (
	"fmt"
	"os"
	"strings"
)

// ReadFile reads a file and returns its lines as a slice of strings
func ReadFile(path string) []string {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func ReadFileCommas(path string) []string {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), ",")
}

func ReadGridInput(path string) [][]byte {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	// Normalize line endings and trim leading/trailing newlines
	s := string(content)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.Trim(s, "\n")

	lines := strings.Split(s, "\n")
	grid := make([][]byte, 0, len(lines))

	for _, line := range lines {
		if len(line) == 0 {
			// skip empty lines
			continue
		}
		grid = append(grid, []byte(line))
	}

	return grid
}

// This exists purely for debugging purposes.
func PrintGrid(grid [][]byte) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}
