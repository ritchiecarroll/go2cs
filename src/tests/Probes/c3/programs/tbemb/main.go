package main

import (
	"fmt"
	"testing"
)

type fake struct {
	testing.TB
	n int
}

func (f *fake) Errorf(format string, args ...any) { f.n++; fmt.Printf(format+"\n", args...) }
func (f *fake) Helper()                           {}

func check(t testing.TB, ok bool) {
	t.Helper()
	if !ok {
		t.Errorf("check failed %d", 1)
	}
}

func main() {
	f := &fake{}
	check(f, true)
	check(f, false)
	fmt.Println(f.n, f.TB == nil)
}
