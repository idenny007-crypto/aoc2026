package main

import (
	"aoc2026/util"
	_ "embed"
	"fmt"
	"hash/fnv"
	"maps"
	"strings"

	"github.com/rogpeppe/generic/heap"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func print(f [][]byte, t map[util.P]bool, rs map[util.P]bool) {
	for y, row := range f {
		sb := strings.Builder{}
		for x, cell := range row {
			if rs[util.NewP(x, y)] {
				sb.WriteByte('R')
			} else if t[util.NewP(x, y)] {
				sb.WriteByte('*')
			} else {
				sb.WriteByte(cell)
			}
		}
		fmt.Println(sb.String())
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
	print(f, nil, nil)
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

type QH struct {
	ps []util.P        // current robot locations
	p  string          // current path
	t  map[util.P]bool // visited nodes
}

func parse2(in string) [][][]byte {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	var ff [][][]byte
	var f [][]byte
	for _, l := range lines {
		if len(l) == 0 {
			ff = append(ff, f)
			f = make([][]byte, 0)
		} else {
			f = append(f, []byte(l))
		}
	}
	ff = append(ff, f)
	return ff
}

func signature(ps []util.P) uint64 {
	h := fnv.New64a()
	for _, p := range ps {
		h.Write([]byte{byte(p.X), byte(p.Y)})
	}
	return h.Sum64()
}

func getH(a QH, h map[util.P]int) int {
	m := 0
	for _, x := range a.ps {
		m = max(h[x], m)
	}
	return m
}

func astar(f [][]byte, s []util.P, h map[util.P]int) string {
	q := heap.New([]QH{{ps: s, t: make(map[util.P]bool)}}, func(a, b QH) bool {
		// return len(a.p)+getH(a, h) < len(b.p)+getH(b, h)
		ha, hb := getH(a, h), getH(b, h)
		la, lb := len(a.p), len(b.p)
		if la+ha == lb+hb {
			return la > lb
		}
		return la+ha < lb+hb
	}, nil)

	seen := map[uint64]bool{}
	mql := 1
	cnt := 0
	for q.Len() > 0 {
		mql = max(mql, q.Len())
		cnt++
		c := q.Pop()
		rm := make(map[util.P]bool, len(c.ps))
		for _, p := range c.ps {
			rm[p] = true
		}
		ch := getH(c, h)
		fmt.Println("TH=", len(c.p)+ch, "P=", c.p, "H=", ch)
		print(f, c.t, rm)
		// heuristic at zero means all robots are at their targets.
		if ch == 0 {
			fmt.Println("QL", q.Len(), " max(QL)", mql, "cnt", cnt)
			return c.p
		}
		hash := signature(c.ps)
		if seen[hash] {
			continue
		}
		seen[hash] = true
		// URLD
		for k, d := range map[byte]util.P{'L': {X: -1, Y: 0}, 'R': {X: 1, Y: 0}, 'U': {X: 0, Y: -1}, 'D': {X: 0, Y: 1}} {
			dx, dy := d.X, d.Y
			np := make([]util.P, len(c.ps))
			ct := []util.P{}
			for i, p := range c.ps {
				nx, ny := p.X+dx, p.Y+dy
				if f[ny][nx] == '#' {
					np[i] = p
				} else {
					np[i] = util.P{X: nx, Y: ny}
					ct = append(ct, np[i])
				}
			}
			if seen[signature(np)] {
				continue
			}
			t := maps.Clone(c.t)
			for _, nt := range ct {
				t[nt] = true
			}
			path := strings.Builder{}
			path.WriteString(c.p)
			path.WriteByte(k)
			q.Push(QH{ps: np, p: path.String(), t: t})
		}
	}
	panic("didn't find")
}

func bfsH(f [][]byte, s util.P, h map[util.P]int) {
	q := []Q{{p: s, d: 0}}

	seen := map[util.P]bool{}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if seen[c.p] {
			continue
		}
		seen[c.p] = true
		h[c.p] = c.d
		for _, d := range []util.P{{X: -1, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: -1}, {X: 0, Y: 1}} {
			dx, dy := d.X, d.Y
			np := util.P{X: c.p.X + dx, Y: c.p.Y + dy}
			if seen[np] {
				continue
			}
			if f[np.Y][np.X] != '#' {
				q = append(q, Q{p: np, d: c.d + 1})
			}
		}
	}
}

func buildH(f [][]byte) map[util.P]int {
	_, t := find(f)
	h := make(map[util.P]int, len(f)*len(f[0]))
	for ts := range t {
		bfsH(f, ts, h)
	}
	return h
}

func part2(in string) int {
	ff := parse2(in)
	for n, f := range ff {
		fmt.Println("field", n)
		print(f, nil, nil)
	}
	m := 1
	for n, f := range ff {
		h := buildH(f)
		r, _ := find(f)
		s := astar(f, r[0], h)
		fmt.Println(n, s)
		m *= len(s)
	}
	return m
}
