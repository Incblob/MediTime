package utils

import "golang.org/x/exp/constraints"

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
