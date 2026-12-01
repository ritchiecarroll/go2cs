package main

import "fmt"

type Base[T any] struct{ id T }

func (b *Base[T]) ID() T       { return b.id }
func (b *Base[T]) SetID(v T)   { b.id = v }

type User struct {
	*Base[string]
	Name string
}

type IDer interface{ ID() string }

func main() {
	u := User{&Base[string]{"u1"}, "ann"}
	u.SetID("u2")
	var i IDer = u
	fmt.Println(u.ID(), i.ID(), u.id, u.Name)
	v := u
	v.SetID("u3")
	fmt.Println(u.ID(), v.ID())
}
