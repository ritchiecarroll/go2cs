// Package over declares generics under the constraints of package api.
package over

import (
	"fmt"

	"UnnamedConstraintParameter/api"
)

func M[T api.Marker[U], U fmt.Stringer](t T, u U) string { return t.Name() + " " + u.String() }
func F[T api.Free[U], U any](t T, u U) string            { return t.Name() + fmt.Sprintf(" %T", u) }
func N[T api.Num[U], U ~int | ~string](t T, u U) string  { return t.Name() + fmt.Sprintf(" %v", u) }
func H[T api.Hid[U], U any](t T, u U) string             { var m api.Hid[U] = t; return fmt.Sprintf("%T %T", m, u) }

type Reg[T api.Free[U], U any] struct{ Ts []T }

func (r *Reg[T, U]) Add(t T) *Reg[T, U] { r.Ts = append(r.Ts, t); return r }
func (r *Reg[T, U]) All() (s string) {
	for _, t := range r.Ts {
		s += t.Name() + ","
	}
	return
}
func inner[T api.Free[U], U any](t T) string      { return "[" + t.Name() + "]" }
func Outer[T api.Free[U], U any](t T, u U) string { return inner[T, U](t) + F(t, u) }
