package utils

import "golang.org/x/exp/constraints"

func Bool_to_int(b bool) int {
	if b {
		return 1
	}
	return 0
}
func Bool_to_float(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func Abs_val[L constraints.Integer | constraints.Float | constraints.Unsigned](l L) L {
	if l < 0 {
		return L(-l)
	}
	return L(l)
}
