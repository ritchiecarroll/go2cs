// A closure, go or defer literal over a local struct VALUE shares the variable with the function, as Go does, when
// the literal calls a pointer-receiver method that reaches the variable through two or more value fields, through
// parentheses, through an array element, or through a method promoted by a field's own embed.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type stats struct {
	hits atomic.Int64
	n    int
}

type server struct {
	st    stats
	slots [2]stats
	hits  atomic.Int64
}

type lockedMap struct {
	sync.Mutex
	m map[string]int
}

type app struct {
	name string
	c    lockedMap
}

type counter struct{ n int }

func (c *counter) inc()    { c.n++ }
func (c counter) get() int { return c.n }

type inner struct{ c counter }
type outer struct{ in inner }

// Two value fields down, in a goroutine.
func goTwoFields() {
	var s server
	done := make(chan bool)
	go func() {
		s.st.hits.Add(1)
		done <- true
	}()
	<-done
	fmt.Println("go, two fields:", s.st.hits.Load())
}

// Two value fields down, written after a deferred closure reads them.
func deferTwoFields() {
	var s server
	func() {
		defer func() { fmt.Println("defer, two fields:", s.st.hits.Load()) }()
		s.st.hits.Add(1)
	}()
}

// A closure that calls the method, and the function reads after.
func closureTwoFields() {
	var s server
	add := func() { s.st.hits.Add(2) }
	add()
	add()
	fmt.Println("closure, two fields:", s.st.hits.Load(), s.st.n)
}

// Behind parentheses.
func closureParens() {
	var s server
	add := func() {
		(s.st).hits.Add(1)
		(s).hits.Add(10)
	}
	add()
	fmt.Println("closure, parentheses:", s.st.hits.Load(), s.hits.Load())
}

// An array element.
func closureArrayElement() {
	var s server
	add := func() { s.slots[1].hits.Add(3) }
	add()
	fmt.Println("closure, array element:", s.slots[0].hits.Load(), s.slots[1].hits.Load())
}

// A method promoted by a field's own embed: Lock and Unlock are sync.Mutex's.
func closurePromotedLock() {
	a := app{name: "a", c: lockedMap{m: map[string]int{}}}
	set := func(k string) {
		a.c.Lock()
		a.c.m[k]++
		a.c.Unlock()
	}
	set("x")
	set("x")
	locked := a.c.TryLock()
	fmt.Println("closure, promoted lock:", a.c.m["x"], locked)
	if locked {
		a.c.Unlock()
	}
}

// A lock taken in a closure and released by the function: the same mutex in Go.
func closureLockReleasedOutside() {
	a := app{c: lockedMap{m: map[string]int{}}}
	lock := func() { a.c.Lock() }
	lock()
	fmt.Println("closure lock, TryLock while held:", a.c.TryLock())
	a.c.Unlock()
	fmt.Println("closure lock, TryLock after Unlock:", a.c.TryLock())
}

// A plain counter three fields down.
func closureThreeFields() {
	var o outer
	inc := func() { o.in.c.inc() }
	inc()
	inc()
	fmt.Println("closure, three fields:", o.in.c.n, o.in.c.get())
}

// One field down: already right before this fix (a control).
func closureOneField() {
	var s server
	add := func() { s.hits.Add(1) }
	add()
	fmt.Println("closure, one field:", s.hits.Load())
}

// Near misses: a value-receiver call and a plain field write keep Go's results either way.
func nearMisses() {
	var o outer
	read := func() int { return o.in.c.get() }
	o.in.c.n = 4
	fmt.Println("near miss, value receiver read:", read())
	var s server
	set := func() { s.st.n = 5 }
	set()
	fmt.Println("near miss, two-field write:", s.st.n)
}

type wrap struct{ counter }

type holder struct {
	in   wrap
	name string
}

type gmid[T any] struct {
	c counter
	t T
}

type gouter[T any] struct{ b gmid[T] }

// A method value taken in the closure, the method promoted by the field's embed.
func closureMethodValue() {
	var h holder
	bump := func() {
		f := h.in.inc
		f()
	}
	bump()
	fmt.Println("closure, method value:", h.in.n)
}

// A closure inside a closure.
func nestedClosure() {
	var h holder
	outer := func() {
		inner := func() { h.in.counter.inc() }
		inner()
	}
	outer()
	fmt.Println("nested closure:", h.in.n)
}

// The variable is a parameter, or a named result the caller receives.
func paramAndResult(h holder) (r holder) {
	p := func() { h.in.inc() }
	q := func() {
		r.in.inc()
		r.in.inc()
	}
	p()
	q()
	fmt.Println("parameter:", h.in.n)
	return
}

// A generic struct.
func genericStruct() {
	var o gouter[string]
	f := func() { o.b.c.inc() }
	f()
	fmt.Println("generic struct:", o.b.c.n)
}

// A range variable.
func rangeVariable() {
	hs := []holder{{}, {}}
	total := 0
	for _, v := range hs {
		bump := func() { v.in.inc() }
		bump()
		total += v.in.n
	}
	fmt.Println("range variable:", total, hs[0].in.n)
}

func main() {
	goTwoFields()
	deferTwoFields()
	closureTwoFields()
	closureParens()
	closureArrayElement()
	closurePromotedLock()
	closureLockReleasedOutside()
	closureThreeFields()
	closureOneField()
	nearMisses()
	closureMethodValue()
	nestedClosure()
	fmt.Println("named result:", paramAndResult(holder{}).in.n)
	genericStruct()
	rangeVariable()
}
