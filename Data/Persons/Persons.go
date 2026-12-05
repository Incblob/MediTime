package Persons

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	D "optimizer/Data/Days"
	G "optimizer/cmd/globals"
)

type ValReturn int

const (
	val_ok     ValReturn = 1
	val_error  ValReturn = 0
	val_remove ValReturn = -1
)

// type Schedule struct {
// 	People []Person
// }

func MakePerson(name string, days [7]D.Day, restrictions []Person_Restriction) Person {
	p := Person{
		ID:            name,
		days:          days,
		in_schedule:   true,
		restrictions:  restrictions,
		badness_score: 0,
		// available_days: []*D.Day{},
		available_days: []int{},
	}
	p.populate_available_days()
	if r, s := p.validate(); r != true {
		panic(s)
	}
	return p
}

type rollback_person struct {
	day_changes []int
	values      []D.Day
}

type Person struct {
	ID            string
	days          [7]D.Day
	in_schedule   bool
	restrictions  []Person_Restriction
	badness_score float32 // only update on change
	// available_days []*D.Day // TODO,  this is weird with the days existing as well and all that.
	available_days []int // TODO,  this is weird with the days existing as well and all that.
	rollback       rollback_person
	// days_working_sheduled [7]int // Restriction_working_days
}

func (p Person) validate() (bool, string) {
	slog.Info(fmt.Sprintf("validating Person %v", p.ID))
	for _, r := range p.restrictions {
		if e, s := r.validate(); e != true {
			panic(fmt.Sprintf("!Error for %v: %v", p.ID, s))
		}
	}
	for _, d := range p.days {
		if e, s := d.Validate(); e != true {
			panic(fmt.Sprintf("!Error for %v: %v", p.ID, s))
		}
	}

	return true, ""
}

func (p *Person) GetDays() [7]*D.Day {
	days := [7]*D.Day{}
	for i := range len(p.days) {
		days[i] = &p.days[i]
	}
	return days
}

func (p *Person) SetDay(ind int, d D.Day) {
	p.days[ind] = d
}

// returns the Person restriction score + the individual day scores
func (p Person) GetScore() float32 {
	var tot_badness_score float32 = 0
	tot_badness_score += p.badness_score
	for _, day := range p.days {
		// if day.available {
		p.badness_score += day.GetScore() // each object ony carries it's own tot_bad_score
		// }
	}
	return tot_badness_score
}

func (p *Person) populate_available_days() {
	p.available_days = []int{}
	for i := range p.days {
		if p.days[i].IsAvailable() {
			p.available_days = append(p.available_days, i)
		}
	}
}

func (p *Person) Calculate_badness() {
	slog.Info(fmt.Sprintf(G.CPurple+"🙂calculating bad_score for"+G.Bold+" person %v", p.ID))
	// calc for person restrictions
	p.badness_score = 0
	for _, r := range p.restrictions {
		r.calculate_badness(*p)
		p.badness_score += r.GetScore()
	}
	slog.Debug(G.Bold+G.CCyan+"Score person %v == %v", p.ID, p.badness_score)
	// also calc for days subobjects
	for _, day := range p.days {
		// if day.available {
		day.Calculate_badness()
		p.badness_score += day.GetScore() // each object ony carries it's own bad_score
		// }
	}
	slog.Info(fmt.Sprintf("Score for "+G.CYellow+"Person %v:"+G.Reset+G.CCyan+"%v", p.ID, p.badness_score))
}

// could turn into hours per day later
func (p Person) Get_working_days() int {
	var tot = 0
	for _, day := range p.days {
		if day.GetCurrentHours() > 0 {
			tot += 1 //bool_to_int(day.active)
		}
	}
	return tot
}

// MOVES

func (p *Person) Make_change() {
	change_nr := rand.IntN(len(person_available_changes))
	person_available_changes[change_nr](p)
	slog.Debug(fmt.Sprintf("making"+G.Underline+"change %v"+G.Reset+" on Person %v", change_nr, p.ID))
	p.Calculate_badness()
}

func (p *Person) change_day_internal() {

	if len(p.available_days) < 1 {
		slog.Debug(fmt.Sprintf("Person %v has no available days!", p.ID))
		return
	}

	day_change := p.days[p.available_days[rand.IntN(len(p.days))]]
	slog.Debug(fmt.Sprintf(G.Bold+"Changing day %v"+G.Reset+" for person %v", day_change.Nr, p.ID))

	day_change.Make_change()

}

// The Days itself still has an Not_available restriction, which lowers the score. So this does not circuvent that.
func (p *Person) invert_day_availability() {
	day := &p.days[rand.IntN(len(p.days))]
	slog.Debug(fmt.Sprintf(G.Bold+"Changing day %v"+G.Reset+" for person %v to AVAILABLE", day.Nr, p.ID))
	day.SetAvailable(!day.IsAvailable())
	p.populate_available_days()
}

func (p *Person) switch_days_hours() {
	day1_ind := rand.IntN(len(p.days))
	day2_ind := rand.IntN(len(p.days))
	for day2_ind != day1_ind {
		day2_ind = rand.IntN(len(p.days))
	}

	var temp = p.days[day1_ind].GetCurrentHours()
	p.days[day1_ind].SetCurrentHours(p.days[day2_ind].GetCurrentHours())
	p.days[day2_ind].SetCurrentHours(temp)
	// p.days[day1_ind].current_hours, p.days[day2_ind].current_hours = p.days[day2_ind].current_hours, p.days[day1_ind].current_hours
}

func (p *Person) switch_days_availability() {
	day1_ind := rand.IntN(len(p.days))
	day2_ind := rand.IntN(len(p.days))
	for day2_ind != day1_ind {
		day2_ind = rand.IntN(len(p.days))
	}
	var temp = p.days[day1_ind].IsAvailable()
	// p.days[day1_ind].available, p.days[day2_ind].available = p.days[day2_ind].available, p.days[day1_ind].available //doesn't work with setters
	p.days[day1_ind].SetAvailable(p.days[day2_ind].IsAvailable())
	p.days[day2_ind].SetAvailable(temp)

}

var person_available_changes = []func(p *Person){
	(*Person).change_day_internal,
	(*Person).invert_day_availability,
	(*Person).switch_days_hours,
	(*Person).switch_days_availability,
}

func (p *Person) Rollback_Person() {
	for _, d := range p.days {
		d.Rollback()
	}
}
