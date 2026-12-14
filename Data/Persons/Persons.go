package Persons

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	D "optimizer/Data/Days"
	"optimizer/Data/utils"
	G "optimizer/cmd/globals"
)

type ValReturn int

func MakePerson(name string, days [7]D.Day, restrictions []PersonRestriction) Person {
	p := Person{
		ID:           name,
		days:         days,
		inSchedule:   true,
		restrictions: restrictions,
		badnessScore: 0,
		// available_days: []*D.Day{},
		availableDays: []int{},
	}
	p.populateAvailableDays()
	if r, s := p.validate(); r != true {
		panic(s)
	}
	return p
}

type Person struct {
	ID            string
	days          [7]D.Day
	inSchedule    bool
	restrictions  []PersonRestriction
	badnessScore  float32 // only update on change
	availableDays []int   // TODO,  this is weird with the days existing as well and all that.
}

func (p Person) validate() (bool, string) {
	slog.Info(fmt.Sprintf("validating Person %v", p.ID))
	for i := range p.restrictions {
		if e, s := p.restrictions[i].validate(); e != true {
			panic(fmt.Sprintf("!Error for %v: %v", p.ID, s))
		}
	}
	for i := range p.days {
		if e, s := p.days[i].Validate(); e != true {
			panic(fmt.Sprintf("!Error for %v: %v", p.ID, s))
		}
	}
	if len(personAvailableChanges) != len(personAvailableChangesWeights) {
		panic(fmt.Sprintf("!Error for %v: Length mismatch for available Changes and Weights", p.ID))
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

func (p *Person) SetDayCurrentHours(nr int, hours float32) {
	p.days[nr].SetCurrentHours(hours)
}

func (p *Person) SetDayS(newDays [7]D.Day) {
	for i, n_d := range newDays {
		p.days[i].SetEntireDay(n_d)
	}

}

// returns the Person restriction score + the individual day scores
func (p Person) GetScore() float32 {
	var totBadnessScore float32 = 0
	totBadnessScore += p.badnessScore
	for _, day := range p.days {
		totBadnessScore += day.GetBadnessScore()
	}
	return totBadnessScore
}

func (p *Person) populateAvailableDays() {
	p.availableDays = []int{}
	for i := range p.days {
		if p.days[i].IsAvailable() {
			p.availableDays = append(p.availableDays, i)
		}
	}
}

func (p *Person) CalculateBadness() {
	slog.Info(fmt.Sprintf(G.CPurple+"🙂calculating bad_score for"+G.Bold+" person %v", p.ID))
	// calc for person restrictions
	p.badnessScore = 0
	for i := range p.restrictions {
		p.restrictions[i].calculateBadness(*p)
		p.badnessScore += p.restrictions[i].GetScore()
	}
	slog.Debug(G.Bold+G.CCyan+"Score person %v == %v", p.ID, p.badnessScore)
	// also calc for days subobjects
	for i := range p.days {
		p.days[i].CalculateBadness()
	}
	slog.Info(fmt.Sprintf("Score for "+G.CYellow+"Person %v:"+G.Reset+G.CCyan+"%v", p.ID, p.badnessScore))
}

// could turn into hours per day later
func (p Person) GetWorkingDays() int {
	var tot = 0
	for _, day := range p.days {
		if day.GetCurrentHours() > 0 {
			tot += 1 //bool_to_int(day.active)
		}
	}
	return tot
}

// MOVES

var personAvailableChanges = []func(p *Person){
	(*Person).changeDayInternal,
	(*Person).invertDayAvailability,
	(*Person).switchDaysHours,
	(*Person).switchDaysAvailability,
}

var personAvailableChangesWeights = []int{
	2, 1, 1, 1,
}

func (p *Person) MakeChange() {
	changeNr := utils.WeightedSelection(personAvailableChangesWeights)
	personAvailableChanges[changeNr](p)
	slog.Debug(fmt.Sprintf("making"+G.Underline+"change %v"+G.Reset+" on Person %v", changeNr, p.ID))
	p.CalculateBadness()
}

func (p *Person) changeDayInternal() {

	if len(p.availableDays) < 1 {
		slog.Debug(fmt.Sprintf("Person %v has no available days!", p.ID))
		return
	}

	availableIndex := rand.IntN(len(p.availableDays))
	dayIndex := p.availableDays[availableIndex]
	slog.Debug(fmt.Sprintf(G.Bold+"Changing day %v"+G.Reset+" for person %v", p.days[dayIndex].Nr, p.ID))

	p.days[dayIndex].MakeChange()

}

// The Days itself still has an Not_available restriction, which lowers the score. So this does not circuvent that.
func (p *Person) invertDayAvailability() {
	day := &p.days[rand.IntN(len(p.days))]
	slog.Debug(fmt.Sprintf(G.Bold+"Changing day %v"+G.Reset+" for person %v to AVAILABLE", day.Nr, p.ID))
	day.SetAvailable(!day.IsAvailable())
	p.populateAvailableDays()
}

func (p *Person) switchDaysHours() {
	indices := rand.Perm(len(p.days))
	day1Ind := indices[0]
	day2Ind := indices[1]

	var temp = p.days[day1Ind].GetCurrentHours()
	p.days[day1Ind].SetCurrentHours(p.days[day2Ind].GetCurrentHours())
	p.days[day2Ind].SetCurrentHours(temp)
}

func (p *Person) switchDaysAvailability() {
	indices := rand.Perm(len(p.days))
	day1Ind := indices[0]
	day2Ind := indices[1]
	var temp = p.days[day1Ind].IsAvailable()
	p.days[day1Ind].SetAvailable(p.days[day2Ind].IsAvailable())
	p.days[day2Ind].SetAvailable(temp)
	p.populateAvailableDays()
}

func (p *Person) RollbackPerson() {
	for i := range p.days {
		p.days[i].Rollback()
	}
}

func (p *Person) ClearRollback() {
	for i := range p.days {
		p.days[i].ClearRollback()
	}
}
