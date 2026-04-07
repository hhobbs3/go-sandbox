package basics

import (
	"errors"
	"fmt"
)

// Divide returns the result of a / b, or an error if b == 0.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Example usage
func ExampleDivide() {
	result, err := Divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Result:", result)
}
