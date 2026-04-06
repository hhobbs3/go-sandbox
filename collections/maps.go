package collections

import "fmt"

func MapExample() {

	m := make(map[string]int)

	m["apple"] = 5
	m["banana"] = 7

	fmt.Println(m)

	value, exists := m["apple"]

	if exists {
		fmt.Println("apple count:", value)
	}

	delete(m, "banana")

	fmt.Println(m)
}