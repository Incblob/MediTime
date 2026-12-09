package Persons

import (
	"testing"

	D "optimizer/Data/Days"
)

func TestMakePersonAndAvailableDays(t *testing.T) {
	days := D.MakeNormal5Days()
	p := MakePerson("Alice", days, nil)

	if p.ID != "Alice" {
		t.Fatalf("person ID = %q, want Alice", p.ID)
	}
	if !p.in_schedule {
		t.Fatal("new person should be in schedule")
	}
	if got := len(p.available_days); got != 5 {
		t.Fatalf("available days = %d, want 5", got)
	}
}

func TestPersonGetSetAndWorkingDays(t *testing.T) {
	p := MakePerson("Bob", D.MakeNormal5Days(), nil)
	p.GetDays()[0].SetCurrentHours(7)
	p.SetDay(1, D.Make_day(1, 8, 8))
	scheduledDays := D.MakeNormal5Days()
	for i := range 5 {
		scheduledDays[i].SetCurrentHours(8)
	}
	p.SetDayS(scheduledDays)

	if got := p.Get_working_days(); got != 5 {
		t.Fatalf("working days = %d, want 5", got)
	}

	days := p.GetDays()
	if days[0] == nil {
		t.Fatal("GetDays returned a nil day pointer")
	}
	if got := p.GetDays()[0].GetCurrentHours(); got != 8 {
		t.Fatalf("working hours after SetDayS = %v, want 8", got)
	}
}

func TestPersonCalculateBadnessAndGetScore(t *testing.T) {
	days := D.MakeNormal5Days()
	for i := range 5 {
		days[i].SetCurrentHours(8)
	}
	restriction := &Person_R_total_working_hours{
		Total_time: 40,
		Scaling:    5,
	}
	p := MakePerson("Carol", days, []Person_Restriction{restriction})
	p.Calculate_badness()

	if p.badness_score != 0 {
		t.Fatalf("person restriction badness = %v, want 0", p.badness_score)
	}
	if got := p.GetScore(); got != 0 {
		t.Fatalf("person total score = %v, want 0", got)
	}
}

func TestPersonWorkingDaysRestriction(t *testing.T) {
	days := D.MakeNormal5Days()
	for i := range 5 {
		days[i].SetCurrentHours(8)
	}
	restriction := &Person_R_total_working_days{Total_days: 5, Scaling: 10}
	restriction.calculate_badness(MakePerson("Dana", days, nil))
	if got := restriction.GetScore(); got != 0 {
		t.Fatalf("working-days restriction score = %v, want 0", got)
	}

	days[4].SetCurrentHours(0)
	restriction.calculate_badness(MakePerson("Dana", days, nil))
	if got := restriction.GetScore(); got != 0.2 {
		t.Fatalf("working-days restriction score = %v, want 0.2", got)
	}
}

func TestPersonSwitchDaysHoursAndAvailability(t *testing.T) {
	p := MakePerson("Eve", D.MakeNormal5Days(), nil)
	p.days[0].SetCurrentHours(2)
	p.days[1].SetCurrentHours(6)

	p.switch_days_hours()
	hours := [7]float32{}
	for i := range p.days {
		hours[i] = p.days[i].GetCurrentHours()
	}
	hasTwo, hasSix := false, false
	for _, hour := range hours {
		hasTwo = hasTwo || hour == 2
		hasSix = hasSix || hour == 6
	}
	if !hasTwo || !hasSix {
		t.Fatal("switch_days_hours did not preserve both swapped values")
	}

	before := [7]bool{}
	for i := range p.days {
		before[i] = p.days[i].IsAvailable()
	}
	changed := false
	for attempt := 0; attempt < 20; attempt++ {
		p.switch_days_availability()
		for i := range p.days {
			if before[i] != p.days[i].IsAvailable() {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatal("switch_days_availability did not change availability")
	}
	if len(p.available_days) != countAvailable(p.days) {
		t.Fatalf("available_days = %d, want %d", len(p.available_days), countAvailable(p.days))
	}
}

func TestPersonChangeDayInternalUsesAvailableDay(t *testing.T) {
	days := D.MakeLimitedDays([7]bool{true, false, false, false, false, false, false})
	p := MakePerson("Frank", days, nil)
	p.days[0].SetCurrentHours(8)

	p.change_day_internal()

	if got := p.days[0].GetCurrentHours(); got < 0 {
		t.Fatalf("available day hours became negative: %v", got)
	}
}

func TestPersonRollback(t *testing.T) {
	p := MakePerson("Grace", D.MakeNormal5Days(), nil)
	p.days[0].SetAvailable(false)
	p.days[0].SetCurrentHours(6)

	p.Rollback_Person()

	if !p.days[0].IsAvailable() {
		t.Fatal("person rollback did not restore day availability")
	}
	if got := p.days[0].GetCurrentHours(); got != 0 {
		t.Fatalf("person rollback did not restore day hours: %v", got)
	}
}

func countAvailable(days [7]D.Day) int {
	count := 0
	for _, day := range days {
		if day.IsAvailable() {
			count++
		}
	}
	return count
}
