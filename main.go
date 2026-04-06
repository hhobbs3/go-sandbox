package main

import (
	"fmt"

	"go-basics-example/basics"
	"go-basics-example/types"
	"go-basics-example/collections"
	"go-basics-example/concurrency"
	"log"
	"net/http"
	"go-basics-example/graph"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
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

	resolver := &graph.Resolver{}

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(
		graph.Config{Resolvers: resolver},
	))

	http.Handle("/", playground.Handler("GraphQL Playground", "/query"))
	http.Handle("/query", srv)

	log.Println("Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}