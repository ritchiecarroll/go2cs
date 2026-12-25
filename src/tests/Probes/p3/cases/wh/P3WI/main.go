package main

import (
	"fmt"

	"P3WI/lib"
	"P3WI/mid"
)

type myTag string

func (t myTag) Name() string { return "my " + string(t) }

func use[T lib.Marker[U], U any](t T, u U) string { return lib.NameOf(t, u) + "!" }

type box struct {
	m lib.Marked[lib.Tag, string]
	h lib.Hold[lib.Listed[int], []int]
}

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
	var a lib.Marked[lib.Tag, int] = lib.MakeInt()
	var b lib.TagInt = a
	b.V = "main"
	fmt.Println(a.Name(), b.Name(), mid.Keep(b).Name(), mid.Last == b)
	fmt.Println(lib.Keyed[lib.Tag, bool]{V: "z"}.Key())
	var bx box
	bx.m = lib.MakeStr()
	bx.h.V.Elems = []int{4, 5}
	fmt.Println(bx.m, bx.h.First(), lib.Zero[lib.Listed[bool], []bool]() == nil)
	s := lib.NewStore[string, lib.CM[string, int]]()
	s.Put("own", lib.CM[string, int]{"o": 1})
	old := lib.Counter
	lib.Counter = s
	mid.Fill(lib.Counter)
	fmt.Println(s.Get("own"), s.Get("mid"), old.Get("x"), lib.Counter == s)
	fmt.Println(lib.NameOf(lib.Tag("q"), 1), use(lib.Tag("r"), 2), use(myTag("s"), "t"))
	own := lib.Marked[myTag, int]{V: "o", U: 3}
	fmt.Println(own, own.Name())
	var x any = a
	_, isInt := x.(lib.Marked[lib.Tag, int])
	_, isStr := x.(lib.Marked[lib.Tag, string])
	_, isAlias := x.(lib.TagInt)
	fmt.Println(isInt, isStr, isAlias)
	fmt.Printf("%T %T %T\n", a, bx.h, s)
}
