package main

import (
	"fmt"
	"testing"
)

type suite struct {
	*testing.T
	n int
}
type bench struct{ *testing.B }
type fuzz struct{ *testing.F }
type outer struct{ suite }

func (s suite) Name() string { return "suite" }

func helper(t testing.TB) string { t.Helper(); return t.Name() }

func main() {
	s := suite{&testing.T{}, 1}
	fmt.Println(helper(s), helper(&s), helper(outer{s}), s.Failed(), s.T.Name() == "")
	fmt.Println(helper(bench{&testing.B{}}) == "", helper(fuzz{&testing.F{}}) == "")
	fmt.Println(s == suite{s.T, 1}, any(s) == any(s))
}
