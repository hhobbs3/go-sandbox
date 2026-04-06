package graph

import (
	"context"
	"go-basics-example/types"
)

func (r *queryResolver) Hello(ctx context.Context) (string, error) {
	return "Hello from GraphQL!", nil
}

func (r *queryResolver) People(ctx context.Context) ([]types.Person, error) {
	return r.Resolver.People, nil
}

func (r *mutationResolver) AddPerson(ctx context.Context, name string, age int) (types.Person, error) {

	person := types.Person{
		Name: name,
		Age:  age,
	}

	r.Resolver.People = append(r.Resolver.People, person)

	return person, nil
}