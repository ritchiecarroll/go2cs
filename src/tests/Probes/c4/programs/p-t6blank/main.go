package main

import "fmt"

type A struct{ b B }
type B struct{ _ []A; n int }

func main() {
	var a A
	fmt.Println(a.b.n)
}
