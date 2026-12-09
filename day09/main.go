package main

import (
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
	for i := 2; i < len(f)-2; i++ {
		fmt.Println(string(f[i][2 : len(f[i])-2]))
	}
}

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
	return f
}

// a is pattern, b is field
func eq(a, b byte) bool {
	return a == b ||
		a == '?' ||
		a == '#' && b == '0' ||
		a == '>' && (b == 'F' || b == '-' || b == 'L') ||
		a == '<' && (b == '7' || b == '-' || b == 'J') ||
		a == 'V' && (b == 'F' || b == '|' || b == '7') ||
		a == '^' && (b == 'L' || b == '|' || b == 'J') ||
		a == 'A' && (b == 0 || b == '#' || b == '7' || b == 'F' || b == '-') ||
		a == 'B' && (b == 0 || b == '#' || b == '7' || b == 'J' || b == '|') ||
		a == 'C' && (b == 0 || b == '#' || b == 'L' || b == 'J' || b == '-') ||
		a == 'D' && (b == 0 || b == '#' || b == 'L' || b == 'F' || b == '|')
}

var P = []struct {
	from []string
	to   []string
}{
	{
		from: []string{"?C", "B."},
		to:   []string{"??", "?F"},
	},
	{
		from: []string{"C?", ".D"},
		to:   []string{"??", "7?"},
	},
	{
		from: []string{".D", "A?"},
		to:   []string{"J?", "??"},
	},
	{
		from: []string{"B.", "?A"},
		to:   []string{"?L", "??"},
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

	{
		from: []string{"?V?", "B.D"},
		to:   []string{"???", "?|?"},
	},
	{
		from: []string{"B.D", "?^?"},
		to:   []string{"?|?", "???"},
	},
	{
		from: []string{"?C", ">.", "?A"},
		to:   []string{"??", "?-", "??"},
	},
	{
		from: []string{"C?", ".<", "A?"},
		to:   []string{"??", "-?", "??"},
	},

	{
		from: []string{"B.D"},
		to:   []string{"?|?"},
	},
	{
		from: []string{"C", ".", "A"},
		to:   []string{"?", "-", "?"},
	},
}

func matchReplace(f [][]byte, from []string, to []string, x, y int) bool {
	match := true
	for dy := range from {
		for dx := range from[dy] {
			if !eq(from[dy][dx], f[y+dy][x+dx]) {
				match = false
				break
			}
		}
	}
	if match {
		for dy := range to {
			for dx := range to[dy] {
				if to[dy][dx] != '?' {
					f[y+dy][x+dx] = to[dy][dx]
				}
			}
		}
	}
	return match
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
			if c, ok := cost[f[i][j]]; ok {
				tc += c * ((i - 1) + (j-2)*1000)
			}
		}
	}
	return tc
}

func part1(in string) int {
	f := parse(in)
	print(f)
	changed := true
	for changed {
		changed = false
		for _, p := range P {
			for row := 1; row < len(f)-2; row++ {
				for col := 1; col < len(f)-2; col++ {
					if matchReplace(f, p.from, p.to, col, row) {
						changed = true
					}
				}
			}
		}
		fmt.Println()
		print(f)
	}
	return total(f)
}

func part2(in string) int {
	return 0
}
