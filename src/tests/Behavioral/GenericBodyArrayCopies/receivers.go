package main

import (
	"fmt"
	"strings"
)

// A method of a type parameter's value, deferred or started with go: Go copies the receiver at the statement, and the variable is
// written after it.

type recvDuo [2]int

func (d recvDuo) show(tag string)                   { fmt.Println(tag, d) }
func (d recvDuo) send(c chan<- string, w chan bool) { <-w; c <- fmt.Sprint(d) }
func (d recvDuo) join(b *strings.Builder)           { fmt.Fprint(b, d) }

var recvLog []string

func (d recvDuo) val() string       { recvLog = append(recvLog, fmt.Sprint("val ", d)); return "" }
func (d recvDuo) many(xs ...string) { recvLog = append(recvLog, fmt.Sprint("many ", d, xs)) }

type recvRec struct {
	a [2]int
	s string
}

func (r recvRec) show(tag string)                   { fmt.Println(tag, r) }
func (r recvRec) send(c chan<- string, w chan bool) { <-w; c <- fmt.Sprint(r) }
func (r recvRec) join(b *strings.Builder)           { fmt.Fprint(b, r) }

func (r recvRec) val() string       { recvLog = append(recvLog, fmt.Sprint("val ", r)); return "" }
func (r recvRec) many(xs ...string) { recvLog = append(recvLog, fmt.Sprint("many ", r, xs)) }

type recvShower interface {
	val() string
	many(xs ...string)
	show(string)
	send(chan<- string, chan bool)
	join(*strings.Builder)
}
type recvCoreShower interface {
	~[2]int
	recvShower
}
type recvKeep[T recvShower] struct {
	v T
	n int
}

// The variable is written in place after the statement: an element, a range, a callback with its address.
func recvDeferElem[T recvCoreShower](x T)            { defer x.show("recvDeferElem"); x[0] = 77 }
func recvDeferInc[T recvCoreShower](x T)             { defer x.show("recvDeferInc"); x[1]++ }
func recvDeferWhole[T recvCoreShower](x, y T)        { defer x.show("recvDeferWhole"); x = y }
func recvDeferField[T recvCoreShower](k recvKeep[T]) { defer k.v.show("recvDeferField"); k.v[0] = 77 }
func recvDeferFieldWhole[T recvCoreShower](k, l recvKeep[T]) {
	defer k.v.show("recvDeferFieldWhole")
	k = l
}
func recvDeferCall[T recvShower](x T, f func(*T)) { defer x.show("recvDeferCall"); f(&x) }
func recvDeferCallField[T recvShower](k recvKeep[T], f func(*T)) {
	defer k.v.show("recvDeferCallField")
	f(&k.v)
}
func recvDeferLoop[T recvCoreShower](x T) {
	for i := range x {
		defer x.show("recvDeferLoop")
		x[i] = 77
	}
}
func recvDeferPtr[T recvCoreShower](p *T)    { defer (*p).show("recvDeferPtr"); (*p)[0] = 77 }
func recvDeferSlice[T recvCoreShower](s []T) { defer s[0].show("recvDeferSlice"); s[0][0] = 77 }
func recvDeferLocal[T recvCoreShower](x T) {
	o := x
	defer o.show("recvDeferLocal")
	o[0] = 77
	x[1] = 78
}
func recvDeferBuild[T recvCoreShower](x T) string {
	var b strings.Builder
	func() { defer x.join(&b); x[0] = 77 }()
	return b.String()
}
func recvGoElem[T recvCoreShower](x T) string {
	c, w := make(chan string), make(chan bool)
	go x.send(c, w)
	x[0] = 77
	close(w)
	return <-c
}
func recvGoWhole[T recvCoreShower](x, y T) string {
	c, w := make(chan string), make(chan bool)
	go x.send(c, w)
	x = y
	close(w)
	return <-c
}
func recvGoCall[T recvShower](x T, f func(*T)) string {
	c, w := make(chan string), make(chan bool)
	go x.send(c, w)
	f(&x)
	close(w)
	return <-c
}

func recvDeferVal[T recvCoreShower](x T) { defer x.val(); x[0] = 77 }
func recvDeferMany[T recvCoreShower](x T, xs []string) {
	defer x.many("a", "b")
	defer x.many(xs...)
	defer x.many()
	x[0] = 77
}
func recvDeferValField[T recvCoreShower](k recvKeep[T]) { defer k.v.val(); k.v[0] = 77 }
func recvDeferValCall[T recvShower](x T, f func(*T))    { defer x.val(); defer x.many("c"); f(&x) }
func recvGoVal[T recvCoreShower](x T, w chan bool) {
	done := make(chan bool)
	go func(v T) { v.many("in"); close(done) }(x)
	<-done
	x[0] = 77
}

// The same with a method recvValue, which takes its copy.
func recvValue[T recvCoreShower](x T)             { f := x.show; x[0] = 77; f("recvValue") }
func recvValueCall[T recvShower](x T, f func(*T)) { g := x.show; f(&x); g("recvValueCall") }
func recvValueDefer[T recvCoreShower](x T)        { f := x.show; defer f("recvValueDefer"); x[0] = 77 }
func recvIface[T recvCoreShower](x T)             { var s recvShower = x; defer s.show("recvIface"); x[0] = 77 }
func recvLiteral[T recvCoreShower](x T)           { defer func(v T) { v.show("recvLiteral") }(x); x[0] = 77 }

func deferredReceivers() {
	d, e := recvDuo{1, 2}, recvDuo{8, 9}
	r := recvRec{[2]int{1, 2}, "a"}
	recvDeferVal(d)
	recvDeferMany(d, []string{"x"})
	recvDeferValField(recvKeep[recvDuo]{d, 1})
	recvDeferValCall(d, func(p *recvDuo) { p[0] = 77 })
	recvDeferValCall(r, func(p *recvRec) { p.a[0] = 77 })
	recvGoVal(d, nil)
	fmt.Println(strings.Join(recvLog, "\n"))
	k, l := recvKeep[recvDuo]{d, 1}, recvKeep[recvDuo]{e, 2}
	poke := func(p *recvDuo) { p[0] = 77 }
	pokeRec := func(p *recvRec) { p.a[0] = 77 }
	recvDeferElem(d)
	recvDeferInc(d)
	recvDeferWhole(d, e)
	recvDeferField(k)
	recvDeferFieldWhole(k, l)
	recvDeferCall(d, poke)
	recvDeferCall(r, pokeRec)
	recvDeferCallField(k, poke)
	recvDeferCallField(recvKeep[recvRec]{r, 1}, pokeRec)
	recvDeferLoop(d)
	p, s := d, []recvDuo{d}
	recvDeferPtr(&p)
	recvDeferSlice(s)
	recvDeferLocal(d)
	fmt.Println(recvDeferBuild(d), recvGoElem(d), recvGoWhole(d, e), recvGoCall(d, poke), recvGoCall(r, pokeRec))
	recvValue(d)
	recvValueCall(d, poke)
	recvValueCall(r, pokeRec)
	recvValueDefer(d)
	recvIface(d)
	recvLiteral(d)
	fmt.Println(d, e, r, k, l, p, s)
}
