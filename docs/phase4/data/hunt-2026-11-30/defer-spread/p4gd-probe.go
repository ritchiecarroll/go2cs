package main

import "fmt"

var log []string

func note(s string) {
	if len(log) < 200 {
		log = append(log, s)
	}
}

type acc struct{ name string }

func (a acc) add(xs ...int)   { note(fmt.Sprint("add ", a.name, xs)) }
func (a *acc) addp(xs ...int) { note(fmt.Sprint("addp ", a.name, xs)) }

type adder interface{ add(xs ...int) }

type holder struct {
	a  acc
	p  *acc
	as []acc
	m  map[string]acc
	i  adder
}

func show(label string, xs ...int)  { note(fmt.Sprint(label, xs)) }
func other(label string, xs ...int) { note(fmt.Sprint("OTHER ", label, xs)) }
func getf() func(string, ...int)    { note("getf"); return show }
func mk() acc                       { note("mk"); return acc{"made"} }
func mkp() *acc                     { note("mkp"); return &acc{"madep"} }
func lbl() string                   { note("lbl"); return "l" }
func mkxs() []int                   { note("mkxs"); return []int{7} }
type L []int

func defers() {
	xs := []int{1, 2}

	// receivers that change after the statement
	p := &acc{"p1"}
	defer p.addp(xs...)
	p = &acc{"p2"}

	q := &acc{"q1"}
	defer q.add(xs...)
	q = &acc{"q2"}

	var i adder = acc{"i1"}
	defer i.add(xs...)
	i = acc{"i2"}

	h := holder{a: acc{"ha1"}, p: &acc{"hp1"}, as: []acc{{"as1"}}, m: map[string]acc{"k": {"m1"}}, i: acc{"hi1"}}
	defer h.a.add(xs...)
	defer h.p.addp(xs...)
	defer h.as[0].add(xs...)
	defer h.m["k"].add(xs...)
	defer h.i.add(xs...)
	h.a = acc{"ha2"}
	h.p = &acc{"hp2"}
	h.as[0] = acc{"as2"}
	h.m["k"] = acc{"m2"}
	h.i = acc{"hi2"}

	// a func value that changes, a callee that is a call, receivers that are calls
	f := show
	defer f("fv", xs...)
	f = other

	defer getf()("callee call", xs...)
	defer mk().add(xs...)
	defer mkp().addp(xs...)
	defer show(lbl(), mkxs()...)

	// method value and method expression callees
	a := acc{"mv1"}
	mv := a.add
	defer mv(xs...)
	defer acc.add(a, xs...)
	defer (*acc).addp(&a, xs...)
	a.name = "mv2"

	// a named slice type and a slice expression
	l := L{5, 6}
	defer show("named", l...)
	defer show("sliced", xs[1:]...)
	l[0] = 50
	l = nil

	note("body done")
}

func gos() {
	xs := []int{1, 2}
	done := make(chan bool)
	wait := func(label string, ys ...int) { note(fmt.Sprint(label, ys)); done <- true }
	p := &acc{"p1"}
	rel := make(chan bool)
	go func(a *acc, ys ...int) { <-rel; a.addp(ys...); done <- true }(p, xs...)
	p = &acc{"p2"}
	rel <- true
	<-done

	f := wait
	go f("go fv", xs...)
	<-done
	go getw(wait)("go callee call", xs...)
	<-done
}

func getw(w func(string, ...int)) func(string, ...int) { note("getw"); return w }

func main() {
	defers()
	for _, l := range log {
		fmt.Println(l)
	}
	log = nil
	gos()
	for _, l := range log {
		fmt.Println(l)
	}
}
