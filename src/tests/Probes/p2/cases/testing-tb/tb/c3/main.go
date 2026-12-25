package main

import (
	"flag"
	"fmt"
	"testing"
)

type stub struct {
	testing.TB
	logs []string
}

func (s *stub) Helper()                   {}
func (s *stub) Errorf(f string, a ...any) { s.logs = append(s.logs, fmt.Sprintf(f, a...)) }
func (s *stub) Name() string              { return "stub" }

type TestingT interface {
	Errorf(format string, args ...any)
}
type helper interface{ Helper() }

func check(t TestingT) {
	if h, ok := t.(helper); ok {
		h.Helper()
	}
	t.Errorf("bad %d", 3)
}

type val struct{ flag.Value }
type gen[T testing.TB] struct{ t T }
type gent[T any] struct {
	testing.TB
	v T
}

func (g gen[T]) name() string { return g.t.Name() }

func main() {
	s := &stub{}
	check(s)
	var tb testing.TB = s
	tb.Errorf("x")
	fmt.Println(s.logs, tb.Name(), gen[testing.TB]{s}.name(), gen[*stub]{s}.name())
	g := gent[int]{s, 1}
	tb = g
	fmt.Println(tb.Name())
	tb = &g
	fmt.Println(tb.Name())
	x := struct{ testing.TB }{s}
	tb = x
	fmt.Println(tb.Name())
	tb = &x
	fmt.Println(tb.Name())
}
