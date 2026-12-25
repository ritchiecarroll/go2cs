package main

import (
	"fmt"
	"runtime"
)

type CA chan [3]int
type PA *[3]int
type SP []*[3]int
type SA [][3]int
type MA map[string][3]int
type MK map[[3]int]bool
type AA [3]int
type ST struct{ A [3]int }
type SM []map[[3]int]bool
type PP struct{ P *[3]int }

func zero[T any]() any       { var z T; return z }
func box[T any](v T) any     { return v }
func isZero[T any](v T) bool { var z T; return any(v) == any(z) }

func try(id string, f func() any) {
	defer func() {
		r := recover()
		_, rt := r.(runtime.Error)
		_, ta := r.(*runtime.TypeAssertionError)
		fmt.Println(id, "|", r, "|", rt, ta)
	}()
	fmt.Println(id, "=", f())
}

func main() {
	var v any = 5
	try("CA", func() any { return v.(CA) })
	try("PA", func() any { return v.(PA) })
	try("SP", func() any { return v.(SP) })
	try("SA", func() any { return v.(SA) })
	try("MA", func() any { return v.(MA) })
	try("MK", func() any { return v.(MK) })
	try("AA", func() any { return v.(AA) })
	try("ST", func() any { return v.(ST) })
	try("SM", func() any { return v.(SM) })
	try("PP", func() any { return v.(PP) })
	v = nil
	try("CA nil", func() any { return v.(CA) })
	try("PA nil", func() any { return v.(PA) })
	v = CA(nil)
	try("CA held", func() any { return v.(int) })
	try("CA stringer", func() any { return v.(fmt.Stringer) })
	v = PA(nil)
	try("PA held", func() any { return v.(int) })
	v = SP{}
	try("SP held", func() any { return v.(int) })

	p2, p3 := any((*[2]int)(nil)), any((*[3]int)(nil))
	fmt.Println("direct", p2 == p3)
	fmt.Println("generic", box((*[2]int)(nil)) == box((*[3]int)(nil)), zero[*[2]int]() == p3, zero[*[2]int]() == zero[*[3]int](), zero[*[2]int]() == p2, isZero((*[2]int)(nil)))
	m := map[any]int{zero[*[2]int](): 2, zero[*[3]int](): 3}
	fmt.Println("map", len(m), m[p2], m[p3])
}
