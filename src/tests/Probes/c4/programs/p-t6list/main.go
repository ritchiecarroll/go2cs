package main

import "fmt"

type List[T any] []T
type A struct{ b B }
type B struct{ kids List[A] }

func main() {
	var a A
	a.b.kids = append(a.b.kids, A{})
	fmt.Println(len(a.b.kids))
}
