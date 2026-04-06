package basics

import "fmt"

func ShowConditionals() {

	x := 10

	if x > 5 {
		fmt.Println("greater than 5")
	} else {
		fmt.Println("5 or less")
	}

	// if with initialization
	if y := x * 2; y > 15 {
		fmt.Println("y is large:", y)
	}
}