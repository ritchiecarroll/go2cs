package main

import "fmt"

func First[T ~int](v T) int {
	x := struct{ V T }{v}
	return int(x.V)
}

func Hold[T any](v T) *struct{ V T } { return &struct{ V T }{v} }

func main() { fmt.Println(First(1), Hold("s").V) }
