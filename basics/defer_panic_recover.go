package basics

import (
	"fmt"
)

// DangerousDivide demonstrates defer, panic, and recover.
func DangerousDivide(a, b float64) (result float64) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
			result = 0 // set a safe value
		}
	}()
	if b == 0 {
		panic("division by zero")
	}
	return a / b
}

// ExampleDangerousDivide shows how DangerousDivide works.
func ExampleDangerousDivide() {
	fmt.Println("10 / 2 =", DangerousDivide(10, 2))
	fmt.Println("10 / 0 =", DangerousDivide(10, 0))
}
