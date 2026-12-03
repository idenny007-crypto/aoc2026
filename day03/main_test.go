package main

import "testing"

const e1 = `#.#.#
.....
#.#.#
.....
#.#.#`

const e2 = `#####
#####
#####
#####
#####`

func TestPart1(t *testing.T) {
	want := 5
	if got := part1(e1); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
	want = 30
	if got := part1(e2); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

const e3 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const e4 = `#######
#######
#######
#######
#######
#######
#######`

func TestPart2(t *testing.T) {
	want := 6
	if got := part2(e3); got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}

	want = 196
	if got := part2(e4); got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}

}
