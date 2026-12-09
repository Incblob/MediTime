package Days

import (
	"testing"
)

func TestMakeDayAvailableAndUnavailable(t *testing.T) {
	available := Make_day(Monday, 8, 10)
	if !available.IsAvailable() {
		t.Fatal("Make_day should mark a positive desired-hours day as available")
	}
	if available.Nr != Monday {
		t.Fatalf("day number = %d, want %d", available.Nr, Monday)
	}
	if len(available.restrictions) != 2 {
		t.Fatalf("available day restrictions = %d, want 2", len(available.restrictions))
	}

	unavailable := Make_day(Sunday, 0, 8)
	if unavailable.IsAvailable() {
		t.Fatal("Make_day should mark a zero desired-hours day as unavailable")
	}
	if len(unavailable.restrictions) != 2 {
		t.Fatalf("unavailable day restrictions = %d, want 2", len(unavailable.restrictions))
	}
}

func TestMakeLimitedAndNormalDays(t *testing.T) {
	limited := MakeLimitedDays([7]bool{true, false, true, false, true, false, true})
	for i, day := range limited {
		if day.IsAvailable() != ([]bool{true, false, true, false, true, false, true}[i]) {
			t.Fatalf("limited day %d availability = %v", i, day.IsAvailable())
		}
	}

	normal := MakeNormal5Days()
	for i := range 5 {
		if !normal[i].IsAvailable() {
			t.Fatalf("normal workday %d should be available", i)
		}
	}
	for i := 5; i < 7; i++ {
		if normal[i].IsAvailable() {
			t.Fatalf("normal weekend day %d should be unavailable", i)
		}
	}
}

func TestDaySettersAndSetEntireDay(t *testing.T) {
	day := Make_day(Monday, 8, 8)
	day.SetAvailable(false)
	day.SetCurrentHours(6)

	if day.IsAvailable() {
		t.Fatal("SetAvailable(false) did not update availability")
	}
	if got := day.GetCurrentHours(); got != 6 {
		t.Fatalf("GetCurrentHours = %v, want 6", got)
	}

	replacement := Make_day(Tuesday, 8, 12)
	replacement.SetCurrentHours(4)
	day.SetEntireDay(replacement)

	if day.IsAvailable() != replacement.IsAvailable() {
		t.Fatal("SetEntireDay did not copy availability")
	}
	if got := day.GetCurrentHours(); got != 4 {
		t.Fatalf("SetEntireDay current hours = %v, want 4", got)
	}
	if len(day.restrictions) != len(replacement.restrictions) {
		t.Fatalf("SetEntireDay restrictions = %d, want %d", len(day.restrictions), len(replacement.restrictions))
	}
}

func TestDayCalculateBadness(t *testing.T) {
	day := Make_day(Monday, 8, 8)

	day.SetCurrentHours(8)
	day.Calculate_badness()
	if got := day.GetBadnessScore(); got != 0 {
		t.Fatalf("badness at desired hours = %v, want 0", got)
	}

	day.SetCurrentHours(10)
	day.Calculate_badness()
	if got := day.GetBadnessScore(); got <= 0 {
		t.Fatalf("badness above max hours = %v, want positive", got)
	}
}

func TestDayRollback(t *testing.T) {
	day := Make_day(Monday, 8, 8)
	day.SetAvailable(false)
	day.SetCurrentHours(6)

	day.Rollback()

	if !day.IsAvailable() {
		t.Fatal("Rollback did not restore availability")
	}
	if got := day.GetCurrentHours(); got != 0 {
		t.Fatalf("Rollback current hours = %v, want 0", got)
	}
	if len(day.rollback) != 0 {
		t.Fatalf("Rollback did not clear rollback history: %d entries", len(day.rollback))
	}
}

func TestDayRestrictionsValidationAndScoring(t *testing.T) {
	hours := Make_day_R_hours(8)
	if ok, _ := hours.validate(); !ok {
		t.Fatal("valid hours restriction should validate")
	}
	desired := Make_day(Monday, 8, 8)
	desired.SetCurrentHours(8)
	hours.calculate_badness(desired)
	if got := hours.GetScore(); got != 0 {
		t.Fatalf("desired-hours score = %v, want 0", got)
	}

	maxHours := Make_day_R_max_hours(8)
	if ok, _ := maxHours.validate(); !ok {
		t.Fatal("valid max-hours restriction should validate")
	}
	overMax := Make_day(Monday, 8, 8)
	overMax.SetCurrentHours(10)
	maxHours.calculate_badness(overMax)
	if got := maxHours.GetScore(); got <= 0 {
		t.Fatalf("max-hours score = %v, want positive", got)
	}

	unavailable := Make_day_R_not_available()
	assigned := Make_day(Monday, 0, 8)
	assigned.SetAvailable(false)
	assigned.SetCurrentHours(4)
	unavailable.calculate_badness(assigned)
	if got := unavailable.GetScore(); got != 20 {
		t.Fatalf("not-available score = %v, want 20", got)
	}
}
