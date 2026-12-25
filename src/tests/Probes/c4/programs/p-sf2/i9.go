package main

import (
	"fmt"

	"sf2/lib"
)

type pv struct{ n int }

func (v pv) String() string { return fmt.Sprint(v.n) }

type set[T any] interface { *T; Set(string); fmt.Stringer }
type sv struct{ s string }

func (v *sv) Set(s string)   { v.s = s }
func (v *sv) String() string { return v.s }

func Show2[T any, PT set[T]](v T) string { p := PT(&v); p.Set("q"); return lib.Describe(p) + lib.Describe(PT(&v)) }
func Show3[T any, PT interface { *T; fmt.Stringer }](v PT) string { return lib.Describe(v) + lib.Shp(v) }
func i9() { println(Show2(sv{"a"}), Show3(&sv{"b"})) }
