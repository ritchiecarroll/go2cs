package main

import "fmt"

type W func(string) int

type Box[T any] struct{ v T }

func n(s string) int { return len(s) }

func main() {
	b := &Box[W]{n}
	fmt.Println(b.v("ab"))
	c := &Box[func(string) int]{n}
	fmt.Println(c.v("abc"))
	d := Box[W]{n}
	fmt.Println(d.v("a"))
}
