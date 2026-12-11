package optimizer

import (
	W "optimizer/Data/Week"
)

// ======== Strategies Overview ========

type startingStrategiesStruct struct {
	startAtZero func(w *W.Week)
	startAtSet  func(w *W.Week, hours float32)
}

// ▶ ======== OPTIMIZER ========

func Optimize(w W.Week) {
	startingStrategies.startAtZero(&w)

}

// ============ STARTING STRATEGIES ============

// struct + init as to avoid having a map of functions where any rename needs to be corrected everywhere

var startingStrategies = startingStrategiesStruct{
	startAtZero: startAllAtZeroFunk,
	startAtSet:  startAllAtSetFunk,
}

// Resets all the days currentHours to ZERO
func startAllAtZeroFunk(w *W.Week) {
	for p := range w.Persons {
		for i := 0; i < 7; i++ {
			w.Persons[p].SetDayCurrentHours(i, 0)
		}
	}
}

// Resets all the days currentHours to [hours]
func startAllAtSetFunk(w *W.Week, hours float32) {
	for p := range w.Persons {
		for i := 0; i < 7; i++ {
			w.Persons[p].SetDayCurrentHours(i, hours)
		}
	}
}

// ============ STEP STRATEGIES ============

func takeRandomStep(w *W.Week) {

}
