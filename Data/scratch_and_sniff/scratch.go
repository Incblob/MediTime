package scratch_and_sniff

import (
	"fmt"
	D "optimizer/Data/Days"
	P "optimizer/Data/Persons"
)

// import(
// opto "optimizer/Data/optimizer_objects"
// )
func Run_scratch() {
	var personA = P.MakePerson(
		"A",
		D.MakeNormal5Days(),
		[]P.Person_Restriction{
			&P.Person_R_total_working_hours{Total_time: 40, Scaling: 1},
			&P.Person_R_total_working_hours{Total_time: 50, Scaling: 5},
		})

	println(fmt.Sprintf("B:%+v", personA))
	var personB = personA
	println(fmt.Sprintf("B:%+v", personB))

	personB.ID = "Beta"
	println(fmt.Sprintf("Name A: %+v", personA.ID))
	println(fmt.Sprintf("Name B: %+v", personB.ID))

	println("***Day")
	personB.SetDay(6, D.Make_day(8, 99, 99))
	println(fmt.Sprintf("Day A: %+v", personA.GetDays()[6]))
	println(fmt.Sprintf("Day B: %+v", personB.GetDays()[6]))

	println("***Day - hours")

	personB.GetDays()[6].SetCurrentHours(600)
	println(fmt.Sprintf("Day A: %+v", personA.GetDays()[6]))
	println(fmt.Sprintf("Day B: %+v", personB.GetDays()[6]))

	println("***Person- restrictions")
	// TODO check copying, deep copy NOT Working
	// println(fmt.Sprintf("Day A: %+v", personA.restrictions[0]))
	// personB.restrictions[0] = &Person_R_total_working_hours{Total_time: 500, Scaling: 100}
	// println(fmt.Sprintf("Day A: %+v", personA.restrictions[0]))
	// println(fmt.Sprintf("Day B: %+v", personB.restrictions[0]))
	// println(fmt.Sprintf("Day A: %+v", personA.days[6]))
	// println(fmt.Sprintf("Day B: %+v", personB.days[6]))

}
