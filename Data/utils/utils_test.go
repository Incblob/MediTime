package utils

import "testing"

func TestWeightedSelectionDeterministicWeights(t *testing.T) {
	tests := []struct {
		name    string
		weights []int
		want    int
	}{
		{name: "first weight only", weights: []int{1, 0}, want: 0},
		{name: "second weight only", weights: []int{0, 1}, want: 1},
		{name: "middle weight only", weights: []int{0, 2, 0}, want: 1},
		{name: "later weight only", weights: []int{0, 0, 1, 0}, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range 100 {
				if got := WeightedSelection(tt.weights); got != tt.want {
					t.Fatalf("WeightedSelection(%v) = %d, want %d", tt.weights, got, tt.want)
				}
			}
		})
	}
}

func TestWeightedSelectionUsesWeightRatio(t *testing.T) {
	const (
		trials = 100_000
		want0  = trials / 4
		margin = trials / 40 // 2.5%
	)

	count0 := 0
	for range trials {
		if WeightedSelection([]int{1, 3}) == 0 {
			count0++
		}
	}

	if count0 < want0-margin || count0 > want0+margin {
		t.Fatalf("index 0 selected %d/%d times; want approximately %d", count0, trials, want0)
	}
}

func TestWeightedSelectionPanicsWithoutPositiveWeight(t *testing.T) {
	tests := []struct {
		name    string
		weights []int
	}{
		{name: "empty weights", weights: []int{}},
		{name: "all zero weights", weights: []int{0, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("WeightedSelection(%v) did not panic", tt.weights)
				}
			}()

			WeightedSelection(tt.weights)
		})
	}
}
