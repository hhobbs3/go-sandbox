package types

import "fmt"

type Person struct {
	Name string
	Age  int
}

func StructExample() {

	p := Person{
		Name: "Alice",
		Age:  25,
	}

	fmt.Println(p.Name, p.Age)
}