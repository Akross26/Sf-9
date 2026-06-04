package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size     int
		expected int
	}{
		{0, 0},
		{-10, 0},
		{1, 1},
		{100, 100},
	}

	for _, test := range tests {
		result := generateRandomElements(test.size)

		if len(result) != test.expected {
			t.Errorf(
				"generateRandomElements(%d): expected length %d, got %d",
				test.size,
				test.expected,
				len(result),
			)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"many elements", []int{1, 5, 3, 10, 2}, 10},
		{"equal elements", []int{7, 7, 7}, 7},
		{"sorted", []int{1, 2, 3, 4, 5}, 5},
	}

	for _, test := range tests {
		result := maximum(test.numbers)

		if result != test.expected {
			t.Errorf(
				"%s: expected %d, got %d",
				test.name,
				test.expected,
				result,
			)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{42}, 42},
		{"small slice", []int{1, 5, 3, 10, 2}, 10},
		{"large slice", []int{5, 12, 7, 99, 18, 24, 65, 1, 77}, 99},
	}

	for _, test := range tests {
		result := maxChunks(test.numbers)

		if result != test.expected {
			t.Errorf(
				"%s: expected %d, got %d",
				test.name,
				test.expected,
				result,
			)
		}
	}
}
