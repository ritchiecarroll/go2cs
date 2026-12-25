// Package c19: an error below a struct, in this package, and context-like depth.
package c19

import (
	"errors"
	"io"
)

type inner struct {
	error
	io.Reader
}

type S struct{ inner }

type T struct{ *inner }

func (T) Error() string { return "own" }

func Run() string {
	s := S{inner{errors.New("e"), nil}}
	t := T{&s.inner}
	var e, f error = s, t
	_, ok := any(s).(io.Reader)
	if ok {
		return e.Error() + f.Error() + " reader"
	}
	return e.Error() + f.Error()
}
