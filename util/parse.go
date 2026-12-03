package util

import (
	"regexp"
	"strconv"
)

var intRe = regexp.MustCompile(`-?\d+`)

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
