package main

import (
	"fmt"

	"P3F6w/lib"
)

type boolEntry struct{ e lib.Entry[string, bool] }

func (b boolEntry) Key() string { return b.e.Key() }

type strVia struct{ v lib.ViaStruct[string] }

func (s strVia) Name() string { return s.v.Name() }

type sameB struct{ s lib.Same[string, bool] }

func (s sameB) Tag() string { return s.s.Tag() }

func main() {
	var a lib.Keyed = lib.Entry[string, int]{K: "ki", V: 1}
	var b lib.Keyed = boolEntry{lib.Entry[string, bool]{K: "kb", V: true}}
	var c lib.Namer = lib.ViaStruct[int]{Base: lib.Base{ID: "vi"}}
	var d lib.Namer = strVia{lib.ViaStruct[string]{Base: lib.Base{ID: "vs"}}}
	var e lib.Tagged[int] = lib.Same[int, int]{}
	var f lib.Tagged[bool] = sameB{}
	fmt.Println(a.Key(), b.Key(), c.Name(), d.Name(), e.Tag(), f.Tag())
}
