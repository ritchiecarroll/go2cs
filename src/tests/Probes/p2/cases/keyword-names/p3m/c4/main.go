package main

import (
	"fmt"

	"example.com/probe/lib2"
)

type ask1 struct{ lib2.NamedBigAsks }
type ask2 struct {
	*lib2.HoldsBigAsks
	extra2
}
type extra2 struct{ m int }

func (extra2) Other() string { return "o" }

type ask3 struct{ *ask1 }

func main() {
	a1 := ask1{lib2.NamedBigAsks{BigAsks: lib2.Asker{N: "q"}}}
	a2, a3 := ask2{&lib2.HoldsBigAsks{BigAsks: lib2.Asker{N: "q"}}, extra2{}}, ask3{&a1}
	fmt.Println(lib2.Ask[int](a1, 4), lib2.Ask[int](&a1, 5))
	fmt.Println(lib2.Ask[int](a2, 4), lib2.Ask[int](&a2, 5))
	fmt.Println(lib2.Ask[int](a3, 4), lib2.Ask[int](&a3, 5))
}
