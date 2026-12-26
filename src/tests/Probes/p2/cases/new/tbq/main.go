package main

import (
	"fmt"
	"testing"
)

type mockT struct {
	testing.T
	n int
}

type plain struct{ t testing.T }

func helped(t testing.TB) string { t.Helper(); return fmt.Sprintf("%T", t) }

func main() {
	m := &mockT{n: 3}
	m.Fail()
	fmt.Println(m.Failed(), m.n, helped(m))
	var x any = &plain{}
	_, ok := x.(testing.TB)
	fmt.Println(ok)
}
