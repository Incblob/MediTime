package optimizer

import (
	"log"
	"math"
	"math/rand"
	W "optimizer/Data/Week"
)

// ======== Strategies Overview ========

type startingStrategiesStruct struct {
	startAtZero func(w *W.Week)
	startAtSet  func(w *W.Week, hours float32)
}

type stepStrategiesStruct struct {
	takeRandomStep func(w *W.Week)
}

type acceptStrategiesStruct struct {
	greedy             func(w *W.Week, score *float32, new_score float32)
	simulatedAnnealing func(w *W.Week, score *float32, new_score float32, temp *float64)
}

// ▶▶▶▶▶▶ OPTIMIZER ◀◀◀◀◀◀◀

const MAXSTEPS int = 100
const COOLING_RATE float64 = 0.995

func Optimize(w W.Week) {
	startingStrategies.startAtZero(&w)
	w.CalculateBadness()
	log.Printf("🚦Start of optimization, final score is %v", w.GetScore())
	var score float32 = w.GetScore()
	// for simulated annealing
	// var temp float32 = 100 // todo check this

	for range MAXSTEPS {
		stepStrategies.takeRandomStep(&w)
		w.CalculateBadness()
		acceptStrategies.greedy(&w, &score, w.GetScore())
		// acceptStrategies.simulatedAnnealing(&w, &score, w.GetScore(), &temp)
	}

	log.Printf("\nEND of optimization, final score is %v", w.GetScore())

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

var stepStrategies = stepStrategiesStruct{
	takeRandomStep: takeRandomStepFunk,
}

// takes a normal step from the available week changes
func takeRandomStepFunk(w *W.Week) {
	w.WeekMakeChange()
}

// ============ ACCEPT STRATEGIES ============

var acceptStrategies = acceptStrategiesStruct{
	greedy:             greedyAcceptFunk,
	simulatedAnnealing: simulatedAnnealingAcceptFunk,
}

func greedyAcceptFunk(w *W.Week, score *float32, new_score float32) {
	if new_score > *score { //if better accept
		*score = new_score
		w.ClearRollback()
	} else { // if not roll back changes
		w.RollbackAll()
	}
}

func simulatedAnnealingAcceptFunk(w *W.Week, score *float32, new_score float32, temp *float64) {
	if new_score > *score { //if better accept
		*score = new_score
		w.ClearRollback()
	} else if rand.Float64() < math.Exp(float64(new_score-*score) / *temp) { // simulated annealing
		*score = new_score
		w.ClearRollback()
	} else {
		w.RollbackAll()
	}
	*temp *= COOLING_RATE
}
