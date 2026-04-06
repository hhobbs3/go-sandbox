package basics

import "fmt"

func ShowSwitch() {

	value := 2

	switch value {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	default:
		fmt.Println("other")
	}

	// switch without expression
	number := 15

	switch {
	case number < 10:
		fmt.Println("small")
	case number < 20:
		fmt.Println("medium")
	default:
		fmt.Println("large")
	}
}