package main

import (
	_ "embed"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`,
			want: 3545,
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
			input: `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`,
			want: 40,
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

func TestTest(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "e1",
			input: `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`,
			want: 40,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := test(tc.input)
			if got != tc.want {
				t.Errorf("part2(%s) = %d, want %d", tc.name, got, tc.want)
			}
		})
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		name  string
		input []interval
		want  []interval
	}{
		{
			name:  "empty",
			input: []interval{},
			want:  []interval{},
		},
		{
			name:  "one",
			input: []interval{{start: 2385, end: 2385}},
			want:  []interval{{start: 2385, end: 2385}},
		},
		{
			name:  "two, conseq",
			input: []interval{{start: 2385, end: 2385}, {start: 2386, end: 2386}},
			want:  []interval{{start: 2385, end: 2386}},
		},
		{
			name:  "two, gap",
			input: []interval{{start: 2385, end: 2385}, {start: 2387, end: 2387}},
			want:  []interval{{start: 2385, end: 2385}, {start: 2387, end: 2387}},
		},
		{
			name:  "three,gap or not, gap",
			input: []interval{{start: 2385, end: 2385}, {start: 2387, end: 2387}, {start: 2388, end: 2388}},
			want:  []interval{{start: 2385, end: 2385}, {start: 2387, end: 2388}},
		},
		{
			name:  "three, not or gap",
			input: []interval{{start: 2385, end: 2385}, {start: 2386, end: 2386}, {start: 2388, end: 2388}},
			want:  []interval{{start: 2385, end: 2386}, {start: 2388, end: 2388}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := join(tc.input)
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(interval{})); diff != "" {
				t.Errorf("join(%s) = %v, (-want +got):\n%s", tc.name, got, diff)
			}
		})
	}
}

func TestTransform(t *testing.T) {
	tests := []struct {
		name  string
		i     op
		input []interval
		want  []interval
	}{
		{
			name:  "empty",
			i:     op{op: AP, x: 1},
			input: []interval{},
			want:  []interval{},
		},
		{
			name:  "plus one",
			i:     op{op: AP, x: 1},
			input: []interval{{start: 2385, end: 2385}},
			want:  []interval{{start: 2384, end: 2384}},
		},
		{
			name:  "extend",
			i:     op{op: XM, x: 4769, cond: LT, c: 2385},
			input: []interval{{start: 2385, end: 2385}},
			want:  []interval{{start: 2384, end: 2385}},
		},
		{
			name:  "2to3",
			i:     op{op: XM, x: 4765, cond: LT, c: 2382},
			input: []interval{{start: 2384, end: 2385}},
			want:  []interval{{start: 2380, end: 2380}, {start: 2384, end: 2385}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := transform(tc.input, tc.i)
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(interval{})); diff != "" {
				t.Errorf("transform(%s) = %v, (-want +got):\n%s", tc.name, got, diff)
			}
		})
	}
}
