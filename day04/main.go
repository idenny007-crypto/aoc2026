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

func cnt(s string) int {
	for l := 1; l < len(s); l++ {
		seen := make([]rune, l)
		conflict := false
		for i, x := range s {
			if x != '?' {
				il := i % l
				if seen[il] != 0 && seen[il] != x {
					conflict = true
					break
				}
				seen[il] = x
			}
		}
		if !conflict {
			return l
		}
	}
	return len(s)
}

func part1(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	c := 0
	for _, l := range lines {
		c += cnt(l)
	}
	return c
}

func part2(in string) int {
outer:
	for l := 1; l < len(in); l++ {
		seen := make([]rune, l)
		p := 0
		for _, x := range in {
			if x == '?' || x >= 'a' && x <= 'z' {
				if x != '?' {
					il := p % l
					if seen[il] != 0 && seen[il] != x {
						continue outer
					}
					seen[il] = x
				}
				p++
			}
		}
		return l
	}
	panic("too long")
}
