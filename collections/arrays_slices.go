package collections

import "fmt"

func ArraySliceExample() {

	var arr [3]int = [3]int{1, 2, 3}

	slice := []int{4, 5, 6}

	slice = append(slice, 7)

	fmt.Println("array:", arr)
	fmt.Println("slice:", slice)

	for _, v := range slice {
		fmt.Println(v)
	}
}