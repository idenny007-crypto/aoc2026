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

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		{
			name: "e2",
			input: `#######
#######
#######
#######
#######
#######
#######`,
			want: 196,
		},
		{
			name: "asym",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		{
			name: "turned",
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: 6,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part2(tc.input)
			if got != tc.want {
				t.Errorf("part2() = %d, want %d", got, tc.want)
			}
		})
	}
}
