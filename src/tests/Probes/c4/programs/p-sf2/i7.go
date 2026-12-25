package main

import "fmt"
import "sf2/lib"
type vi7 struct{ n int }
func (v *vi7) String() string { return "vi7" }
func Show[T any, PT interface { *T; fmt.Stringer }](v T) string { return lib.Describe(PT(&v)) }
func i7() { println(Show(vi7{1})) }