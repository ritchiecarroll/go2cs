package main

import (
	"fmt"
	"testing"
)

type fakeT struct {
	name string
	testing.TB
}

func (t *fakeT) Name() string { return t.name }

type fake2 struct {
	testing.TB
}

func (t *fake2) Errorf(format string, args ...any) { fmt.Printf(format+"\n", args...) }
func (t *fake2) Helper()                            {}

func use(tb testing.TB) string { return tb.Name() }

func check(tb testing.TB) { tb.Helper(); tb.Errorf("bad %d", 3) }

func main() {
	f := &fakeT{name: "one"}
	fmt.Println(use(f))
	check(&fake2{})
	f = &fakeT{name: "two", TB: f}
	fmt.Println(use(f), f.TB.Name())
}
