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
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	c := 0
	for x := range lines {
		for y := range lines[x] {
			if lines[x][y] == '#' {
				for dx := 0; dx < len(lines)-x; dx++ {
					for dy := 1; dy < len(lines[x])-y; dy++ {
						if lines[x+dx][y+dy] == '#' {
							if y+dy+dx < len(lines[x]) && x+dx-dy < len(lines) &&
								x+dx-dy >= 0 && x-dy >= 0 {
								if lines[x+dx-dy][y+dy+dx] == '#' && lines[x-dy][y+dx] == '#' {
									c++
								}
							}
						}
					}
				}
			}
		}
	}
	return c
}
