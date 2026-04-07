package types

import "fmt"

// Day is an enum-like type for days of the week (manual String method).
type Day int

const (
	Sunday Day = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

func (d Day) String() string {
	switch d {
	case Sunday:
		return "Sunday"
	case Monday:
		return "Monday"
	case Tuesday:
		return "Tuesday"
	case Wednesday:
		return "Wednesday"
	case Thursday:
		return "Thursday"
	case Friday:
		return "Friday"
	case Saturday:
		return "Saturday"
	default:
		return "Unknown"
	}
}

// Month is an enum-like type for months of the year (auto String method).
//
//go:generate stringer -type=Month
type Month int

const (
	January Month = iota + 1
	February
	March
	April
	May
	June
	July
	August
	September
	October
	November
	December
)

// ExampleEnum demonstrates manual String() mapping for Day.
func ExampleEnum() {
	var today Day = Wednesday
	fmt.Println("Today is:", today)
	for d := Sunday; d <= Saturday; d++ {
		fmt.Println(d)
	}
}

// ExampleEnumStringer demonstrates using the stringer tool for auto-generated String() for Month.
// To use: run `go generate ./types` (stringer must be installed)
func ExampleEnumStringer() {
	var birthMonth Month = May
	fmt.Println("Birth month is:", birthMonth.String())
	for m := January; m <= December; m++ {
		fmt.Println(m.String())
	}
}
