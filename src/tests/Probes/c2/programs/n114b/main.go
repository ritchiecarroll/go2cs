package main

import "fmt"

func hold[E any](v E) any   { return &struct{ X E }{v} }
func ask[E any](a any) bool { _, ok := a.(*struct{ X E }); return ok }

// The release notes: a pointer to an unnamed struct over a type parameter is one type in two generic functions, in a
// program whose type arguments hold no array. n114 has such an argument and prints false here.
func main() { fmt.Println(ask[int](hold(1)), ask[string](hold(1)), ask[string](hold("s"))) }
