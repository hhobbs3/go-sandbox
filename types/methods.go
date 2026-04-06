package types

import "fmt"

func (p Person) Greet() string {
	return "Hello " + p.Name
}

func (p *Person) HaveBirthday() {
	p.Age++
}

func MethodExample() {

	p := Person{"Bob", 30}

	fmt.Println(p.Greet())

	p.HaveBirthday()

	fmt.Println(p.Age)
}