package main

import "fmt"

var log []string

func note(s string) { log = append(log, s) }

type acc struct{ name string }

func (a acc) add(xs ...int)   { note(fmt.Sprint("add ", a.name, xs)) }
func (a *acc) addp(xs ...int) { note(fmt.Sprint("addp ", a.name, xs)) }

type holder struct {
	as []acc
	ps []*acc
	m  map[string]acc
}

func show(label string, xs ...int) { note(fmt.Sprint(label, xs)) }
func getf() func(string, ...int)   { note("getf"); return show }
func mk() acc                      { note("mk"); return acc{"made"} }
func mkp() *acc                    { note("mkp"); return &acc{"madep"} }

func plain() {
	h := holder{as: []acc{{"as1"}}, ps: []*acc{{"ps1"}}, m: map[string]acc{"k": {"m1"}}}
	defer h.as[0].add(1, 2)
	defer h.ps[0].addp(1, 2)
	defer h.m["k"].add(1, 2)
	h.as[0] = acc{"as2"}
	h.ps[0] = &acc{"ps2"}
	h.m["k"] = acc{"m2"}
	defer getf()("callee call", 1, 2)
	defer mk().add(1, 2)
	defer mkp().addp(1, 2)
	note("plain body done")
}

func spread() {
	xs := []int{1, 2}
	h := holder{as: []acc{{"as1"}}, ps: []*acc{{"ps1"}}, m: map[string]acc{"k": {"m1"}}}
	defer h.as[0].add(xs...)
	defer h.ps[0].addp(xs...)
	defer h.m["k"].add(xs...)
	h.as[0] = acc{"as2"}
	h.ps[0] = &acc{"ps2"}
	h.m["k"] = acc{"m2"}
	defer getf()("callee call", xs...)
	defer mk().add(xs...)
	defer mkp().addp(xs...)
	note("spread body done")
}

func gos() {
	xs := []int{1, 2}
	done := make(chan bool)
	w := func(label string, ys ...int) { note(fmt.Sprint(label, ys)); done <- true }
	getw := func() func(string, ...int) { note("getw"); return w }
	go getw()("go plain", 1, 2)
	note("after go plain")
	<-done
	go getw()("go spread", xs...)
	note("after go spread")
	<-done
}

func main() {
	plain()
	spread()
	gos()
	for _, l := range log {
		fmt.Println(l)
	}
}
