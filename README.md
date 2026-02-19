# Advent of Code 2025 Solutions

As part of learning Go, I undertook some of the Advent of Code challenges for 2025. This year the competiton went down to 12 challenges over 24.

## Repo Structure

- `cmd\aoc` - the directory containing `main.go`.
- `inputs` - containing the challenge inputs, using `day-XX.txt` naming.
- `internal` - containing the code for each individual code:
    - `internal\day-XX` - the code for each individual challenge, split into the related part.
- `pkg/input` - help functions used across the challenges to read the input.
- `go.mod`  - define the go module properties.

## Example Usage
```
go run .\cmd\aoc\main.go --day 1 --part 1
```
`main.go` takes two arguments, the day and the part(1/2). If a day or part has not been implemented, then this is printed to the terminal.

## Build the Program
If you wish to build the program, use the below syntax:

```
go build -o aoc ./cmd/aoc
```