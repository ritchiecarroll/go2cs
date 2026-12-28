package main

import "fmt"

// The zero of a struct that holds a type parameter whose constraint no array can meet, and a struct that holds one can.

type namer interface{ Name() string }

type rec struct {
	A [2]int
	s string
}

func (r rec) Name() string { return "rec" }

type cell[T namer] struct {
	n int
	v T
}

type level[T namer] struct {
	k string
	c cell[T]
}

func (c *cell[T]) reset() { var z cell[T]; *c = z }

func cellVar[T namer]() cell[T] { var c cell[T]; return c }

func cellResult[T namer]() (c cell[T], err error) { return }

func cellNew[T namer]() *cell[T] { return new(cell[T]) }

func cellMiss[T namer](m map[int]cell[T]) cell[T] { return m[0] }

func cellMade[T namer]() []cell[T] { return make([]cell[T], 1) }

func cellArray[T namer]() [2]cell[T] { var a [2]cell[T]; return a }

func cellClosed[T namer]() cell[T] { c := make(chan cell[T]); close(c); return <-c }

func cellAddressed[T namer]() cell[T] { var c cell[T]; p := &c; p.n++; return c }

func levelVar[T namer]() level[T] { var l level[T]; return l }

func localVar[T namer]() any {
	type loc struct{ v T }
	var l loc
	return l
}

func unnamedVar[T namer]() any { var s struct{ V T }; return s }

func constrainedArms() {
	r, _ := cellResult[rec]()
	fmt.Println(cellVar[rec](), r, *cellNew[rec](), cellMiss(map[int]cell[rec]{}), cellMade[rec](), cellArray[rec]())
	fmt.Println(cellClosed[rec](), cellAddressed[rec](), levelVar[rec](), localVar[rec](), unnamedVar[rec]())
	c := cell[rec]{n: 1, v: rec{A: [2]int{1, 2}}}
	c.reset()
	c.v.A[1] = 5
	fmt.Println(c, len(cellVar[rec]().v.A))
}
