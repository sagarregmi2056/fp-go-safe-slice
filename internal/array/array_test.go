package array

import (
	"reflect"
	"testing"
)

func TestSlice(t *testing.T) {
	tests := []struct {
		name      string
		low, high int
		input     []int
		expected  []int
	}{
		{"Valid range", 2, 5, []int{1, 2, 3, 4, 5, 6}, []int{3, 4, 5}},
		{"High exceeds length", 2, 5, []int{1, 2}, []int{}},
		{"Negative low index", -1, 3, []int{1, 2, 3, 4, 5, 6}, []int{1, 2, 3}},
		{"Nil slice", -1, 3, nil, []int{}},
		{"Empty non-nil slice", 0, 1, []int{}, []int{}},
		{"Low equals high", 2, 2, []int{1, 2, 3}, []int{}},
		{"Low equals length", 3, 3, []int{1, 2, 3}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Correct generics usage
			slicer := Slice[[]int, int](tt.low, tt.high)
			result := slicer(tt.input)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Slice(%d, %d)(%v) = %v; want %v", tt.low, tt.high, tt.input, result, tt.expected)
			}
		})
	}
}
