package main

import (
	"aoc2026/util"
	"cmp"
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

const AP = "acc plus"
const XM = "X minus"
const GT = "GT"
const LT = "LT"

type op struct {
	op   string
	x    int
	cond string
	c    int
}

func parse(in string) []op {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	var p []op
	for _, l := range lines {
		ls := strings.Split(l, " ")
		nums := util.AsToIs(l)
		var i op
		if ls[2] == "acc" {
			i.op = AP
			i.x = nums[0]
		} else {
			i.op = XM
			i.x = nums[0]
		}
		if len(nums) == 2 {
			i.c = nums[1]
			if last(ls, 2) == "<" {
				i.cond = LT
			} else {
				i.cond = GT
			}
		}
		p = append(p, i)
	}
	return p
}

func last(ss []string, n int) string {
	return ss[len(ss)-n]
}

func part1(in string) int {
	p := parse(in)
	acc := 2026
	for _, i := range p {
		switch i.cond {
		case LT:
			if acc >= i.c {
				continue
			}
		case GT:
			if acc <= i.c {
				continue
			}
		}
		switch i.op {
		case AP:
			acc = acc + i.x
		case XM:
			acc = i.x - acc
		}
		// fmt.Println(i, acc)
	}
	return acc
}

func part2literal(in string) int {
	p := parse(in)
	ans := map[int]bool{2026: true}
	for n := range p {
		i := p[len(p)-1-n]
		inp := make(map[int]bool, len(ans))
		for acc := range ans {
			switch i.cond {
			case "":
				switch i.op {
				case AP:
					// acc = inp + i.x
					inp[acc-i.x] = true
				case XM:
					// acc = i.x - inp
					inp[i.x-acc] = true
				}
			case GT:
				switch i.op {
				case AP:
					// acc = inp + i.x if inp > i.c
					if acc <= i.c {
						inp[acc] = true
					}
					if acc-i.x > i.c {
						inp[acc-i.x] = true
					}
				case XM:
					// acc = i.x - inp if inp > i.c
					if acc <= i.c {
						inp[acc] = true
					}
					if i.x-acc > i.c {
						inp[i.x-acc] = true
					}
				}
			case LT:
				switch i.op {
				case AP:
					// acc = inp + i.x if inp < i.c
					if acc >= i.c {
						inp[acc] = true
					}
					if acc-i.x < i.c {
						inp[acc-i.x] = true
					}
				case XM:
					// acc = i.x - inp if inp > i.c
					if acc >= i.c {
						inp[acc] = true
					}
					if i.x-acc < i.c {
						inp[i.x-acc] = true
					}
				}
			}
		}
		fmt.Println(len(p)-1-n, i, len(ans), "->", len(inp))
		ans = inp
	}
	return len(ans)
}

type interval struct {
	start int // inclusive
	end   int // inclusive
}

func sub(a, b int) int {
	if a == math.MinInt || b == math.MinInt {
		return math.MinInt
	}
	if a == math.MaxInt || b == math.MaxInt {
		return math.MaxInt
	}
	return a - b
}

func amx(i interval, a int) interval {
	return interval{start: sub(i.start, a), end: sub(i.end, a)}
}

func xma(i interval, a int) interval {
	return interval{end: sub(a, i.start), start: sub(a, i.end)}
}

func in(i interval, a int) bool {
	return i.start <= a && a <= i.end
}

func split(i interval, a int, t func(interval) interval) []interval {
	return []interval{
		t(interval{start: i.start, end: a - 1}),
		t(interval{start: a, end: i.end})}
}

func gt(i interval, a int) bool {
	return a < i.start
}

func lt(i interval, a int) bool {
	return i.end < a
}

func ge(i interval, a int) bool {
	return a <= i.start
}

func le(i interval, a int) bool {
	return i.end <= a
}

func join(is []interval) []interval {
	slices.SortFunc(is, func(a, b interval) int {
		return cmp.Compare(a.start, b.start)
	})
	r := []interval{}
	c := interval{}
	first := true
	for _, i := range is {
		if first {
			c = i
			first = false
			continue
		}
		if i.start == c.end+1 {
			c.end = i.end
		} else {
			r = append(r, c)
			c = i
		}
	}
	if !first {
		r = append(r, c)
	}
	return r
}

func transform(ans []interval, i op) []interval {
	var inp []interval
	for _, acc := range ans {
		switch i.cond {
		case "":
			switch i.op {
			case AP:
				// acc = inp + i.x
				// inp[acc-i.x] = true
				inp = append(inp, amx(acc, i.x))
			case XM:
				// acc = i.x - inp
				// inp[i.x-acc] = true
				inp = append(inp, xma(acc, i.x))
			}
		case GT:
			switch i.op {
			case AP:
				// acc = inp + i.x if inp > i.c
				if le(acc, i.c) {
					inp = append(inp, acc)
				}
				// if inp = acc - i.x > i.c then input could be acc - i.x
				if gt(amx(acc, i.x), i.c) {
					inp = append(inp, amx(acc, i.x))
				}
			case XM:
				// acc = i.x - inp if inp > i.c
				if le(acc, i.c) {
					inp = append(inp, acc)
				}
				if gt(xma(acc, i.x), i.c) {
					inp = append(inp, xma(acc, i.x))
				}
			}
		case LT:
			switch i.op {
			case AP:
				// acc = inp + i.x if inp < i.c
				if ge(acc, i.c) {
					inp = append(inp, acc)
				}
				if lt(amx(acc, i.x), i.c) {
					inp = append(inp, amx(acc, i.x))
				}
			case XM:
				// acc = i.x - inp if inp > i.c
				if ge(acc, i.c) {
					inp = append(inp, acc)
				}
				fmt.Println("LT/XM", xma(acc, i.x), i.c)
				if lt(xma(acc, i.x), i.c) {
					inp = append(inp, xma(acc, i.x))
				}
			}
		}
	}
	inp = join(inp)
	return inp
}

func printInterval(is []interval) {
	sb := strings.Builder{}
	s := 0
	for _, i := range is {
		l := i.end - i.start + 1
		s += l
		if l == 1 {
			fmt.Fprintf(&sb, "%d (1) ", i.start)
		} else {
			fmt.Fprintf(&sb, "%d-%d (%d) ", i.start, i.end, l)
		}
	}
	fmt.Println("total", s, sb.String())
}

func part2(input string) int {
	p := parse(input)
	ans := []interval{
		{start: 2026, end: 2026},
	}
	for n := range p {
		i := p[len(p)-1-n]
		ans = transform(ans, i)
		fmt.Println(len(p)-1-n, i)
		printInterval(ans)
	}
	fmt.Println("len", len(ans))
	s := 0
	for _, v := range ans {
		s += v.end - v.start + 1
	}
	return s
}

func printRange(n []int) {
	sb := strings.Builder{}
	c := 0
	st := 0
	for _, x := range n {
		if c == 0 {
			c = x
			st = x
			continue
		}
		if x == c+1 {
			c++
		} else if st == c {
			fmt.Fprintf(&sb, "%d (1) ", st)
			c = x
			st = x
		} else {
			fmt.Fprintf(&sb, "%d-%d (%d) ", st, c, c-st+1)
			c = x
			st = x
		}
	}
	if st == c {
		fmt.Fprintf(&sb, "%d (1) ", st)
	} else {
		fmt.Fprintf(&sb, "%d-%d (%d) ", st, c, c-st+1)
	}
	fmt.Println("total", len(n), sb.String())
}

func test(in string) int {
	start := []int{412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
		448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
		478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507}
	printRange(start)
	p := parse(in)
	for n, i := range p {
		res := make(map[int]bool)
		for _, acc := range start {
			switch i.cond {
			case LT:
				if acc >= i.c {
					res[acc] = true
					continue
				}
			case GT:
				if acc <= i.c {
					res[acc] = true
					continue
				}
			}
			switch i.op {
			case AP:
				acc = acc + i.x
			case XM:
				acc = i.x - acc
			}
			res[acc] = true
		}
		start = make([]int, 0)
		for k := range res {
			start = append(start, k)
		}
		slices.Sort(start)
		fmt.Println(n, i)
		printRange(start)
	}
	return part2(in)
}

// [412], [415, 416], [421, 422, 423, 424], [429, 430], [433], [438], [441, 442], [447,
// 448, 449, 450], [455, 456], [459, 460], [463, 464], [469, 470, 471, 472], [477,
// 478], [481], [486], [489, 490], [495, 496, 497, 498], [503, 504], [507], len=18
