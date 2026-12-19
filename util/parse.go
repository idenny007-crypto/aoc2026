package util

import (
	"regexp"
	"strconv"
)

var intRe = regexp.MustCompile(`-?\d+`)

// AtoI picks the foirst number from the string.
func AtoI(s string) int {
	return AsToIs(s)[0]
}

// AsToIs extracts all integers (including negatives) from a string,
// regardless of what separates them.
func AsToIs(s string) []int {
	matches := intRe.FindAllString(s, -1)
	res := make([]int, len(matches))
	for i, m := range matches {
		n, err := strconv.Atoi(m)
		if err != nil {
			panic(err)
		}
		res[i] = n
	}
	return res
}

// A point in 2D space.
type P struct {
	X int
	Y int
}

func NewP(x, y int) P {
	return P{X: x, Y: y}
}

// AsToCs takes an array of strings and converts it into a map of coordinates for a given byte value.
func AsToCs(f []string, c byte) map[P]bool {
	m := make(map[P]bool)
	for y := range f {
		for x := range f[y] {
			if f[y][x] == c {
				m[P{x, y}] = true
			}
		}
	}
	return m
}
