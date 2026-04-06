package basics

import "fmt"

func ShowLoops() {

	for i := 0; i < 3; i++ {
		fmt.Println("for loop:", i)
	}

	j := 0
	for j < 3 {
		fmt.Println("while style:", j)
		j++
	}

	numbers := []int{1, 2, 3}

	for index, value := range numbers {
		fmt.Println(index, value)
	}
}