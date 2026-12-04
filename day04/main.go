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
		a := make([]rune, l)
		conflict := false
		for i, x := range s {
			if x != '?' && a[i%l] != 0 && a[i%l] != x {
				conflict = true
				break
			}
			if x != '?' {
				a[i%l] = x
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
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")

	l := strings.Builder{}
	for _, x := range lines {
		l.WriteString(x)
	}

	return cnt(l.String())
}
