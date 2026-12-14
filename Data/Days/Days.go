package Days

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	G "optimizer/cmd/globals"
)

const (
	Monday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func MakeDay(num int, shouldHours float32, maxHours float32) Day {
	var available bool
	var restriction []DayRestriction

	restriction = append(restriction, MakeDayRMaxHours(maxHours))

	if shouldHours > 0 {
		available = true
		restriction = append(restriction, MakeDayRHours(shouldHours))
	} else {
		available = false
		restriction = append(restriction, MakeDayRNotAvailable())

	}

	var day = Day{
		Nr:           num,
		available:    available,
		currentHours: 0,
		restrictions: restriction,
		badnessScore: 0,
		rollback:     nil,
	}
	if r, s := day.Validate(); r != true {
		panic(s)
	}
	return day
}

func MakeLimitedDays(available [7]bool) [7]Day {
	var days = [7]Day{}
	for i, d := range available {
		if d {
			days[i] = MakeDay(i, 8, 8)
		} else {
			days[i] = MakeDay(i, 0, 8)
		}
	}
	return days
}

func MakeNormal5Days() [7]Day {
	var days = [7]Day{}
	for i := range 5 {
		days[i] = MakeDay(i, 8, 8)
	}
	for i := 5; i < 7; i++ {
		days[i] = MakeDay(i, 0, 8)
	}
	return days
}

// field and value before change
type rollbackPair struct {
	field string
	value any
}

//   -----   DAY  ---------

type Day struct {
	Nr        int
	available bool // CHANGEABLE  // Is the day available for sheduling (not set to false),
	// can change as part of the optimization process, but the RESTRICTION to not be available does not.
	currentHours float32 // CHANGEABLE used to get whether the day is currently set in the shedule, don't use 'active'
	restrictions []DayRestriction
	badnessScore float32
	rollback     []rollbackPair
}

func (d Day) IsAvailable() bool {
	return d.available
}

func (d *Day) SetEntireDay(day Day) {
	d.SetAvailable(day.available)
	d.SetCurrentHours(day.currentHours)
	d.SetRestrictions(day.restrictions)
	d.CalculateBadness()
}

func (d *Day) SetRestrictions(rs []DayRestriction) {
	d.rollback = append(d.rollback, rollbackPair{"restrictions", d.restrictions})
	d.restrictions = rs
}

func (d *Day) SetAvailable(set bool) {
	d.rollback = append(d.rollback, rollbackPair{"available", d.available})
	if set == false {
		d.rollback = append(d.rollback, rollbackPair{"current_hours", d.currentHours})
		d.currentHours = 0
	}
	d.available = set
}

func (d Day) GetCurrentHours() float32 {
	return d.currentHours
}

func (d *Day) SetCurrentHours(set float32) {
	d.rollback = append(d.rollback, rollbackPair{"current_hours", d.currentHours})
	d.currentHours = set
}

func (d Day) Validate() (bool, string) {
	slog.Debug(fmt.Sprintf("validating Day %v", d.Nr))
	for _, r := range d.restrictions {
		if e, s := r.validate(); e != true {
			panic(fmt.Sprintf("!Error for %v: %v", d.Nr, s))
		}
	}
	return true, ""
}

func (d *Day) CalculateBadness() {
	slog.Debug(fmt.Sprintf("\tcalculating bad_score for "+G.Bold+" DAY %v", d.Nr))
	var tot float32 = 0
	for i := range d.restrictions {
		d.restrictions[i].calculateBadness(*d)
		tot += d.restrictions[i].GetScore()
	}
	d.badnessScore = tot
	slog.Info(fmt.Sprintf("\tScore for "+G.CYellow+"Day %v:"+G.Reset+G.CCyan+"%v", d.Nr, d.badnessScore))
}
func (d Day) GetBadnessScore() float32 {
	return d.badnessScore
}

// ======== CHANGES ========

func (d *Day) MakeChange() {
	if !d.available {
		panic(fmt.Sprintf("trying to change NOT AVAILABLE Day %v", d.Nr))
	}
	changeNr := rand.IntN(len(dayAvailableChanges))
	dayAvailableChanges[changeNr](d)
	slog.Debug(fmt.Sprintf("making"+G.Underline+"change %v"+G.Reset+" on day %v", changeNr, d.Nr))
	d.CalculateBadness()
}

func (d *Day) changeHours() {
	const amount float32 = 2
	//figure out direction of changeUp
	var changeUp bool = false
	if rand.Float32() > 0.5 {
		changeUp = true
	}

	if changeUp {
		d.SetCurrentHours(max(d.currentHours-amount, 0))
	} else {
		d.SetCurrentHours(d.currentHours + amount)
	}
}

var dayAvailableChanges = []func(d *Day){
	(*Day).changeHours,
}

// Rollback

func (d *Day) Rollback() {
	if len(d.rollback) == 0 {
		slog.Debug(fmt.Sprintf("No rollback found for %v", d.Nr))
		return
	}
	for i := len(d.rollback) - 1; i >= 0; i-- {
		var k, v = d.rollback[i].field, d.rollback[i].value
		switch k {
		case "current_hours":
			if val, ok := v.(float32); ok {
				d.currentHours = val
			}
		case "available":
			if val, ok := v.(bool); ok {
				d.available = val
			}
		case "restrictions":
			if val, ok := v.([]DayRestriction); ok {
				d.restrictions = val
			}
		default:
			panic("Unsupported rollback pair")
		}
	}
	d.ClearRollback()
}

func (d *Day) ClearRollback() {
	d.rollback = []rollbackPair{}
}
