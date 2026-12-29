// Package lib asks for variadic methods of its own.
package lib

import "fmt"

type S struct{ N int }

func (s S) arg(a int, b string, c ...int) string { return fmt.Sprint("S.arg ", s.N, a, b, len(c), c) }
func (s S) plain() string                        { return fmt.Sprint("S.plain ", s.N) }

type P struct{ N int }

func (p *P) arg(a int, b string, c ...int) string {
	if p == nil {
		return "nil P"
	}
	p.N++
	for i := range c {
		c[i]++
	}
	return fmt.Sprint("P.arg ", p.N, a, b, c)
}

type arger interface {
	arg(int, string, ...int) string
}
type Arger interface {
	arg(int, string, ...int) string
}
type Mid struct{ S }
type MidP struct{ *P }
type Hold struct{ Arger }
type L struct{ log []string }

func (l *L) printf(f string, a ...any) { l.log = append(l.log, fmt.Sprintf(f, a...)) }
func (l *L) Log() []string             { return l.log }

type G[T any] struct{ V T }

func (g G[T]) arg(a int, b string, c ...int) string { return fmt.Sprint("G.arg ", g.V, a, b, c) }

func Asks(v any) bool {
	_, ok := v.(interface {
		arg(int, string, ...int) string
	})
	return ok
}
func Call(v any) string {
	x, ok := v.(arger)
	if !ok {
		return "no"
	}
	c := []int{7, 8}
	f := x.arg
	r := x.arg(1, "a") + "; " + x.arg(2, "b", 3, 4) + "; " + x.arg(3, "c", c...) + "; " + f(4, "d", 5)
	return r + fmt.Sprint(" ", c)
}

// Later calls the method after a change.
func Later(v any, change func()) string {
	x := v.(interface {
		arg(int, string, ...int) string
	})
	f := x.arg
	change()
	return x.arg(1, "x") + "; " + f(2, "y", 1)
}
func Printf(v any, f string, a ...any) bool {
	x, ok := v.(interface{ printf(string, ...any) })
	if ok {
		x.printf(f, a...)
		x.printf("none")
	}
	return ok
}
func Many(v any) string {
	x, ok := v.(interface {
		plain() string
		arg(int, string, ...int) string
	})
	if !ok {
		return "no"
	}
	return x.plain() + x.arg(9, "m")
}
