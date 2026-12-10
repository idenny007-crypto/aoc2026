package main

import (
	_ "embed"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `...#..
......
F...F.
L..7..
......
...#..`,
			want: 290521,
		},
		{
			name: "e2",
			input: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			want: 1853455,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part1(tc.input)
			if got != tc.want {
				t.Errorf("part1(%s) = %d, want %d", tc.name, got, tc.want)
			}
		})
	}
}

var larger = `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `...#..
......
F...F.
L..7..
......
...#..`,
			want: 662985,
		},
		{
			name:  "e2",
			input: larger,
			want:  2663193,
		},
		/*		{
				name:  "full",
				input: input,
				want:  0,
			},*/
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part2(tc.input)
			if got != tc.want {
				t.Errorf("part2(%s) = %d, want %d", tc.name, got, tc.want)
			}
		})
	}
}

func BenchmarkPart2(b *testing.B) {
	Bench = true
	for b.Loop() {
		part2(larger)
	}
}
