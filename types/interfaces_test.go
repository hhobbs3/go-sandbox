package types_test

import (
	"testing"
	"go-basics-example/types"
)

type testSpeaker struct{
	msg string
}

func (t testSpeaker) Speak() string { return t.msg }

func TestDogSpeak(t *testing.T) {
	d := types.Dog{}
	if got := d.Speak(); got != "Woof" {
		t.Errorf("Dog.Speak() = %q, want %q", got, "Woof")
	}
}

func TestCatSpeak(t *testing.T) {
	c := types.Cat{}
	if got := c.Speak(); got != "Meow" {
		t.Errorf("Cat.Speak() = %q, want %q", got, "Meow")
	}
}
