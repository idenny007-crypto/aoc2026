package main

import (
	"aoc2026/util"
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

// [oct] [*7] [4] [0->3] [9] [*6] [1->9] [/3] [bksp]
func n4(s string) (string, string) {
	if s == "0" {
		return "4", "[4]"
	}
	if len(s) == 4 {
		return s, "[4-]"
	}
	return s + "4", "[4]"
}
func n9(s string) (string, string) {
	if s == "0" {
		return "9", "[9]"
	}
	if len(s) == 4 {
		return s, "[4-]"
	}
	return s + "9", "[9]"
}
func m7(s string) (string, string) {
	i := util.AsToIs(s)[0]
	r := strconv.Itoa(i * 7)
	if len(r) > 4 {
		return s, "[*7-]"
	}
	return r, "[*7]"
}
func m6(s string) (string, string) {
	i := util.AsToIs(s)[0]
	r := strconv.Itoa(i * 6)
	if len(r) > 4 {
		return s, "[*6-]"
	}
	return r, "[*6]"
}
func c03(s string) (string, string) {
	sb := strings.Builder{}
	for _, x := range s {
		if x == '0' {
			sb.WriteByte('3')
		} else {
			sb.WriteRune(x)
		}
	}
	return sb.String(), "[0->3]"
}
func c19(s string) (string, string) {
	// fmt.Println("c19 ", s)
	sb := strings.Builder{}
	for _, x := range s {
		if x == '1' {
			sb.WriteByte('9')
		} else {
			sb.WriteRune(x)
		}
	}
	return sb.String(), "[1->9]"
}
func d3(s string) (string, string) {
	// fmt.Println("d3 ", s)
	i := util.AsToIs(s)[0]
	return strconv.Itoa(i / 3), "[/3]"
}
func b(s string) (string, string) {
	// fmt.Println("b ", s)
	if len(s) == 1 {
		return "0", "[bksp]"
	}
	return s[0 : len(s)-1], "[bksp]"
}
func oct(s string) (string, string) {
	// fmt.Println("oct ", s)
	i := util.AsToIs(s)[0]
	if i == 0 {
		return "0", "[oct]"
	}
	var r []byte
	for i > 0 {
		r = append(r, byte(i%8+'0'))
		i /= 8
	}
	sb := strings.Builder{}
	for i := len(r) - 1; i >= 0; i-- {
		sb.WriteByte(r[i])
	}
	res := sb.String()
	if len(res) > 4 {
		return s, "[oct-]"
	}
	return res, "[oct]"
}

// test
func m9(s string) (string, string) {
	i := util.AsToIs(s)[0]
	r := strconv.Itoa(i * 9)
	if len(r) > 4 {
		return s, "[*9-]"
	}
	return r, "[*9]"
}
func d2(s string) (string, string) {
	i := util.AsToIs(s)[0]
	return strconv.Itoa(i / 2), "[/2]"
}

// [oct] [*7] [4] [0->3] [9] [*6] [1->9] [/3] [bksp]
//  0     1    2   3     4    5    6     7     8

func dfs(m []func(string) (string, string), d int, ns map[int]bool, s string, t string) {
	if d == 0 {
		r := util.AsToIs(s)[0]
		if !ns[r] {
			fmt.Printf("%d: %q\n", r, t)
			ns[r] = true
		}
		return
	}

	for _, f := range m {
		n, c := f(s)
		dfs(m, d-1, ns, n, t+c)
	}
}

func part1(_ string) int {
	m := []func(string) (string, string){oct, m7, n4, c03, n9, m6, c19, d3, b}
	// test: [9] [*9] [/2] [1->9] [oct] [bksp]
	//        0   1    2    3      4      5
	// m := []func(string) (string, string){n9, m9, d2, c19, oct, b}
	ns := make(map[int]bool)
	dfs(m, 3, ns, "0", "")
	s := 0
	for x := range ns {
		fmt.Printf("%d ", x)
		s += x
	}
	return s
}

func parse(s string) []func(string) (string, string) {
	var m []func(string) (string, string)
	fmt.Println(s)
	//	re := regexp.MustCompile(`(\[[^]]+\] ?)+`)
	for _, k := range strings.Split(s, " ") {
		if k == "[bksp]" {
			m = append(m, b)
		} else if k == "[oct]" {
			m = append(m, oct)
		} else if len(k) == 3 {

		}
	}
	return m
}

func bfs(m []func(string) (string, string), ns map[int]bool) {
	q := []int{0}

	for len(q) > 0 {
		var c int
		c, q = q[0], q[1:]
		if ns[c] {
			continue
		}
		ns[c] = true
		for _, f := range m {
			n, _ := f(strconv.Itoa(c))
			ni := util.AsToIs(n)[0]
			if !ns[ni] {
				q = append(q, ni)
			}
		}
	}
}

func part2(in string) int {
	m := parse(in)
	// m := []func(string) (string, string){oct, m7, n4, c03, n9, m6, c19, d3, b}
	// test: [9] [*9] [/2] [1->9] [oct] [bksp]
	//        0   1    2    3      4      5
	// m := []func(string) (string, string){n9, m9, d2, c19, oct, b}
	ns := make(map[int]bool)
	bfs(m, ns)
	s := 0
	for x := range ns {
		s += x
	}
	return s
}
