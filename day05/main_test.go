package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "e1",
			input: ``,
			want:  16,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part2(tc.input)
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
			name:  "e1",
			input: `[9] [*9] [/2] [1->9] [oct] [bksp]`,
			want:  39567867,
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
