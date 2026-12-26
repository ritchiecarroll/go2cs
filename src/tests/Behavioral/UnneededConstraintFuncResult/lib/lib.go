// Package lib has generics whose bodies call no method of the type parameter's constraint.
package lib

import "fmt"

type Failure interface{ Error() string }

func Zero[E Failure](f func() E) string { var z E; return fmt.Sprintf("%T %T", z, []E{}) }

func Two[E Failure](f func() (E, error)) string {
	e, err := f()
	return fmt.Sprintf("%T %v", []E{e}, err)
}

func Arg[A any, E Failure](a A, f func(A) (E, error)) []any {
	e, _ := f(a)
	return []any{e, &e, map[string]E{}}
}
