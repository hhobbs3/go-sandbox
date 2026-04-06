package types

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct{}

func (d Dog) Speak() string {
	return "Woof"
}

type Cat struct{}

func (c Cat) Speak() string {
	return "Meow"
}

func InterfaceExample() {

	animals := []Speaker{
		Dog{},
		Cat{},
	}

	for _, a := range animals {
		fmt.Println(a.Speak())
	}
}