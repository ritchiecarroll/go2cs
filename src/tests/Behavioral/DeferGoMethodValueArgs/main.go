package main

// A value-receiver method value passed as a go or defer ARGUMENT. Go evaluates the arguments at the statement, and
// evaluating `x.M` saves a copy of x, so a write after the statement must not reach the deferred or spawned call. The
// converter's argument arm declares that copy in a temp ahead of the statement; a defer or go argument had no
// statement sink, so the temp was never declared and the call read the receiver when it ran. Rows: a pointer
// parameter, a pointer field and a value field, a value local reassigned, a literal's body, a method value as the
// callee itself, a pointer receiver (which shares the pointee, so it does see the write), and a method value inside a
// literal argument, which Go evaluates only when the literal runs.

import (
	"fmt"
	"sync"
)

type node struct{ kind int }

func (n node) Val() int { return n.kind }

func (n *node) Kind() int { return n.kind }

func (n node) Show(tag string) { fmt.Println(tag, n.kind) }

func (n node) Report(tag string) {
	fmt.Println(tag, n.kind)
	wg.Done()
}

type holder struct {
	attrs *node
	inner node
}

var wg sync.WaitGroup

func use(tag string, f func() int) { fmt.Println(tag, f()) }

// goUse prints when the caller lets it and hands control back, so one goroutine prints at a time.
func goUse(tag string, f func() int, ready chan bool) {
	<-ready
	fmt.Println(tag, f())
	ready <- true
}

func viaParam(n *node) {
	ready := make(chan bool)
	go goUse("go param", n.Val, ready)
	defer use("defer param", n.Val)
	n.kind = 77
	ready <- true
	<-ready
}

func viaField(h *holder) {
	first, second := make(chan bool), make(chan bool)
	go goUse("go field", h.attrs.Val, first)
	go goUse("go value field", h.inner.Val, second)
	defer use("defer field", h.attrs.Val)
	defer use("defer value field", h.inner.Val)
	h.attrs.kind = 78
	h.inner.kind = 79
	first <- true
	<-first
	second <- true
	<-second
}

func valueLocal() {
	v := node{kind: 1}
	ready := make(chan bool)
	go goUse("go local", v.Val, ready)
	defer use("defer local", v.Val)
	v = node{kind: 2}
	ready <- true
	<-ready
}

func callee() {
	v := node{kind: 3}
	wg.Add(1)
	go v.Report("go callee")
	defer v.Show("defer callee")
	v = node{kind: 4}
	wg.Wait()
}

func pointerNearMiss(n *node) {
	ready := make(chan bool)
	go goUse("go pointer", n.Kind, ready)
	defer use("defer pointer", n.Kind)
	n.kind = 80
	ready <- true
	<-ready
}

func inLiteral(h *holder) func() {
	return func() {
		ready := make(chan bool)
		go goUse("go literal", h.attrs.Val, ready)
		defer use("defer literal", h.attrs.Val)
		h.attrs.kind = 81
		ready <- true
		<-ready
	}
}

func run(f func() int) { fmt.Println("defer literal argument", f()) }

func literalArgument(n *node) {
	defer run(func() int { return call(n.Val) })
	n.kind = 82
}

func call(f func() int) int { return f() }

func main() {
	viaParam(&node{kind: 6})
	viaField(&holder{attrs: &node{kind: 7}, inner: node{kind: 8}})
	valueLocal()
	callee()
	pointerNearMiss(&node{kind: 9})
	inLiteral(&holder{attrs: &node{kind: 10}})()
	literalArgument(&node{kind: 11})
}
