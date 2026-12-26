// TypeParamValueTests: a generic function tests a value against its type parameter: a type switch case, an assertion, errors.As on a
// variable of the type. The type argument comes from a func that returns it, or from a value, and is a pointer, a value
// type and an interface. Only the type itself may match, never another type with the same methods.
package main

import (
	"errors"
	"fmt"

	"go2cs/TypeParamValueTests/lib"
)

type failure interface{ Error() string }

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api " + a.Msg }

type other struct{}

func (*other) Error() string { return "other" }

type code int

func (c code) Error() string { return fmt.Sprint("code ", int(c)) }

func sw[E failure](f func() E, x any) string {
	switch y := x.(type) {
	case E:
		return "E " + y.Error()
	case []E:
		return fmt.Sprint("[]E ", len(y))
	}
	return "no " + f().Error()
}

func ctor[E failure](f func() (E, error), x any) string {
	switch y := x.(type) {
	case E:
		return "E " + y.Error()
	}
	e, _ := f()
	return fmt.Sprintf("no %T %s", e, e.Error())
}

func as[E failure](mk func() E, err error) string {
	e := mk()
	if errors.As(err, &e) {
		return "as " + e.Error()
	}
	return "not"
}

type emb interface{ error }

func asOwn[E failure](v E, err error) string {
	e := v
	if errors.As(err, &e) {
		return "as " + e.Error()
	}
	return "not"
}

func asVar[E failure](v E, err error) string {
	var e E
	if errors.As(err, &e) {
		return "as " + e.Error()
	}
	return "not " + v.Error()
}

func asEmb[E emb](v E, err error) string {
	e := v
	if errors.As(err, &e) {
		return "as " + e.Error()
	}
	return "not"
}

// swErr's constraint is error itself.
func swErr[E error](f func() E, x any) string {
	switch y := x.(type) {
	case E:
		return "E " + y.Error()
	}
	return "no " + f().Error()
}

// swNone calls no method of E.
func swNone[E error](f func() (E, error), x any) string {
	_, ok := x.(E)
	switch x.(type) {
	case E:
		return fmt.Sprint("E ", ok)
	}
	return fmt.Sprint("no ", ok)
}

// callOne and callTwo test nothing: a call projects their funcs, also where it writes the type arguments.
func callOne[E failure](f func() E) string { return f().Error() }

func callTwo[E failure, C any](f func(c C) (E, error), c C) string {
	e, _ := f(c)
	return e.Error()
}

func newAPI() (*APIError, error) { return &APIError{"c"}, nil }

func main() {
	mk := func() *APIError { return &APIError{"x"} }
	mkc := func() code { return 7 }
	mkf := func() failure { return code(8) }
	for _, x := range []any{mk(), &other{}, code(3), []*APIError{nil}, []*other{}, []code{1}, []failure{}, &lib.Lib{}, 3, nil} {
		fmt.Println(sw(mk, x), "|", sw(mkc, x), "|", sw(mkf, x), "|", ctor(newAPI, x), "|", lib.Kind(mk, x), "|", lib.Kind(mkc, x), "|", lib.Self(x))
	}
	w := fmt.Errorf("w: %w", mk())
	fmt.Println(as(mk, &other{}), as(mk, w), as(mkc, w), as(mkc, code(1)))
	fmt.Println(lib.Find(newAPI, &other{}), lib.Find(newAPI, w))
	v := &APIError{"v"}
	for _, err := range []error{w, &other{}, code(5)} {
		fmt.Println(asOwn(v, err), "|", asVar(v, err), "|", asEmb(v, err), "|", asOwn(code(1), err), "|", asEmb(code(1), err))
		fmt.Println(swErr(mk, err), "|", swErr(mkc, err), "|", swNone(newAPI, err))
	}
	fmt.Println(swErr(mk, any(v)), "|", swNone(newAPI, v))
	fmt.Println(sw[*APIError](mk, &other{}), "|", swNone[*APIError](newAPI, v), "|", callOne[*APIError](mk))
	fmt.Println(callTwo[*APIError, string](func(m string) (*APIError, error) { return &APIError{m}, nil }, "two"))
	one := callOne[*APIError]
	fmt.Println(one(mk))
}
