package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	data := []struct {
		size      int
		lenResult int
	}{
		{size: 0, lenResult: 0},
		{size: 1, lenResult: 1},
		{size: -1, lenResult: 0},
		{size: 100_000, lenResult: 100_000},
	}
	for _, d := range data {
		result := generateRandomElements(d.size)
		if len(result) != d.lenResult {
			t.Errorf("failed to generate a sequence, length result = %d", len(result))
		}
	}
}

func TestMaxinum(t *testing.T) {
	tests := []struct {
		num []int
		exp int
	}{
		{num: []int{}, exp: 0},
		{num: []int{1, 2, 3, 4, 5}, exp: 5},
		{num: []int{2, 4, 3, 1, 5}, exp: 5},
		{num: []int{-2, -4, -3, -1, -5}, exp: 0},
		{num: []int{5}, exp: 0},
	}

	for _, tt := range tests {
		result := maximum(tt.num)
		if result != tt.exp {
			t.Errorf("couldn't find the maximum value, expected = %d, found = %d", tt.exp, result)
		}
	}
}
