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
	}
	return acc
}

func part2(_ string) int {
	return 2026
}
