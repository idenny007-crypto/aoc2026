package util

import (
	"fmt"
	"strings"
)

func PrintCs(f map[P]bool) {
	var miX, maX, miY, maY int
	for v := range f {
		miX, maX, miY, maY = v.X, v.X, v.Y, v.Y
		break
	}
	for v := range f {
		miX, maX, miY, maY = min(v.X, miX), max(v.X, maX), min(v.Y, miY), max(v.Y, maY)
	}
	for y := miY; y <= maY; y++ {
		l := strings.Builder{}
		for x := miX; x <= maX; x++ {
			if f[P{X: x, Y: y}] {
				l.WriteByte('#')
			} else {
				l.WriteByte('.')
			}
		}
		fmt.Println(l.String())
	}
}
