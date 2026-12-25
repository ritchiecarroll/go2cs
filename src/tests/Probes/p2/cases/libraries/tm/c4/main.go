package main

import (
	"fmt"
	"pgregory.net/rapid"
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

type model struct {
	rapid.TB
	n int
}

func main() {
	run("ok", func(s *stub) {
		rapid.Check(s, func(t *rapid.T) {
			n := rapid.IntRange(0, 9).Draw(t, "n")
			if n > 9 {
				t.Fatalf("n %d", n)
			}
		})
	})
	g := rapid.SliceOfN(rapid.IntRange(0, 5), 3, 3)
	fmt.Println(len(g.Example(1)), g.Example(7)[0] < 6)
	run("make", func(s *stub) { m := model{TB: s, n: 1}; m.Helper(); m.Logf("m %d", m.n) })
}
