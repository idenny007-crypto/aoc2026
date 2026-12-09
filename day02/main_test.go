package main

import "testing"

const example = `roygbv`

func TestPart1(t *testing.T) {
	want := 11
	if got := part1(example); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 32
	if got := part2(example); got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}
}
