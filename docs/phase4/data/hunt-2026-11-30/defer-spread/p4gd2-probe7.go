package main

import "fmt"

type acc struct{ name string }

func (a acc) add(xs ...int)   { fmt.Println("add", a.name, xs) }
func (a *acc) addp(xs ...int) { fmt.Println("addp", a.name, xs); a.name += "!" }

type adder interface{ add(xs ...int) }

type H struct {
	a  acc
	f  func(string, ...int)
	fs []func(string, ...int)
	fm map[string]func(string, ...int)
}

type F func(string, ...int)

func f1(s string, xs ...int) { fmt.Println("f1", s, xs) }
func f2(s string, xs ...int) { fmt.Println("f2", s, xs) }

func getf() func(string, ...int) { fmt.Println("getf"); return f1 }
func getg() func() func(string, ...int) {
	fmt.Println("getg")
	return getf
}
func geti() adder    { fmt.Println("geti"); return acc{"i"} }
func mkp() *acc      { fmt.Println("mkp"); return &acc{"mkp"} }
func mkxs() []int    { fmt.Println("mkxs"); return []int{7} }
func gen[T any](s string, xs ...T) { fmt.Println("gen", s, xs) }

func ptrRecv() {
	xs := []int{1}
	var a acc = acc{"a1"}
	defer func() { fmt.Println("after local", a.name) }()
	defer a.addp(xs...)
	a.name = "a2"
	var h H
	h.a = acc{"h1"}
	defer func() { fmt.Println("after field", h.a.name) }()
	defer h.a.addp(xs...)
	h.a.name = "h2"
	hp := &H{a: acc{"hp1"}}
	defer func() { fmt.Println("after ptr field", hp.a.name) }()
	defer hp.a.addp(xs...)
	hp.a.name = "hp2"
	var arr [2]acc
	arr[0] = acc{"arr1"}
	defer func() { fmt.Println("after array", arr[0].name) }()
	defer arr[0].addp(xs...)
	arr[0].name = "arr2"
	sl := []acc{{"sl1"}}
	defer func() { fmt.Println("after slice", sl[0].name) }()
	defer sl[0].addp(xs...)
	sl[0].name = "sl2"
	sl2 := []acc{{"t1"}}
	old := sl2
	defer func() { fmt.Println("after slice swap", old[0].name, sl2[0].name) }()
	defer sl2[0].addp(xs...)
	sl2 = []acc{{"t2"}}
	fmt.Println("ptrRecv body done")
}

func callees() {
	xs := []int{1}
	h := &H{f: f1, fs: []func(string, ...int){f1}, fm: map[string]func(string, ...int){"k": f1}}
	defer h.f("field", xs...)
	h.f = f2
	defer h.fs[0]("index", xs...)
	h.fs[0] = f2
	defer h.fm["k"]("map", xs...)
	h.fm["k"] = f2
	var hv H
	hv.f = f1
	defer hv.f("value field", xs...)
	hv.f = f2
	fn := f1
	defer F(fn)("conversion", xs...)
	defer gen[int]("generic", xs...)
	defer gen("inferred", xs...)
	defer (getf())("paren", xs...)
	defer getg()()("nested", xs...)
	defer getf()("spread call", mkxs()...)
	defer getf()("only")
	defer geti().add(xs...)
	defer mkp().add(xs...)
	anys := []any{"println", 1}
	defer fmt.Println(anys...)
	a := acc{"mx"}
	defer acc.add(a, xs...)
	defer (*acc).addp(&a, xs...)
	a.name = "mx2"
	fmt.Println("callees body done")
}

func gos() {
	xs := []int{1}
	done := make(chan bool)
	w := func(s string, xs ...int) { fmt.Println("w", s, xs); done <- true }
	w2 := func(s string, xs ...int) { fmt.Println("w2", s, xs); done <- true }
	h := &H{f: w, fs: []func(string, ...int){w}}
	go h.f("go field", xs...)
	h.f = w2
	<-done
	go h.fs[0]("go index", xs...)
	h.fs[0] = w2
	<-done
	var arr [1]acc
	arr[0] = acc{"g1"}
	go func(p *acc) { p.addp(xs...); done <- true }(&arr[0])
	<-done
	fmt.Println("go array", arr[0].name)
}

func main() {
	ptrRecv()
	callees()
	gos()
}
