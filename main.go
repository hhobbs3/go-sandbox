package main

import (
	"fmt"

	"go-basics-example/basics"
	"go-basics-example/types"
	"go-basics-example/collections"
	"go-basics-example/concurrency"
)

func main() {

	fmt.Println("== Variables ==")
	basics.ShowVariables()

	fmt.Println("\n== Loops ==")
	basics.ShowLoops()

	fmt.Println("\n== Conditionals ==")
	basics.ShowConditionals()

	fmt.Println("\n== Switch ==")
	basics.ShowSwitch()

	fmt.Println("\n== Structs & Methods ==")
	types.StructExample()

	fmt.Println("\n== Interfaces ==")
	types.InterfaceExample()

	fmt.Println("\n== Collections ==")
	collections.ArraySliceExample()
	collections.MapExample()

	fmt.Println("\n== Concurrency ==")
	concurrency.GoroutineExample()
	concurrency.ChannelExample()
}