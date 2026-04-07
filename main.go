package main

import (
	"fmt"

	"go-basics-example/basics"
	"go-basics-example/collections"
	"go-basics-example/concurrency"
	"go-basics-example/types"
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

	fmt.Println("\n== Error Handling Example ==")
	basics.ExampleDivide()

	fmt.Println("\n== Defer, Panic, Recover Example ==")
	basics.ExampleDangerousDivide()

	fmt.Println("\n== Enum-like Pattern Example ==")
	types.ExampleEnum()

	fmt.Println("\n== Enum Stringer Example ==")
	types.ExampleEnumStringer()

	fmt.Println("\n== Select Statement Example ==")
	basics.SelectExample()

	fmt.Println("\n== Mutex Example ==")
	basics.MutexExample()

	fmt.Println("\n== Context Example ==")
	basics.ContextExample()

	fmt.Println("\n== Blank Identifier Example ==")
	basics.BlankIdentifierExample()
}
