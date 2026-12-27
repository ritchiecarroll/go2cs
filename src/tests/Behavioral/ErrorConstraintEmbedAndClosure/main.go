// A type argument that is a pointer to a struct embedding error, for another package's generic type and function and for this
// package's own; and closures.go, a type assertion to the type parameter inside a closure.
package main

import (
	"errors"
	"fmt"

	"ErrorConstraintEmbedAndClosure/lib"
)

type wrapErr struct{ error }

type codeErr struct {
	error
	code int
}

func (c *codeErr) Unwrap() error { return c.error }

type deepErr struct{ wrapErr }

type mine[E error] struct{ v E }

func (m mine[E]) text() string { return m.v.Error() }

func own[E error](v E) string { return v.Error() }

func main() {
	var a lib.Errs[*wrapErr]
	a.Add(&wrapErr{errors.New("one")})
	a.Add(&wrapErr{errors.New("two")})
	fmt.Println(a.Texts(), a.Find(fmt.Errorf("x: %w", &wrapErr{errors.New("in")})), a.Find(errors.New("no")))

	var b lib.Errs[*codeErr]
	b.Add(&codeErr{errors.New("code"), 3})
	fmt.Println(b.Texts(), b.Find(&codeErr{errors.New("in"), 4}))

	fmt.Println(lib.Text(&wrapErr{errors.New("func")}), lib.Text(&deepErr{wrapErr{errors.New("deep")}}))
	fmt.Println(mine[*wrapErr]{&wrapErr{errors.New("mine")}}.text(), own(&deepErr{wrapErr{errors.New("own")}}))

	closures()
}
