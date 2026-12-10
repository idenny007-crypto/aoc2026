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

func print(f [][]byte) {
	for _, row := range f {
		fmt.Println(string(row))
	}
}

func parse(in string) [][]byte {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	var f [][]byte
	f = append(f, make([]byte, len(lines)))
	f = append(f, make([]byte, len(lines)))
	for _, l := range lines {
		var c []byte
		c = append(c, []byte(l)...)
		f = append(f, c)
	}
	return f
}

func find(f [][]byte) ([][]util.P, map[util.P]bool) {
	var r [][]util.P
	var cr []util.P
	t := make(map[util.P]bool)
	for y, row := range f {
		if len(row) == 0 {
			r = append(r, cr)
			cr = nil
		}
		for x, cell := range row {
			if cell == '@' {
				cr = append(cr, util.P{X: x, Y: y})
			}
			if cell == 'S' {
				t[util.P{X: x, Y: y}] = true
			}
		}
	}
	r = append(r, cr)
	return r, t
}

type Q struct {
	p util.P
	d int
}

func bfs(f [][]byte, r util.P, t map[util.P]bool) int {
	q := []Q{{p: r, d: 0}}
	seen := map[util.P]bool{}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if seen[c.p] {
			continue
		}
		seen[c.p] = true
		for _, d := range []util.P{{X: -1, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: -1}, {X: 0, Y: 1}} {
			dx, dy := d.X, d.Y
			np := util.P{X: c.p.X + dx, Y: c.p.Y + dy}
			if t[np] {
				fmt.Println(c.d)
				return c.d + 1
			}
			if seen[np] {
				continue
			}
			if f[np.Y][np.X] == '.' {
				q = append(q, Q{p: np, d: c.d + 1})
			}
		}
	}
	panic("no path")
}

func part1(in string) int {
	f := parse(in)
	rss, t := find(f)
	print(f)
	fmt.Println(rss, t)
	m := 1
	for _, rs := range rss {
		s := 0
		for _, r := range rs {
			s += bfs(f, r, t)
		}
		m *= s
	}
	return m
}

func part2(in string) int {
	f := parse(in)
	return len(f)
}
