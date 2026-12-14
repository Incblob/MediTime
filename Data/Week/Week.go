package Week

import (
	"fmt"
	"log/slog"
	"math/rand/v2"

	D "optimizer/Data/Days"
	P "optimizer/Data/Persons"
	"optimizer/Data/utils"
	G "optimizer/cmd/globals"
)

type Week struct {
	Persons          []P.Person
	WeekRestrictions []WeekRestriction
	badnessScore     float32
}

func (w Week) validate() (bool, string) {
	// todo add action validation for number of weights and stuff.
	if len(w.Persons) < 1 {
		return false, "no persons assigned!"
	}
	if len(weekAvailableChanges) != len(weekAvailableChangesWeights) {
		panic("!Error for Week: Length mismatch for available Changes and Weights")
	}
	return true, ""
}

func (w *Week) CalculateBadness() {
	slog.Info(G.CPurple + "calculating bad_score for" + G.Bold + " WEEK")
	var score float32 = 0
	for _, r := range w.WeekRestrictions {
		r.CalculateBadness(*w)
		score += r.GetScore()
	}
	w.badnessScore = score
	slog.Info(fmt.Sprintf("Base Score for "+G.CBlue+"Week:"+G.Reset+G.CCyan+"%v", w.badnessScore))
}

func (w Week) GetScore() float32 {
	return w.badnessScore
}

// ------------------- Restrictions

type WeekRestriction interface {
	validate() bool
	CalculateBadness(w Week)
	GetScore() float32
}

// ----- workers per day

type weekScalingStruct struct {
	workersPerDay float32
}

var weekScaling = weekScalingStruct{
	workersPerDay: 5,
}

type WRestrWorkersPerDay struct {
	Days         [7]int
	badnessScore float32
}

func (wR WRestrWorkersPerDay) GetScore() float32 {
	return wR.badnessScore
}

func (wR *WRestrWorkersPerDay) CalculateBadness(week Week) {
	slog.Debug("\tcalculating bad_score for " + G.Bold + "restriction" + G.Reset + G.Underline + " workers_per_day")
	var daysWorkers [7]int
	for i := range week.Persons {
		for i, d := range week.Persons[i].GetDays() {
			if d.GetCurrentHours() > 0 {
				daysWorkers[i] += 1
			}
		}
	}
	var tot float32 = 0

	for i := range daysWorkers {
		tot += float32(utils.AbsVal(daysWorkers[i] - wR.Days[i]))
	}
	fmt.Printf("tot workers per day = %v", tot)
	// normalize against number of people.
	// The more people the less relevant is the deviation per day? maybe?
	// TODO check normalizations
	tot /= float32(len(week.Persons))
	tot *= weekScaling.workersPerDay

	wR.badnessScore = tot
}

func (wR WRestrWorkersPerDay) validate() bool {
	for _, d := range wR.Days {
		if d < 0 {
			return false
		}
	}
	return true
}

// ▶▶▶ optimization

// available changes to make. see weekAvailableChangesWeights for probabilities
var weekAvailableChanges = []func(w *Week){
	(*Week).PersonInternalChange,
	(*Week).switchPersonDays,
}

// change probability weights
var weekAvailableChangesWeights = []int{3, 1}

// Changes
func (w *Week) switchPersonDays() {
	if len(w.Persons) < 2 {
		slog.Debug("Only one person available, cannot *switch days*")
		return
	}
	indices := rand.Perm(len(w.Persons)) // get two indices
	temp1 := [7]D.Day{}
	for i, d := range w.Persons[indices[0]].GetDays() { // get the values of the days
		temp1[i] = *d
	}
	temp2 := [7]D.Day{}
	for i, d := range w.Persons[indices[1]].GetDays() {
		temp2[i] = *d
	}

	w.Persons[indices[0]].SetDayS(temp2)
	w.Persons[indices[1]].SetDayS(temp1)
}

func (w *Week) PersonInternalChange() {
	changePerson := rand.IntN(len(w.Persons))
	slog.Debug(fmt.Sprintf("making"+G.Underline+"change"+G.Reset+" on Person %v", w.Persons[changePerson].ID))
	w.Persons[changePerson].MakeChange()
}

// takes one of the available changes (week and person) and applies it
func (w *Week) WeekMakeChange() {
	change := utils.WeightedSelection(weekAvailableChangesWeights)
	slog.Debug(fmt.Sprintf("making" + G.Underline + "change" + G.Reset + " on Week"))
	weekAvailableChanges[change](w)
	w.CalculateBadness()
}

func (w *Week) RollbackAll() {
	for i := range w.Persons {
		w.Persons[i].RollbackPerson()
	}
}

func (w *Week) ClearRollback() {
	for i := range w.Persons {
		w.Persons[i].ClearRollback()
	}
}
