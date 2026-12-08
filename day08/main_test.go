package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "e1",
			input: `Seed: abcde
Password start: 60
Password length: 8`,
			want: "dceacbed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part1(tc.input)
			if got != tc.want {
				t.Errorf("part1(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "e1",
			input: `Seed: abcde
Password start: 60
Password length: 8`,
			want: "edebcaac",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part2(tc.input)
			if got != tc.want {
				t.Errorf("part2(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
