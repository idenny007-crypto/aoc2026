package main

import (
	"aoc2026/util"
	_ "embed"
	"fmt"
	"math"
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
	start int // not inclusive
	end   int // inclusive
	count int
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

func sin(i interval, a int) interval {
	return interval{start: sub(i.start, a), end: sub(i.end, a), count: i.count}
}

func sni(i interval, a int) interval {
	return interval{start: sub(a, i.start), end: sub(a, i.end), count: i.count}
}

func in(i interval, a int) bool {
	return i.start < a && a <= i.end
}

func split(i interval, a int, t func(interval) interval) []interval {
	return []interval{
		t(interval{start: i.start, end: a, count: i.count}),
		t(interval{start: a, end: i.end, count: i.count})}
}

func gt(i interval, a int) bool {
	return a >= i.end
}

func lt(i interval, a int) bool {
	return a < i.start
}

func part2(input string) int {
	p := parse(input)
	ans := []interval{
		{start: math.MinInt, end: 2026, count: 1},
		{start: 2027, end: math.MaxInt, count: 0},
	}
	for n := range p {
		i := p[len(p)-1-n]
		var inp []interval
		for _, acc := range ans {
			switch i.cond {
			case "":
				switch i.op {
				case AP:
					// acc = inp + i.x
					// inp[acc-i.x] = true
					inp = append(inp, sin(acc, i.x))
				case XM:
					// acc = i.x - inp
					// inp[i.x-acc] = true
					inp = append(inp, sni(acc, i.x))
				}
			case GT:
				switch i.op {
				case AP:
					// acc = inp + i.x if inp > i.c
					if in(acc, i.c) { // need to split maybe
						if acc.count != 0 {
							inp = append(inp, split(acc, i.c, func(ii interval) interval { return sin(ii, i.x) })...)
						}
					} else if gt(acc, i.c) {
						acc.count *= 2
						inp = append(inp, sin(acc, i.x))
					}
				case XM:
					// acc = i.x - inp if inp > i.c
					if in(acc, i.c) { // need to split maybe
						if acc.count != 0 {
							inp = append(inp, split(acc, i.c, func(ii interval) interval { return sni(ii, i.x) })...)
						}
					} else if gt(acc, i.c) {
						acc.count *= 2
						inp = append(inp, sni(acc, i.x))
					}
				}
			case LT:
				switch i.op {
				case AP:
					// acc = inp + i.x if inp < i.c
					if in(acc, i.c) { // need to split maybe
						if acc.count != 0 {
							inp = append(inp, split(acc, i.c, func(ii interval) interval { return sin(ii, i.x) })...)
						}
					} else if lt(acc, i.c) {
						acc.count *= 2
						inp = append(inp, sin(acc, i.x))
					}
				case XM:
					// acc = i.x - inp if inp > i.c
					if in(acc, i.c) { // need to split maybe
						if acc.count != 0 {
							inp = append(inp, split(acc, i.c, func(ii interval) interval { return sni(ii, i.x) })...)
						}
					} else if lt(acc, i.c) {
						acc.count *= 2
						inp = append(inp, sni(acc, i.x))
					}
				}
			}
		}
		fmt.Println(len(p)-1-n, i, ans, "->", inp)
		ans = inp
	}
	fmt.Println("len", len(ans))
	s := 0
	for _, v := range ans {
		s += v.count
	}
	return s
}

// [412], [415, 416], [421, 422, 423, 424], [429, 430], [433], [438], [441, 442], [447,
// 448, 449, 450], [455, 456], [459, 460], [463, 464], [469, 470, 471, 472], [477,
// 478], [481], [486], [489, 490], [495, 496, 497, 498], [503, 504], [507], len=18
