package main

import (
	"log"
	"log/slog"
	D "optimizer/Data/Days"
	P "optimizer/Data/Persons"
	"optimizer/Data/Week"
	G "optimizer/cmd/globals"
)

func main() {

	// slog.SetFlags(slog.Lshortfile)
	log.SetPrefix(G.Reset)

	slog.Info("making person")
	var personA = P.MakePerson(
		"A",
		D.MakeNormal5Days(),
		[]P.Person_Restriction{
			&P.Person_R_total_working_hours{Total_time: 40, Scaling: 1},
			&P.Person_R_total_working_days{Total_days: 5, Scaling: 1},
		})

	slog.Info("making personB")
	var personB = P.MakePerson(
		"B",
		D.MakeLimitedDays([7]bool{true, true, true, false, false, false, false}),
		[]P.Person_Restriction{
			&P.Person_R_total_working_hours{Total_time: 40, Scaling: 1},
		})

	slog.Info("making Week")
	var week = Week.Week{
		Persons: []P.Person{personA, personB},
		Week_restrictions: []Week.Week_Restriction{
			&Week.W_Restr_workers_per_day{Days: [7]int{2, 2, 2, 1, 1, 0, 0}},
		}}

	optimize(week)

}

func optimize(week Week.Week) {
	var base_score float32 = 0
	week.Calculate_badness()
	base_score += week.GetScore()
	for _, person := range week.Persons {
		person.Calculate_badness()
		base_score += person.GetScore()
	}

	// var copyOf func = func(w opto.Week){
	// 	return opto.Week{Persons: w.Persons, Week_restrictions: w.Week_restrictions, w.badness_score }
	// }

	// slog.Info(fmt.Sprintf(G.CGreen+G.Bold+"Base Score calculated: %v\n", base_score))
	// for i := 0; i < 100; i++ {
	// 	week_temp=
	// }
}
