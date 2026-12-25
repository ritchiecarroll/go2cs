package lib

import "errors"

type Named func() error

var Var func() error = F
var VarAny = func() any { return errors.New("x") }

func F() error            { return nil }
func Mk() func() any      { return func() any { return errors.New("x") } }
func MkErr() func() error { return func() error { return errors.New("x") } }
func MkNamed() Named      { return F }
func Any() any            { return F }
func AnyLit() any         { return func() any { return errors.New("x") } }
func Is(v any) (bool, bool) {
	_, a := v.(func() error)
	_, b := v.(func() any)
	return a, b
}
