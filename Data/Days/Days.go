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

func Make_day(num int, should_hours float32, max_hours float32) Day {
	var available bool
	var restriction []Day_Restriction

	restriction = append(restriction, Make_day_R_max_hours(max_hours))

	if should_hours > 0 {
		available = true
		restriction = append(restriction, Make_day_R_hours(should_hours))
	} else {
		available = false
		restriction = append(restriction, Make_day_R_not_available())

	}

	var day = Day{
		Nr:            num,
		available:     available,
		current_hours: 0,
		restrictions:  restriction,
		badness_score: 0,
		rollback:      nil,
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
			days[i] = Make_day(i, 8, 8)
		} else {
			days[i] = Make_day(i, 0, 8)
		}
	}
	return days
}

func MakeNormal5Days() [7]Day {
	var days = [7]Day{}
	for i := range 5 {
		days[i] = Make_day(i, 8, 8)
	}
	for i := 5; i < 7; i++ {
		days[i] = Make_day(i, 0, 8)
	}
	return days
}

// field and value before change
type rollback_pair struct {
	field string
	value any
}

//   -----   DAY  ---------

type Day struct {
	Nr            int
	available     bool              //CHANGEABLE  // Is the day available for sheduling (not set to 0), does *not* mean that the day has any hours sheduled.
	current_hours float32           // CHANGEABLE used to get whether the day is currently set in the shedule, don't use 'active'
	restrictions  []Day_Restriction //CHANGEABLE
	badness_score float32
	rollback      []rollback_pair //CHANGEABLE
}

func (d Day) IsAvailable() bool {
	return d.available
}

func (d *Day) SetEntireDay(day Day) {
	d.SetAvailable(day.available)
	d.SetCurrentHours(day.current_hours)
	d.SetRestrictions(day.restrictions)
	d.Calculate_badness()
}

func (d *Day) SetRestrictions(rs []Day_Restriction) {
	d.rollback = append(d.rollback, rollback_pair{"restrictions", d.restrictions})
	d.restrictions = rs
}

func (d *Day) SetAvailable(set bool) {
	d.rollback = append(d.rollback, rollback_pair{"available", d.available})
	d.available = set
}

func (d Day) GetCurrentHours() float32 {
	return d.current_hours
}

func (d *Day) SetCurrentHours(set float32) {
	d.rollback = append(d.rollback, rollback_pair{"current_hours", d.current_hours})
	d.current_hours = set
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

func (d *Day) Calculate_badness() {
	slog.Debug(fmt.Sprintf("\tcalculating bad_score for "+G.Bold+" DAY %v", d.Nr))
	var tot float32 = 0
	for _, restriction := range d.restrictions {
		restriction.calculate_badness(*d)
		tot += restriction.GetScore()
	}
	d.badness_score = tot
	slog.Info(fmt.Sprintf("\tScore for "+G.CYellow+"Day %v:"+G.Reset+G.CCyan+"%v", d.Nr, d.badness_score))
}
func (d Day) GetBadnessScore() float32 {
	return d.badness_score
}

// ------_-- CHANGES --------

func (d *Day) Make_change() {
	if !d.available {
		panic(fmt.Sprintf("trying to change NOT AVAILABLE Day %v", d.Nr))
	}
	// selected_change := rand.Int32N(int32(len(available_changes)))
	change_nr := rand.IntN(len(day_available_changes))
	day_available_changes[change_nr](d)
	slog.Debug(fmt.Sprintf("making"+G.Underline+"change %v"+G.Reset+" on day %v", change_nr, d.Nr))
	d.Calculate_badness()
}

func (d *Day) change_hours() {
	const amount float32 = 2
	//figure out direction of change_up
	var change_up bool = false
	if rand.Float32() > 0.5 {
		change_up = true
	}

	if change_up {
		d.SetCurrentHours(max(d.current_hours-amount, 0))
	} else {
		d.SetCurrentHours(d.current_hours + amount)
	}
}

var day_available_changes = []func(d *Day){
	(*Day).change_hours,
}

func (d *Day) Rollback() {
	if len(d.rollback) == 0 {
		slog.Debug(fmt.Sprintf("No rollback found for %v", d.Nr))
		return
	}
	for i := len(d.rollback) - 1; i >= 0; i-- {
		// for _, p := range  d.rollback  {
		var k, v = d.rollback[i].field, d.rollback[i].value
		switch k {
		case "current_hours":
			if val, ok := v.(float32); ok {
				d.current_hours = val
			}
		case "available":
			if val, ok := v.(bool); ok {
				d.available = val
			}
		case "restrictions":
			if val, ok := v.([]Day_Restriction); ok {
				d.restrictions = val
			}
		default:
			panic("Unsupported rollback pair")
		}
	}
	d.ClearRollback()
}

func (d *Day) ClearRollback() {
	d.rollback = []rollback_pair{}
}
