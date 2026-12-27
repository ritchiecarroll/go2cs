package lib

import (
	"fmt"
	"strings"
)

// Messager and Wide are aliases of interfaces without a name, for which no witness is written.
type Messager = interface{ Message() string }
type Wide = interface {
	Message() string
	ID() int
}

type Entity interface {
	ID() int
	Message() string
}
type Named interface{ Message() string }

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

// Watch is joined to none of them: it has the caller's slice, and sees what f writes to it.
func Watch[E Entity](xs []E, f func()) string {
	s := first(xs)
	f()
	return s + " " + first(xs)
}

func first[E Entity](xs []E) string { return xs[0].Message() }
