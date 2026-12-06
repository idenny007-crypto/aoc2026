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

func intersect(a, b map[int]bool) map[int]bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	r := make(map[int]bool)
	for x := range a {
		if b[x] {
			r[x] = true
		}
	}
	return r
}

func makeField(in string) [][]int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	// Parse
	g := make(map[int]map[int]bool, len(lines)*len(lines))
	for _, l := range lines {
		fs := strings.Split(l, "-")
		origin, targets := util.AtoI(fs[0]), util.AsToIs(fs[1])
		if _, ok := g[origin]; !ok {
			g[origin] = make(map[int]bool)
		}
		for _, x := range targets {
			if _, ok := g[x]; !ok {
				g[x] = make(map[int]bool)
			}
			g[origin][x] = true
			g[x][origin] = true
		}
	}
	// Split into  node types, find corner.
	corners := make(map[int]bool)
	sides := make(map[int]bool)
	internal := make(map[int]bool)
	var corner int
	for node, neiList := range g {
		switch len(neiList) {
		case 2:
			corners[node] = true
			corner = node
		case 3:
			sides[node] = true
		case 4:
			internal[node] = true
		default:
			panic("node")
		}
	}
	side := len(sides)/4 + 2
	fmt.Println("corner", corner, "side", side)
	// Create matrix
	f := make([][]int, side)
	for i := range f {
		f[i] = make([]int, side)
	}
	// Track alsredy determined nodes.
	seen := make(map[int]bool)
	f[0][0] = corner
	seen[corner] = true

	// Fill top and left sides.
	for i := 1; i < len(f[0]); i++ {
		for x := range g[f[0][i-1]] {
			if !internal[x] && !seen[x] {
				f[0][i] = x
				seen[x] = true
				break
			}
		}
		for x := range g[f[i-1][0]] {
			if !internal[x] && !seen[x] {
				f[i][0] = x
				seen[x] = true
				break
			}
		}
	}
	// Fill the rest of the damn matrix.
	for i := 1; i < len(f); i++ {
		for j := 1; j < len(f[i]); j++ {
			c := intersect(g[f[i][j-1]], g[f[i-1][j]])
			for x := range c {
				if !seen[x] {
					f[i][j] = x
					seen[x] = true
					break
				}
			}
		}
	}
	return f
}

func part1(in string) int {
	f := makeField(in)
	return f[len(f)/2][len(f)/2]
}

func part2(in string) int {
	// Solve manually
	fmt.Println("part2")
	f := makeField(in)
	for i := range f {
		for j, v := range f[i] {
			if v == 1 || v == 2 || v == 3 || v == 2026 {
				fmt.Println(v, ":", i, j)
			}
		}
	}
	return 0
}
