package main

import "fmt"

type Wrap[T any] struct{ items []T }

type A struct{ b B }
type B struct{ kids Wrap[A] }

func main() {
	var a A
	a.b.kids.items = append(a.b.kids.items, A{})
	fmt.Println(len(a.b.kids.items))
}
