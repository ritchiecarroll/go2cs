package main

import (
	"fmt"
	"maps"
	"slices"
)

var _ = slices.Sorted[int]
var _ = maps.Keys[map[int]int]

type structPtr[T any] interface{ *T }
type Box[T any] struct{ V T }

func box[T any](v T) Box[T]                         { return Box[T]{v} }
func sum[S ~[]E, E any](s S) int                    { return len(s) }
func add[P structPtr[T], T any](o P) string         { return fmt.Sprintf("%T %+v", o, *o) }
func addAll[P structPtr[T], T any](o ...P) string   { return fmt.Sprintf("%T %d", o, len(o)) }
func two[P structPtr[T], T, U any](o P, u U) string { return fmt.Sprintf("%+v %+v", *o, u) }

func main() {
	f := func() string { return add(&struct{ A int }{1}) }
	fmt.Println(f(), add(&struct{ A int }{2}))
}
