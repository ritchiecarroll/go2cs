// Every case parks before it panics, and its recovering literal parks too, so a twinned build runs twins.
package main

import (
	"fmt"
	"os"
)

type hook func()

type holder struct {
	f func()
	h hook
}

type result func() any

var inner any

var stored hook

func definedDeferred(ch chan int) {
	var h hook = func() { <-ch; inner = recover() }
	defer h()
	<-ch
	panic("definedDeferred")
}

func definedCalled(ch chan int) {
	var h hook = func() { <-ch; inner = recover() }
	defer func() { h() }()
	<-ch
	panic("definedCalled")
}

func definedCalledParks(ch chan int) {
	var h hook = func() { inner = recover() }
	defer func() { <-ch; h(); inner = fmt.Sprint(inner, "!") }()
	<-ch
	panic("definedCalledParks")
}

func plainDeferred(ch chan int) {
	h := func() { <-ch; inner = recover() }
	defer h()
	<-ch
	panic("plainDeferred")
}

func varDeferred(ch chan int) {
	var h func() = func() { <-ch; inner = recover() }
	defer h()
	<-ch
	panic("varDeferred")
}

func varCalled(ch chan int) {
	var h func() = func() { <-ch; inner = recover() }
	defer func() { h() }()
	<-ch
	panic("varCalled")
}

func chosenDeferred(ch chan int) {
	var h func()
	if len(os.Args) > 0 {
		h = func() { <-ch; inner = recover() }
	}
	defer h()
	<-ch
	panic("chosenDeferred")
}

func fieldDeferred(ch chan int) {
	s := holder{f: func() { <-ch; inner = recover() }}
	defer s.f()
	<-ch
	panic("fieldDeferred")
}

func definedFieldDeferred(ch chan int) {
	s := holder{h: func() { <-ch; inner = recover() }}
	defer s.h()
	<-ch
	panic("definedFieldDeferred")
}

func definedFieldCalled(ch chan int) {
	s := holder{h: func() { <-ch; inner = recover() }}
	defer func() { s.h() }()
	<-ch
	panic("definedFieldCalled")
}

func resultDeferred(ch chan int) {
	var f result = func() any { <-ch; inner = recover(); return inner }
	defer f()
	<-ch
	panic("resultDeferred")
}

func resultCalled(ch chan int) {
	var f result = func() any { <-ch; return recover() }
	defer func() { inner = f() }()
	<-ch
	panic("resultCalled")
}

func argsDeferred(ch chan int) {
	f := func(n int) { <-ch; inner = fmt.Sprint(n, recover()) }
	defer f(1)
	<-ch
	panic("argsDeferred")
}

func storedDeferred(ch chan int) {
	stored = func() { <-ch; inner = recover() }
	defer stored()
	<-ch
	panic("storedDeferred")
}

func twoLevels(ch chan int) {
	f := func() { <-ch; inner = recover() }
	g := func() { f() }
	defer g()
	<-ch
	panic("twoLevels")
}

func deferRecover(ch chan int) {
	var h hook = func() { defer recover(); <-ch }
	defer h()
	<-ch
	panic("deferRecover")
}

func deferRecoverCalled(ch chan int) {
	var h hook = func() { defer recover(); <-ch }
	defer func() { h() }()
	<-ch
	panic("deferRecoverCalled")
}

func genericDeferred[T any](ch chan int, v T) {
	var h hook = func() { <-ch; inner = recover(); _ = v }
	defer h()
	<-ch
	panic("genericDeferred")
}

func genericInt(ch chan int)     { genericDeferred(ch, 1) }
func genericPointer(ch chan int) { genericDeferred(ch, new(int)) }

func answer(f func(chan int), ch chan int) (s string) {
	inner = nil
	defer func() { s = fmt.Sprintf("inner %v, outer %v", inner, recover()) }()
	f(ch)
	return
}

func feed(ch chan int, done chan bool) {
	for {
		select {
		case ch <- 1:
		case <-done:
			return
		}
	}
}

func main() {
	cases := []struct {
		name string
		f    func(chan int)
	}{
		{"definedDeferred", definedDeferred}, {"definedCalled", definedCalled}, {"definedCalledParks", definedCalledParks},
		{"plainDeferred", plainDeferred}, {"varDeferred", varDeferred}, {"varCalled", varCalled},
		{"chosenDeferred", chosenDeferred}, {"fieldDeferred", fieldDeferred},
		{"definedFieldDeferred", definedFieldDeferred}, {"definedFieldCalled", definedFieldCalled},
		{"resultDeferred", resultDeferred}, {"resultCalled", resultCalled}, {"argsDeferred", argsDeferred},
		{"storedDeferred", storedDeferred}, {"twoLevels", twoLevels},
		{"deferRecover", deferRecover}, {"deferRecoverCalled", deferRecoverCalled},
		{"genericInt", genericInt}, {"genericPointer", genericPointer},
	}
	for _, c := range cases {
		answers := map[string]int{}
		ch, done := make(chan int), make(chan bool)
		go feed(ch, done)
		for range 60 {
			answers[answer(c.f, ch)]++
		}
		done <- true
		fmt.Println(c.name+":", answers)
	}
	// Direct calls from main's own body, which is a twin in a twinned build.
	direct := make(chan int)
	done := make(chan bool)
	go feed(direct, done)
	say := func(name string) { fmt.Println("direct", name+":", inner, recover()) }
	func() { inner = nil; defer func() { fmt.Println("direct definedDeferred:", inner, recover()) }(); definedDeferred(direct) }()
	func() { inner = nil; defer func() { fmt.Println("direct varDeferred:", inner, recover()) }(); varDeferred(direct) }()
	func() { inner = nil; defer func() { fmt.Println("direct definedCalled:", inner, recover()) }(); definedCalled(direct) }()
	func() { inner = nil; defer func() { fmt.Println("direct resultDeferred:", inner, recover()) }(); resultDeferred(direct) }()
	func() { inner = nil; defer func() { fmt.Println("direct deferRecover:", inner, recover()) }(); deferRecover(direct) }()
	mainTwin(direct)
	_ = say
	done <- true
}

func mainTwin(ch chan int) {
	one("one definedDeferred", ch)
	two("two definedFieldDeferred", ch)
	three("three definedCalled", ch)
	four("four varDeferred", ch)
	five("five deferRecover", ch)
	six("six resultDeferred", ch)
	seven("seven storedDeferred", ch)
	eight("eight genericInt", ch)
}

func show(name string, r any) { fmt.Println(name+":", inner, r) }

func one(n string, ch chan int)   { inner = nil; defer func() { show(n, recover()) }(); definedDeferred(ch) }
func two(n string, ch chan int)   { inner = nil; defer func() { show(n, recover()) }(); definedFieldDeferred(ch) }
func three(n string, ch chan int) { inner = nil; defer func() { show(n, recover()) }(); definedCalled(ch) }
func four(n string, ch chan int)  { inner = nil; defer func() { show(n, recover()) }(); varDeferred(ch) }
func five(n string, ch chan int)  { inner = nil; defer func() { show(n, recover()) }(); deferRecover(ch) }
func six(n string, ch chan int)   { inner = nil; defer func() { show(n, recover()) }(); resultDeferred(ch) }
func seven(n string, ch chan int) { inner = nil; defer func() { show(n, recover()) }(); storedDeferred(ch) }
func eight(n string, ch chan int) { inner = nil; defer func() { show(n, recover()) }(); genericInt(ch) }
