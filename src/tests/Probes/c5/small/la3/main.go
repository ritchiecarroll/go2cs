package main

import "fmt"

type Name string
type Names []Name
type S struct{ f Names }

func main() {
	var s S
	s.f = append(s.f, "x")
	fmt.Println(s)
}
