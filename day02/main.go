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

const f = "roygbv"

func md(s string) int {
	d := 0
	for _, x := range s {
		for {
			d++
			if f[d%6] == byte(x) {
				break
			}
		}
	}
	return d
}

func part1(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	return md(lines[0])
}

func part2(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	l := lines[0]
	m := make(map[rune]int)
	for _, x := range l {
		m[x] = m[x] + 1
	}
	s := strings.Builder{}
	for _, x := range "rvbgyo" {
		for range m[x] {
			s.WriteRune(x)
		}
	}
	return md(s.String())
}
