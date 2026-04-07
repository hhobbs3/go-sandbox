package types_test

import (
	"testing"
	"go-basics-example/types"
)

type personTest struct {
	name string
	age  int
}

func TestPersonGreet(t *testing.T) {
	p := types.Person{Name: "Alice"}
	want := "Hello Alice"
	if got := p.Greet(); got != want {
		t.Errorf("Person.Greet() = %q, want %q", got, want)
	}
}

func TestPersonHaveBirthday(t *testing.T) {
	p := types.Person{Name: "Bob", Age: 30}
	p.HaveBirthday()
	if p.Age != 31 {
		t.Errorf("Person.HaveBirthday() Age = %d, want 31", p.Age)
	}
}
