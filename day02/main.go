package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")

	return len(lines)
}

func part2(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")

	return len(lines)
}
