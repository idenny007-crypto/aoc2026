package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			want: 6,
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

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			want: 0,
		},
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

func BenchmarkAB(b *testing.B) {
	x := map[int]bool{1: true}
	y := make(map[int]bool, 1000)
	for i := range 10000 {
		y[i] = true
	}
	for b.Loop() {
		intersect(x, y)
	}
}

func BenchmarkBA(b *testing.B) {
	x := map[int]bool{1: true}
	y := make(map[int]bool, 1000)
	for i := range 10000 {
		y[i] = true
	}
	for b.Loop() {
		intersect(y, x)
	}
}

func BenchmarkOne(b *testing.B) {
	x := map[int]bool{1: true}
	y := map[int]bool{1: true}
	for b.Loop() {
		intersect(x, y)
	}
}
