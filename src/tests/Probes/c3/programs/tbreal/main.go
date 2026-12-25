package main

import (
	"fmt"
	"testing"
)

var _ testing.TB = (*testing.T)(nil)
var _ testing.TB = (*testing.B)(nil)

type wrap struct{ testing.TB }

func (w wrap) Name() string { return "wrapped" }

type deep struct{ *wrap }

func name(t testing.TB) string { return t.Name() }

func isTB(v any) bool { _, ok := v.(testing.TB); return ok }

func main() {
	w := wrap{&testing.T{}}
	fmt.Println(name(w), name(&w), name(deep{&w}), w.Failed())
	fmt.Println(isTB(w), isTB(&w), isTB(deep{&w}), isTB(&testing.T{}), isTB(1))
	_, ok := w.TB.(*testing.T)
	fmt.Println(ok)
	defer func() { fmt.Println("nil TB:", recover() != nil) }()
	name(wrap{}.TB)
}
