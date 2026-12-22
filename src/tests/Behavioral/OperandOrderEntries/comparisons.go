package main

import "fmt"

// gc evaluates both sides of a comparison of structs or arrays, their calls included, and then copies each side that is not
// addressable, so a map element on the left is read after a call on the right. Each call returns what the element held.

type box struct {
	p  pt
	n  int
	in arr
}

func init() {
	var (
		me = map[string]pt{}
		ma = map[string]arr{}
		mb = map[string]box{}
		k  = "k"
	)
	old := func() {
		k = "k"
		me = map[string]pt{"k": {1, 2}, "j": {3, 4}}
		ma = map[string]arr{"k": {1, 2}}
		mb = map[string]box{"k": {pt{1, 2}, 3, arr{4, 5}}}
	}
	n := func() int { me["k"] = pt{11, 2}; ma["k"] = arr{11, 2}; mb["k"] = box{n: 11}; k = "j"; return 100 }
	p := func() pt { n(); return pt{1, 2} }
	a := func() arr { n(); return arr{1, 2} }
	id := func(q pt) pt { return q }
	line := func(name string, f func() []any) { old(); fmt.Println(append([]any{name}, f()...)...) }

	line("element == call", func() []any { return []any{me["k"] == p(), me["k"] != p()} })
	line("element != call", func() []any { return []any{me["k"] != p()} })
	line("array element == call", func() []any { return []any{ma["k"] == a()} })
	line("element == literal", func() []any { return []any{me["k"] == pt{n() - 99, 2}} })
	line("array element == literal", func() []any { return []any{ma["k"] == arr{n() - 99, 2}} })
	line("array element != literal", func() []any { return []any{ma["k"] != arr{n() - 99, 2}} })
	line("keyed", func() []any { return []any{me["k"] == pt{b: 2, a: n() - 99}} })
	line("call in a call", func() []any { return []any{me["k"] == id(pt{n() - 99, 2})} })
	line("nested literal", func() []any { return []any{mb["k"] == box{pt{n() - 99, 2}, 3, arr{4, 5}}} })
	line("field", func() []any { return []any{mb["k"].p == pt{n() - 99, 2}} })
	line("array field", func() []any { return []any{mb["k"].in == arr{n() - 96, 5}} })
	line("variable key", func() []any { return []any{me[k] == p()} })
	line("two elements", func() []any { return []any{me["k"] == me[fmt.Sprint("k", n())[:1]]} })
	line("literal on the left", func() []any { return []any{pt{n() - 99, 2} == me["k"]} })
	line("call on the left", func() []any { return []any{p() == me["k"]} })
	line("a call after it", func() []any { return []any{me["k"] == pt{1, 2}, n(), me["k"] == pt{1, 2}} })
	line("calls in and after it", func() []any { return []any{me["k"] == p(), n(), ma["k"] == a(), k} })
	line("literal of reads", func() []any { return []any{pt{x, me["k"].a} == p(), n(), pt{len(k), me["k"].a} == pt{1, 11}} })
	line("both elements then a call", func() []any { return []any{me["k"] == me["j"], ma["k"] == ma["k"], n()} })
	line("in an &&", func() []any { return []any{me["k"] == pt{1, 2} && n() > 0, me["k"] == p() || k == "j"} })
	line("element of an element", func() []any { return []any{me["k"].a == n()-99, ma["k"][0] == n()-89} })
	old()
	if me["k"] == p() {
		fmt.Println("if: equal")
	} else if old(); me["k"] != p() {
		fmt.Println("else if: differs")
	}
	old()
	v := me["k"] == p()
	old()
	var w bool = ma["k"] == a()
	old()
	s, t := me["k"] == p(), me["k"]
	fmt.Println(v, w, s, t)
}
