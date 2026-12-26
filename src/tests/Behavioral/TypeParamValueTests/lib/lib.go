// Package lib tests a value against its own type parameter, for a caller in another package.
package lib

import (
	"errors"
	"fmt"
)

type Failure interface{ Error() string }

type Lib struct{}

func (*Lib) Error() string { return "lib" }

func Kind[E Failure](f func() E, x any) string {
	switch y := x.(type) {
	case E:
		return "E " + y.Error()
	case []E:
		return fmt.Sprint("[]E ", len(y))
	}
	return "no " + f().Error()
}

func Self(x any) string { return Kind(func() *Lib { return &Lib{} }, x) }

func Find[E Failure](f func() (E, error), err error) string {
	e, _ := f()
	if errors.As(err, &e) {
		return "as " + e.Error()
	}
	return "not"
}
