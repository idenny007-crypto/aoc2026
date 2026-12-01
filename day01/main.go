package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	m := make(map[int]int, len(lines))
	for _, l := range lines {
		x, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		m[x] = m[x] + 1
	}
	a, b, c := 0, 0, 0
	ca, cb, cc := 0, 0, 0
	for k, v := range m {
		if v > ca {
			ca, cb, cc = v, ca, cb
			a, b, c = k, a, b
		} else if v > cb {
			cb, cc = v, cb
			b, c = k, b
		} else if v > cc {
			cc = v
			c = k
		}
	}
	return a * b * c
}

func part2(in string) int {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	m := make(map[int]int, len(lines))
	for _, l := range lines {
		x, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		m[x] = m[x] + 1
	}
	a, b, c := 0, 0, 0
	ca, cb, cc := 10000000, 1000000, 1000000
	for k, v := range m {
		if v < ca {
			ca, cb, cc = v, ca, cb
			a, b, c = k, a, b
		} else if v < cb {
			cb, cc = v, cb
			b, c = k, b
		} else if v < cc {
			cc = v
			c = k
		}
	}
	return a * b * c
}
