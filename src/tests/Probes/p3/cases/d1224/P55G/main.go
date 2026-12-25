// Nil pointers on the way to an empty method and to an embedded interface.
package main

import (
	"fmt"

	"P55G/lib"
)

type q1 struct{ lib.Quiet }
type q4 struct{ *lib.QuietP }
type l1 struct{ lib.HoldsSealer }
type l4 struct {
	lib.Sealer
	n int
}

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	return f()
}

func main() {
	var p1 *q1
	var p4 *q4
	var pl1 *l1
	var pl4 *l4
	fmt.Println(1, try(func() string { return lib.Seal(p1) }))
	fmt.Println(2, try(func() string { return lib.Seal(p4) }))
	fmt.Println(3, try(func() string { return lib.Seal(q4{}) }))
	fmt.Println(4, try(func() string { return lib.Seal(&q4{}) }))
	fmt.Println(5, try(func() string { return lib.Seal(pl1) }))
	fmt.Println(6, try(func() string { return lib.Seal(l1{}) }))
	fmt.Println(7, try(func() string { return lib.Seal(l4{}) }))
	fmt.Println(8, try(func() string { return lib.Seal(&l4{}) }))
	fmt.Println(9, try(func() string { return lib.Seal(pl4) }))
	fmt.Println(10, try(func() string { return lib.Seal(q1{}) }), try(func() string { return lib.Seal(&q1{}) }))
}
