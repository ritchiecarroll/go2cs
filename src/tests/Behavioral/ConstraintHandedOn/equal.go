package main

import "fmt"

// Equal constraints written in place are one interface: the one that hands its type parameter on to an equal one does not
// inherit itself, and still inherits the narrower one that both hand theirs to.
func eqFirst[T interface {
	~int | ~int64
	String() string
}](a, b T) string {
	return eqSecond(a+b) + a.String()
}

func eqSecond[T interface {
	~int | ~int64
	String() string
}](a T) string {
	return eqThird(a) + eqThird(a+1)
}

func eqThird[T interface{ String() string }](a T) string { return "<" + a.String() + ">" }

type eqBox[T interface {
	~int | ~int64
	String() string
}] struct{ v T }

func (b eqBox[T]) show() string { return eqSecond(b.v) }

type eqNum int

func (n eqNum) String() string { return fmt.Sprint("n", int(n)) }

func equal() { fmt.Println(eqFirst(eqNum(1), 2), eqBox[eqNum]{7}.show()) }
