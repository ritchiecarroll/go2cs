// A value asked for testing.TB at run time, where no declaration says that its type has the methods: Go's T, B and F have them,
// with the unexported one, and so does a struct that embeds one of them or a TB. Such a struct holds a testing.T by value here too.
package main

import (
	"fmt"
	"testing"
)

type holdsTB struct{ testing.TB }
type holdsPointer struct{ *testing.T }
type holdsValue struct {
	testing.T
	n int
}
type holdsB struct{ testing.B }
type field struct {
	n int
	t testing.T
}

type named interface {
	testing.TB
	Name() string
}
type runner interface {
	testing.TB
	Run(string, func(*testing.T)) bool
}

// own has a method private of its own package, which is not TB's.
type own struct{ holdsNothing }
type holdsNothing struct{}

func (own) private() {}

func try(what string, f func()) {
	defer func() { fmt.Println(what+":", recover()) }()
	f()
}

func is[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func kind(v any) string {
	switch v.(type) {
	case runner:
		return "runner"
	case testing.TB:
		return "TB"
	}
	return "neither"
}

func helped(t testing.TB) string {
	t.Helper()
	return fmt.Sprintf("%T", t)
}

func main() {
	for _, e := range []struct {
		name string
		v    any
	}{
		{"*T", &testing.T{}}, {"*B", &testing.B{}}, {"*F", &testing.F{}}, {"T", testing.T{}},
		{"holdsTB", holdsTB{}}, {"*holdsTB", &holdsTB{}},
		{"holdsPointer", holdsPointer{}}, {"*holdsPointer", &holdsPointer{}},
		{"holdsValue", holdsValue{}}, {"*holdsValue", &holdsValue{}}, {"*holdsB", &holdsB{}},
		{"*field", &field{}}, {"own", own{}}, {"nil", nil},
	} {
		fmt.Println(e.name, kind(e.v), is[testing.TB](e.v), is[named](e.v), is[runner](e.v))
		try("  TB", func() { _ = e.v.(testing.TB) })
		try("  named", func() { _ = e.v.(named) })
		try("  runner", func() { _ = e.v.(runner) })
	}

	// What the assertion gives is the value itself, not a copy of it.
	t := &testing.T{}
	any(t).(testing.TB).Fail()
	fmt.Println(t.Failed(), any(t).(testing.TB) == testing.TB(t))

	// A testing.T held by value.
	m := &holdsValue{n: 3}
	m.Fail()
	fmt.Println(m.Failed(), m.n, helped(m), helped(&holdsB{}))
	f := &field{n: 2}
	f.t.Fail()
	fmt.Println(f.t.Failed(), f.n)
	var x, y any = holdsValue{}, holdsValue{}
	try("two holdsValue", func() { fmt.Println(x == y) })
	x, y = testing.T{}, testing.T{}
	try("two T", func() { fmt.Println(x == y) })
	x, y = testing.M{}, testing.M{}
	try("two M", func() { fmt.Println(x == y) })
	x, y = testing.InternalTest{}, testing.InternalTest{}
	try("two InternalTest", func() { fmt.Println(x == y) })
	x, y = testing.CoverBlock{Line0: 1}, testing.CoverBlock{Line0: 1}
	try("two CoverBlock", func() { fmt.Println(x == y) })
}
