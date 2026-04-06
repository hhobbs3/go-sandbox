package basics

import "fmt"

func ShowVariables() {

	var a int = 10
	b := 20

	const pi = 3.14159

	var (
		name = "Harlen"
		age  = 30
	)

	fmt.Println(a, b)
	fmt.Println(name, age)
	fmt.Println(pi)
}