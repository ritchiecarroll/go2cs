package lib

import "fmt"

type Holder struct{ F struct{ X int } }

func Make() struct{ X int }        { return struct{ X int }{4} }
func Take(v struct{ X int })       { fmt.Println("take", v) }
func Show[T any](v T) T            { fmt.Println("show", v); return v }
func Pair[T any](a, b T) []T       { return []T{a, b} }
func Ptr[T any](p *T) T            { return *p }
func Sl[T any](s []T) T            { return s[0] }
func Eq[T comparable](a, b T) bool { return a == b }
