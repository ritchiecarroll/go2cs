// A pointer type argument under a method constraint of a generic function: the constraint is generic and closed over the
// call's own type arguments, written in place, or declared by another package, and the pointer's element is generic.
package main

import (
	"fmt"

	"GenericConstraintProxy/lib"
)

type item struct{ n int }

type steps struct{ by int }

func (s *steps) Move(i item) item { i.n += s.by; return i }

type mover[T any] interface{ Move(T) T }

func walk[T any, M mover[T]](m M, v T) T { return m.Move(v) }

type sized struct{ n int }

func (s *sized) Len() int { return s.n }

type lener interface{ Len() int }

func size[T lener](v T) int { return v.Len() }

func inner[T interface{ Len() int }](v T) int { return v.Len() }

func innerMove[T any, M interface{ Move(T) T }](m M, v T) T { return m.Move(v) }

func main() {
	fmt.Println(size(&sized{1}), lib.Size(&sized{2}), inner(&sized{3}), lib.Inner(&sized{4}))
	fmt.Println(walk[item](&steps{2}, item{5}), lib.Walk[item](&steps{2}, item{6}), innerMove[item](&steps{2}, item{7}))
	elements()
	selfNaming()
	nestedArguments()
	closed()
	holders()
	asserted()
	numeric()
}
