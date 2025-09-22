package main

import (
	"reflect"
	"testing"
)

func TestMoveZeros(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "[0,1,0,3,12]",
			input:    []int{0, 1, 0, 3, 12},
			expected: []int{1, 3, 12, 0, 0},
		},
		{
			name:     "[3,2,5]",
			input:    []int{3, 2, 5},
			expected: []int{3, 2, 5},
		},
		{
			name:     "[0,1]",
			input:    []int{0, 1},
			expected: []int{1, 0},
		},
		{
			name:     "[1,0]",
			input:    []int{1, 0},
			expected: []int{1, 0},
		},
		{
			name:     "[0]",
			input:    []int{0},
			expected: []int{0},
		},
		{
			name:     "[]",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := make([]int, len(test.input))
			copy(input, test.input)

			MoveZeroes(input)

			if reflect.DeepEqual(input, test.expected) {
				t.Logf("Result: %v = %v", input, test.expected)
			} else {
				t.Errorf("Expected %v, got %v", test.expected, input)
			}
		})
	}
}
