package main

import (
	"errors"
	"fmt"
	qt "github.com/frankban/quicktest"
	"testing"
)

type stub struct {
	testing.TB
	logs []string
}

func (s *stub) Helper()                   {}
func (s *stub) Name() string              { return "stub" }
func (s *stub) Cleanup(f func())          { s.logs = append(s.logs, "cleanup") }
func (s *stub) Log(a ...any)              { s.logs = append(s.logs, fmt.Sprint(a...)) }
func (s *stub) Logf(f string, a ...any)   { s.logs = append(s.logs, fmt.Sprintf(f, a...)) }
func (s *stub) Error(a ...any)            { s.logs = append(s.logs, "E "+fmt.Sprint(a...)) }
func (s *stub) Errorf(f string, a ...any) { s.logs = append(s.logs, "E "+fmt.Sprintf(f, a...)) }
func (s *stub) Fatal(a ...any)            { s.logs = append(s.logs, "F "+fmt.Sprint(a...)); panic(s) }
func (s *stub) Fatalf(f string, a ...any) {
	s.logs = append(s.logs, "F "+fmt.Sprintf(f, a...))
	panic(s)
}
func (s *stub) FailNow()     { s.logs = append(s.logs, "failnow"); panic(s) }
func (s *stub) Fail()        { s.logs = append(s.logs, "fail") }
func (s *stub) Failed() bool { return len(s.logs) > 0 }

func run(name string, f func(s *stub)) {
	s := &stub{}
	defer func() {
		r := recover()
		fmt.Println(name, len(s.logs), r != nil, r == any(s))
		for _, l := range s.logs {
			fmt.Printf("  %.300q\n", l)
		}
	}()
	f(s)
}

func main() {
	run("eq", func(s *stub) {
		c := qt.New(s)
		c.Check(3, qt.Equals, 3)
		c.Check(3, qt.Equals, 4)
		c.Assert([]int{1}, qt.DeepEquals, []int{2})
	})
	run("err", func(s *stub) {
		c := qt.New(s)
		c.Check(errors.New("x"), qt.ErrorMatches, "y")
		c.Check(nil, qt.IsNotNil)
		c.Assert("abc", qt.Contains, "b")
	})
	c := qt.New(&stub{})
	var tb testing.TB = c
	fmt.Println(tb.Name(), c.Name())
}
