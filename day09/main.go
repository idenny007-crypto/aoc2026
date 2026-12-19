package main

import (
	"aoc2026/util"
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

var Bench bool

func print(f [][]byte) {
	if Bench {
		return
	}
	for i := 2; i < len(f)-2; i++ {
		fmt.Println(string(f[i][2 : len(f[i])-2]))
	}
}

var empty int

func parse(in string) [][]byte {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	var f [][]byte
	f = append(f, make([]byte, len(lines)+4))
	f = append(f, make([]byte, len(lines)+4))
	for _, l := range lines {
		c := []byte("##")
		c = append(c, []byte(l)...)
		c = append(c, []byte("##")...)
		f = append(f, c)
	}
	f = append(f, make([]byte, len(lines)+4))
	f = append(f, make([]byte, len(lines)+4))
	empty = 0
	for _, row := range f {
		for _, cell := range row {
			if cell == '.' || cell == 'L' || cell == 'J' || cell == '7' || cell == 'F' || cell == '-' || cell == '|' {
				empty++
			}
		}
	}
	return f
}

var P = []struct {
	from []string
	to   []string
}{
	{
		from: []string{".D", "A?"},
		to:   []string{"J?", "??"},
	},
	{
		from: []string{"?C", "B."},
		to:   []string{"??", "?F"},
	},
	{
		from: []string{"C?", ".D"},
		to:   []string{"??", "7?"},
	},
	{
		from: []string{"B.", "?A"},
		to:   []string{"?L", "??"},
	},
	{
		from: []string{"B.D"},
		to:   []string{"?|?"},
	},
	{
		from: []string{"C", ".", "A"},
		to:   []string{"?", "-", "?"},
	},
	{
		from: []string{">.<"},
		to:   []string{"?-?"},
	},
	{
		from: []string{"V", ".", "^"},
		to:   []string{"?", "|", "?"},
	},
	{
		from: []string{"?V", ">."},
		to:   []string{"??", "?J"},
	},
	{
		from: []string{"V?", ".<"},
		to:   []string{"??", "L?"},
	},
	{
		from: []string{".<", "^?"},
		to:   []string{"F?", "??"},
	},
	{
		from: []string{">.", "?^"},
		to:   []string{"?7", "??"},
	},
}

// a is pattern, b is field
func eq(a, b byte) bool {
	if a == b {
		return true
	}
	switch a {
	case '?':
		return true
	case '.':
		return false
	case '>':
		return b == 'F' || b == '-' || b == 'L'
	case '<':
		return b == '7' || b == '-' || b == 'J'
	case 'V':
		return b == 'F' || b == '|' || b == '7'
	case '^':
		return b == 'L' || b == '|' || b == 'J'
	case 'A':
		return b == 0 || b == '#' || b == '7' || b == 'F' || b == '-'
	case 'B':
		return b == 0 || b == '#' || b == '7' || b == 'J' || b == '|'
	case 'C':
		return b == 0 || b == '#' || b == 'L' || b == 'J' || b == '-'
	case 'D':
		return b == 0 || b == '#' || b == 'L' || b == 'F' || b == '|'
	}
	panic("unknown " + string(a))
}

func match(f [][]byte, from []string, x, y int) bool {
	for dy, row := range from {
		for dx := range row {
			if !eq(row[dx], f[y+dy][x+dx]) {
				return false
			}
		}
	}
	return true
}

func legal(x, y int, f [][]byte, b byte) bool {
	if b == 'F' || b == '-' || b == 'L' {
		if eq('D', f[y][x+1]) {
			return false
		}
	}
	if b == '7' || b == '-' || b == 'J' {
		if eq('B', f[y][x-1]) {
			return false
		}
	}
	if b == 'F' || b == '|' || b == '7' {
		if eq('A', f[y+1][x]) {
			return false
		}
	}
	if b == 'L' || b == '|' || b == 'J' {
		if eq('C', f[y-1][x]) {
			return false
		}
	}
	if b == '7' || b == 'F' || b == '-' {
		if eq('V', f[y-1][x]) {
			return false
		}
	}
	if b == '7' || b == 'J' || b == '|' {
		if eq('<', f[y][x+1]) {
			return false
		}
	}
	if b == 'L' || b == 'J' || b == '-' {
		if eq('^', f[y+1][x]) {
			return false
		}
	}
	if b == 'L' || b == 'F' || b == '|' {
		if eq('>', f[y][x-1]) {
			return false
		}
	}
	return true
}

func replace(f [][]byte, to []string, x, y int) util.P {
	var np util.P
	for dy := range to {
		for dx := range to[dy] {
			if to[dy][dx] != '?' {
				if legal(x+dx, y+dy, f, to[dy][dx]) {
					f[y+dy][x+dx] = to[dy][dx]
					np = util.P{X: x + dx, Y: y + dy}
				}
				return np
			}
		}
	}
	return np
}

func matchReplace(f [][]byte, from []string, to []string, x, y int) util.P {
	match := match(f, from, x, y)
	var np util.P
	if match {
		np = replace(f, to, x, y)
	}
	return np
}

var cost = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func total(f [][]byte) int {
	tc := 0
	for i := 2; i < len(f)-2; i++ {
		for j := 2; j < len(f)-2; j++ {
			tc += totalP(util.P{X: j, Y: i}, f)
		}
	}
	return tc
}

func totalP(p util.P, f [][]byte) int {
	if c, ok := cost[f[p.Y][p.X]]; ok {
		return c * ((p.Y - 1) + (p.X-2)*1000)
	}
	return 0
}

var Z = util.P{X: 0, Y: 0}

// returns total added
func ensureP(p util.P, f [][]byte) int {
	t := 0
	s := p
	for s != Z {
		c := s
		t += totalP(c, f)
		s = Z
	outer:
		for dy := -2; dy < 2; dy++ {
			for dx := -2; dx < 2; dx++ {
				for _, p := range P {
					np := matchReplace(f, p.from, p.to, c.X+dx, c.Y+dy)
					if np != Z {
						s = np
						break outer
					}
				}
			}
		}
	}
	return t
}

func ensure(f [][]byte) {
	for y, row := range f {
		for x, cell := range row {
			if cell == '.' {
				ensureP(util.P{X: x, Y: y}, f)
			}
		}
	}
}

func part1(in string) int {
	f := parse(in)
	print(f)
	ensure(f)
	fmt.Println()
	print(f)
	return total(f)
}

var seen map[int]bool

func clone(f [][]byte) [][]byte {
	dst := make([][]byte, len(f))
	for i, row := range f {
		dst[i] = slices.Clone(row)
	}
	return dst
}

var M = map[byte]map[byte]struct {
	px int
	py int
	d  byte
}{
	'>': {
		'-': {px: 1, py: 0, d: '>'},
		'J': {px: 0, py: -1, d: '^'},
		'7': {px: 0, py: 1, d: 'V'},
	},
	'<': {
		'-': {px: -1, py: 0, d: '<'},
		'F': {px: 0, py: 1, d: 'V'},
		'L': {px: 0, py: -1, d: '^'},
	},
	'V': {
		'|': {px: 0, py: 1, d: 'V'},
		'J': {px: -1, py: 0, d: '<'},
		'L': {px: 1, py: 0, d: '>'},
	},
	'^': {
		'|': {px: 0, py: -1, d: '^'},
		'7': {px: -1, py: 0, d: '<'},
		'F': {px: 1, py: 0, d: '>'},
	},
}

type PD struct {
	p util.P
	d byte
}

/*
	var routeCache []map[int]struct {
		tx int
		ty int
		d  byte
		c  int
	}

var collect bool
*/
func routeP(sx, sy int, f [][]byte, been map[int]bool) byte {
	tx, ty := sx, sy
	var d byte
	switch f[sy][sx] {
	case '-':
	case '7':
	case 'J':
		d = byte('>')
	case '|':
	case 'L':
		d = byte('V')
	case 'F':
		d = byte('^')
	}
	c := 0
	for {
		c++
		if f[ty][tx] == '.' {
			return 'U'
		}
		ins := M[d][f[ty][tx]]
		if ins.d == 0 {
			return 'I'
		}
		tx, ty, d = tx+ins.px, ty+ins.py, ins.d
		if been != nil {
			been[tx*1000+ty] = true
		}
		been[1000*tx+ty] = true
		// found a cycle, return if full
		if tx == sx && ty == sy {
			if c == empty {
				if !Bench {
					fmt.Println("found")
				}
				print(f)
				return 'S'
			}
			return 'N'
		}
	}
}

func routed(f [][]byte) byte {
	been := make(map[int]bool, len(f)*len(f))
	for y, col := range f {
		for x, cell := range col {
			if been[x*1000+y] {
				continue
			}
			if cell == '-' || cell == '|' || cell == 'L' || cell == 'F' || cell == 'J' || cell == '7' {
				res := routeP(x, y, f, been)
				if res != 'U' {
					return res
				}
			}
		}
	}
	return 'U'
}

var dfsc = 0

func dfsP(p util.P, of [][]byte, tc int) (int, bool) {
	dfsc++
	if Bench && dfsc == 100000 {
		return -10, false
	}
	if dfsc%100000 == 0 {
		print(of)
		if !Bench {
			fmt.Println("DFS", dfsc)
		}
	}
	f := clone(of)
	ac := ensureP(p, f)
	t := ac + tc
	if seen[t] {
		return 0, false
	}
	seen[t] = true
	switch routed(f) {
	case 'S':
		return t, true
	case 'I':
	case 'N':
		return 0, false
	}
	for i, row := range f {
		for j, cell := range row {
			if cell == '.' {
				// left
				if eq('>', f[i][j-1]) {
					for _, x := range []byte{'-', '7', 'J'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				if eq('B', f[i][j-1]) {
					for _, x := range []byte{'|', 'L', 'F'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				// right
				if eq('<', f[i][j+1]) {
					for _, x := range []byte{'-', 'F', 'L'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				if eq('D', f[i][j+1]) {
					for _, x := range []byte{'|', 'J', '7'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				// down
				if eq('V', f[i-1][j]) {
					for _, x := range []byte{'|', 'L', 'J'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				if eq('C', f[i-1][j]) {
					for _, x := range []byte{'-', '7', 'F'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				// up
				if eq('^', f[i+1][j]) {
					for _, x := range []byte{'|', '7', 'F'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				if eq('A', f[i+1][j]) {
					for _, x := range []byte{'-', 'L', 'J'} {
						if legal(j, i, f, x) {
							f[i][j] = x
							t, ok := dfsP(util.P{X: j, Y: i}, f, t)
							if ok {
								return t, ok
							}
							f[i][j] = '.'
						}
					}
				}
				return -2, false
			}
		}
	}
	return -1, false
}

func dfs(f [][]byte) (int, bool) {
	t := total(f)
	for y, row := range f {
		for x, cell := range row {
			if cell == '.' {
				t, ok := dfsP(util.P{X: x, Y: y}, f, t)
				if ok {
					return t, ok
				}
			}
		}
	}
	return -5, false
}

func fill(x, y int, f [][]byte) int {
	s := []util.P{util.NewP(x, y)}
	seen := make(map[util.P]bool)
	n := 0
	for len(s) > 0 {
		c := s[len(s)-1]
		s = s[:len(s)-1]
		f[c.Y][c.X] = '*'
		n++
		for _, dp := range []util.P{{X: -1, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: -1}, {X: 0, Y: 1}} {
			np := util.NewP(c.X+dp.X, c.Y+dp.Y)
			if f[np.Y][np.X] == '.' && !seen[np] {
				s = append(s, np)
				seen[np] = true
			}
		}
	}
	return n
}

func count(f [][]byte) int {
	n := 0
	g := make(map[int]int)
	for y, row := range f {
		for x, cell := range row {
			if cell == '.' {
				s := fill(x, y, f)
				g[s] = g[s] + 1
				n++
			}
		}
	}
	fmt.Println("G", g)
	return n
}

func part2(in string) int {
	seen = make(map[int]bool)
	f := parse(in)
	// print(f)
	// fmt.Println(empty)
	ensure(f)
	// print(f)
	fmt.Println("count", count(clone(f)))
	/*
		r, ok := dfs(f)
		if !ok {
			fmt.Println("didn't solve")
		}
		//fmt.Println("DFS", dfsc)
		return r
	*/
	return 0
}
