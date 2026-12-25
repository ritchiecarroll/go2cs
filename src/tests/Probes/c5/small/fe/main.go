package main

import "fmt"

type Marker[U any] interface{ Name() string }
type Far[E any] struct{ E E }

func (Far[E]) Name() string { return "far" }
func NameOf[T Marker[U], U any](t T, u U) string { return t.Name() }

func main() { fmt.Println(NameOf(Far[int]{1}, 1)) }
