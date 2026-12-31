package lib

import (
	"fmt"
	"strings"
)

// Messager, Wide and Holder are aliases of interfaces without a name.
type Messager = interface{ Message() string }
type Wide = interface {
	Named
	ID() int
}

type Entity interface {
	ID() int
	Messager
}
type Named interface{ Message() string }
type Again = Messager
type Holder[T any] = interface{ Get() T }

// Spelled has Messager's method without embedding it: Go compares the methods, a C# clause the names.
type Spelled interface {
	ID() int
	Message() string
}

func Written[E Spelled](xs []E, f func()) string {
	s := Join(xs)
	f()
	return s + "|" + Join(xs)
}

// Get returns the last element's value, after f.
func Get[T any, H Holder[T]](hs []H, f func()) T {
	f()
	return hs[len(hs)-1].Get()
}

func Join[S Messager](xs []S) string {
	var ss []string
	for _, x := range xs {
		ss = append(ss, x.Message())
	}
	return strings.Join(ss, " ")
}

func texts[S Messager](xs []S) (r string) {
	for _, x := range xs {
		r += x.Message() + ";"
	}
	return
}

func Names[S Named](xs []S) (r string) {
	for _, x := range xs {
		r += x.Message() + ","
	}
	return
}

// List and Two hand their slice to a function under the alias, Aliased is under one itself.
func List[E Entity](xs []E) string { return fmt.Sprint(xs[0].ID(), " ", Join(xs), " ", texts(xs)) }
func Two[E Entity](xs []E) string  { return List(xs) + "|" + fmt.Sprint(len(xs)) }
func Aliased[E Wide](xs []E) string {
	return fmt.Sprint(xs[0].ID(), " ", Names(xs))
}

// Watch sees what f writes to the slice.
func Watch[E Entity](xs []E, f func()) string {
	s := first(xs)
	f()
	return s + " " + first(xs)
}

func first[E Entity](xs []E) string { return xs[0].Message() }
