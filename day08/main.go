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

func parse(in string) (string, int, int) {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	fmt.Println(lines)
	p := strings.Split(lines[0], " ")[1]
	s := util.AtoI(strings.Split(lines[1], " ")[2])
	l := util.AtoI(strings.Split(lines[2], " ")[2])
	return p, s, l
}

func buildTo(p string, d int) string {
	sb := strings.Builder{}
	sb.WriteString(p)
	n := 1
	c := 0
	for len(sb.String()) < d {
		// fmt.Println(sb.String())
		for i := 0; i < n; i++ {
			sb.WriteByte(sb.String()[c+n-i-1])
		}
		c++
		n++
	}
	return sb.String()
}

func part1(in string) string {
	p, s, l := parse(in)

	r := buildTo(p, s+l+1)

	return r[s-1 : s+l-1]
}

func part2(in string) string {
	p, s0, l0 := parse(in)
	sb := strings.Builder{}
	r := buildTo(p, 1000)

	l := l0

	for l > 0 {
		s := s0 + 100000000000000
		for s >= len(r) {
			n := 1
			cl := len(p)
			for cl < s {
				cl += n
				n++
			}
			s = n + cl - s
		}
		sb.WriteByte(r[s-2])
		l--
		s0++
	}
	return sb.String()
}
