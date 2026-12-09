package Persons

import (
	"fmt"
	"log/slog"
	utils "optimizer/Data/utils"
	G "optimizer/cmd/globals"
)

const HolidayScaling = 10

type PersonRestriction interface {
	validate() (bool, string)
	calculateBadness(p Person) // minimize this function
	GetScore() float32
}

// -------------- Working Hours

// var scaling_map_person = map[string](float32){
// 	"Person_R_total_working_hours": 5,
// 	"Person_R_total_working_days":  10,
// }

type ScalingPersonStruct struct {
	hours float32
	days  float32
}

var scalingPerson = ScalingPersonStruct{
	hours: 5,
	days:  10,
}

// Restriction on how many hours per WEEK to work.
type PersonRTotalWorkingHours struct {
	TotalTime    float32
	Scaling      float32 // do not define on init
	badnessScore float32 // do not define on init
}

func (r PersonRTotalWorkingHours) validate() (bool, string) {
	if r.TotalTime < 0 {
		return false, "total hours < 0"
	}
	return true, ""
}

func (r *PersonRTotalWorkingHours) calculateBadness(p Person) {
	slog.Debug("\t\t  calculating bad_score for " + G.Bold + "restriction " + G.Reset + G.Underline + "total working hours")
	var tot float32 = 0
	for _, day := range p.days {
		tot += float32(day.GetCurrentHours())
	}
	// normalized to max wanted
	r.badnessScore = utils.AbsVal(tot - r.TotalTime)
	r.badnessScore /= r.TotalTime
	r.badnessScore *= scalingPerson.hours
	slog.Debug(fmt.Sprintf(G.Underline+G.Bold+"Score  == %v", r.badnessScore))
}

func (r PersonRTotalWorkingHours) GetScore() float32 {
	return r.badnessScore
}

// -------------- Total Working Days

// Restriction on how many days per WEEK to work.
type PersonRTotalWorkingDays struct {
	TotalDays    int
	Scaling      float32 // do not define on init
	badnessScore float32 // do not define on init
}

func (r PersonRTotalWorkingDays) validate() (bool, string) {
	if r.TotalDays < 0 {
		return false, "days total < 0"
	}
	if r.TotalDays > 7 {
		return false, "days total > 7"
	}

	return true, ""
}

func (r *PersonRTotalWorkingDays) calculateBadness(p Person) {
	slog.Debug("\t  calculating bad_score for " + G.Bold + "restriction " + G.Reset + G.Underline + "total working days")
	var totalScore float32 = 0

	for _, day := range p.days {
		if day.GetCurrentHours() > 0 {
			totalScore += 1
		}
	}
	// normalize to total days
	r.badnessScore = utils.AbsVal(totalScore - float32(r.TotalDays))
	r.badnessScore /= float32(r.TotalDays)

	r.badnessScore *= scalingPerson.days

	slog.Debug(fmt.Sprintf(G.CCyan+G.Bold+"Score  == %v", r.badnessScore))
}

func (r PersonRTotalWorkingDays) GetScore() float32 {
	return r.badnessScore
}

// --------------
