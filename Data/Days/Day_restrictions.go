package Days

import (
	"fmt"
	"log/slog"
	utils "optimizer/Data/utils"
	G "optimizer/cmd/globals"
)

/// --------------------- Restrictions ----------------

type DayRestriction interface {
	validate() (bool, string)
	calculateBadness(d Day)
	GetScore() float32
}

type dayScalingStruct struct {
	shouldHours  float32
	maxHours     float32
	notAvailable float32
}

var dayScaling = dayScalingStruct{
	shouldHours:  5,
	maxHours:     5,
	notAvailable: 40,
}

// --------- Tot hours
type dayRShouldHours struct {
	shouldHours  float32
	badnessScore float32
	scaling      float32
}

// exclusive with NotAvailable at init of day. See Days.MakeDay
func MakeDayRHours(shouldHours float32) *dayRShouldHours {
	return &dayRShouldHours{
		shouldHours:  shouldHours,
		badnessScore: 0,
		scaling:      dayScaling.shouldHours,
	}
}

func (r dayRShouldHours) validate() (bool, string) {
	if r.shouldHours < 0 {
		return false, "hour limitation under 0"
	}
	return true, ""
}

func (r *dayRShouldHours) calculateBadness(day Day) {
	slog.Debug("\t\t " + G.Bold + "DAY " + G.Reset + "- calculating bad_score for restriction" + G.Underline + " hours per day")
	r.badnessScore = utils.AbsVal(r.shouldHours - day.currentHours)
	r.badnessScore *= r.scaling
	r.badnessScore /= r.shouldHours // normalize

	slog.Debug(fmt.Sprintf(G.Bold+G.CCyan+"Score  == %v", r.badnessScore))
}

func (r dayRShouldHours) GetScore() float32 {
	return r.badnessScore
}

// ------ daily hours max
type dayRMaxHours struct {
	maxHours     float32
	badnessScore float32
	scaling      float32
}

func MakeDayRMaxHours(shouldHours float32) *dayRMaxHours {
	return &dayRMaxHours{
		maxHours:     shouldHours,
		badnessScore: 0,
		scaling:      dayScaling.maxHours,
	}
}

func (r dayRMaxHours) validate() (bool, string) {
	if r.maxHours < 0 {
		return false, "hour limitation under 0"
	}
	return true, ""
}

func (r *dayRMaxHours) calculateBadness(day Day) {
	slog.Debug(fmt.Sprintf("\t\t - calculating bad_score for restriction"+G.Underline+" max hours per day for day %v \n", day.Nr))
	r.badnessScore = max(day.currentHours-r.maxHours, 0)
	r.badnessScore *= r.scaling
	r.badnessScore /= r.maxHours
	slog.Debug(fmt.Sprintf(G.CCyan+G.Bold+"Score  == %v", r.badnessScore))
}

func (r dayRMaxHours) GetScore() float32 {
	return r.badnessScore
}

// ---------- Day Not Available

// If the day is available for scheduling. The day can still be set to available, but the score it penalized.
type dayRNotAvailable struct {
	scaling      float32
	badnessScore float32
}

func MakeDayRNotAvailable() *dayRNotAvailable {
	return &dayRNotAvailable{
		badnessScore: 0,
		scaling:      dayScaling.notAvailable,
	}
}

func (r dayRNotAvailable) validate() (bool, string) {
	return true, ""
}

func (r *dayRNotAvailable) calculateBadness(day Day) {
	slog.Debug(fmt.Sprintf("\t\t - calculating bad_score for restriction"+G.Underline+" NOT available for day %v \n", day.Nr))
	// r.badnessScore = utils.BoolToFloat((day.currentHours > 0)) // ? change to use day.available ?
	r.badnessScore = utils.BoolToFloat(day.available) // ? change to use day.currentHours ?
	r.badnessScore *= r.scaling
	// does not need normalization as as gives bool value, scaling does everything
	slog.Debug(fmt.Sprintf(G.CCyan+G.Bold+"Score  == %v", r.badnessScore))
}

func (r dayRNotAvailable) GetScore() float32 {
	return r.badnessScore
}
