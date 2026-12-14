package utils

import (
	"fmt"
	"math/rand/v2"

	"golang.org/x/exp/constraints"
)

func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
func BoolToFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func AbsVal[L constraints.Integer | constraints.Float | constraints.Unsigned](l L) L {
	if l < 0 {
		return L(-l)
	}
	return L(l)
}

func WeightedSelection(weights []int) int {
	var sum int = 0
	var sums []int = []int{}
	for _, w := range weights {
		sum += w
		sums = append(sums, sum)
	}
	var selection = rand.IntN(sum)
	for i, s := range sums {
		if selection < s {
			return i
		}
	}
	panic(fmt.Sprintf("Error in weightedCelection, \nweights:%v\nsum:%v\nsums%v", weights, sum, sums))
}
