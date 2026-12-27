package main

import "fmt"

// A constraint that lists only a struct type: its array's length is the struct's own, and every zero is built.

type boxOf[T holder] struct {
	n int
	v T
}

func boxVar[T holder]() boxOf[T] { var b boxOf[T]; return b }

func boxResult[T holder]() (b boxOf[T], err error) { return }

func boxNew[T holder]() *boxOf[T] { return new(boxOf[T]) }

func boxMade[T holder]() []boxOf[T] { return make([]boxOf[T], 1) }

func boxMiss[T holder](m map[int]boxOf[T]) boxOf[T] { return m[0] }

func boxLocal[T holder]() any {
	type loc struct{ v T }
	var l loc
	return l
}

func boxUnnamed[T holder]() any { var s struct{ V T }; return s }

func structArms() {
	type h = struct{ A [2]int }
	r, _ := boxResult[h]()
	fmt.Println(boxVar[h](), r, *boxNew[h](), boxMade[h](), boxMiss(map[int]boxOf[h]{}), boxLocal[h](), boxUnnamed[h]())
	b := boxVar[h]()
	b.v.A[1] = 7
	c := b
	c.v.A[0] = 8
	fmt.Println(b, c, boxOf[h]{}.v.A)
}
