package main

import (
	"aoc2026/util"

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
	c := 0
	for x := range lines {
		for y := range lines[x] {
			if lines[x][y] == '#' {
				for d := 1; d < len(lines[x])-y; d++ {
					if x+d >= len(lines) {
						break
					}
					if lines[x][y+d] == '#' && lines[x+d][y] == '#' && lines[x+d][y+d] == '#' {
						c++
					}
				}
			}
		}
	}
	return c
}

func part2(in string) int {
	t := util.AsToCs(strings.Split(strings.TrimRight(in, "\n"), "\n"), '#')
	util.PrintCs(t)
	c := 0
	for a := range t {
		for b := range t {
			if a != b {
				x, y, dx, dy := a.X, a.Y, b.X-a.X, b.Y-a.Y
				if t[util.P{X: x + dx - dy, Y: y + dy + dx}] &&
					t[util.P{X: x - dy, Y: y + dx}] {
					c++
				}
			}
		}
	}
	return c / 4
}
