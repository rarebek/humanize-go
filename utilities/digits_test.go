package utilities

import "testing"

func TestIntToDigits(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 2},
		{42, 2},
		{100, 3},
		{111, 3},
		{666, 3},
		{10000000, 8},
	}

	for _, tt := range tests {
		if IntToDigits(tt.n) != tt.want {
			t.Errorf("IntToDigits. for value %v expected %v, got %v", tt.n, tt.want, IntToDigits(tt.n))
		}
	}
}

func TestDigitsToDivider(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 1},
		{1, 1},
		{2, 10},
		{3, 100},
		{10, 1000000000},
	}

	for _, tt := range tests {
		if DigitsToDivider(tt.n) != tt.want {
			t.Errorf("DigitsToDivider. for value %v expected %v, got %v", tt.n, tt.want, DigitsToDivider(tt.n))
		}
	}
}

func TestIntTo3Chunks(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, []int{0}},
		{1, []int{1}},
		{100, []int{100}},
		{1000, []int{1, 0}},
		{1001, []int{1, 1}},
		{1000000, []int{1, 0, 0}},
		{1101000, []int{1, 101, 0}},
	}

	for _, tt := range tests {
		result := IntTo3Chunks(tt.n)

		if len(result) != len(tt.want) {
			t.Errorf("IntTo3Chunks. for value %v expected %v, got %v", tt.n, tt.want, IntTo3Chunks(tt.n))
		}

		for i := range result {
			if result[i] != tt.want[i] {
				t.Errorf("IntTo3Chunks. for value %v expected %v, got %v", tt.n, tt.want, IntTo3Chunks(tt.n))
			}
		}
	}
}
