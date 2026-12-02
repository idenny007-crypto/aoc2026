package main

import "testing"

const example = `
`

func TestPart1(t *testing.T) {
	want := 0
	if got := part1(example); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 0
	if got := part2(example); got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}
}
