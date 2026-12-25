// Package c6 is one shape.
package c6

import "fmt"

type text string

func (t text) String() string { return "text " + string(t) }

type Stringer struct{ fmt.Stringer }

func use(f func() string) string { return f() }

type Label struct{ Stringer }

func Run() string {
	l := Label{Stringer{text("a")}}
	var s fmt.Stringer = l
	_, ok := any(&l).(fmt.Stringer)
	f := l.String
	l.Stringer.Stringer = text("b")
	defer l.String()
	return use(l.String) + fmt.Sprint(f(), l.String(), s.String(), ok, l, &l)
}
