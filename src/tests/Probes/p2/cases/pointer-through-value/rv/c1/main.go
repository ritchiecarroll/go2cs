package main

import (
	"errors"
	"fmt"
)

type namer interface {
	Error() string
	Name() string
}
type plain struct{ s string }

func (p *plain) Name() string  { return "n" + p.s }
func (p *plain) Error() string { return "e" + p.s }

type other struct{ p *plain }

func (o other) Error() string { return "other" }
func (o other) As(target any) bool {
	t, ok := target.(**plain)
	if ok {
		*t = o.p
	}
	return ok
}

func attempt(f func()) {
	defer func() { fmt.Println("recovered:", recover()) }()
	f()
}

func find[E namer](err error, first E) string {
	e := first
	ok := errors.As(err, &e)
	return fmt.Sprint(ok, e.Name())
}

func main() {
	fmt.Println(find(&plain{"a"}, &plain{"z"}), find(fmt.Errorf("w %w", &plain{"a"}), &plain{"z"}), find(errors.New("q"), &plain{"z"}))
	fmt.Println(find(other{&plain{"o"}}, &plain{"z"}))
}
