// SelectRecvConvertedTarget guards a select case that receives into an existing target whose type
// differs from the channel's element type: Go assigns the value (it is assignable to the target),
// and a C# `out` slot takes no conversion at all. The case receives into a temp and stores it,
// converted as an assignment converts, as the clause body's first statement.
//
//   - a defined pointer type and its literal, both ways (`type np *node`), into a local, a
//     comma-ok local, a pointer parameter, the method's own receiver, a closure's captured local
//     and a local a func literal captures
//   - a concrete value into an interface: an int into `any`, a *T into `error` (a nil *T makes a
//     non-nil error, as in Go), a value type into a named interface, into a field, a map element
//     and a pointer deref, and a type parameter into `any`
//   - a defined slice type into its literal, a defined array type into its literal, and the ok
//     value into a defined bool
//   - a nil *T into `any` stays a typed nil (non-nil, its type named), directly, through a field,
//     a map element and the two-value form
//   - a defined func type and its literal, both ways, and a nil func
//   - a clause that reads its target first, in a loop with a default, sees the value just received
package main

import (
	"errors"
	"fmt"
)

type node struct{ val int }

type np *node

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

type stringer interface{ String() string }

type pt struct{ x, y int }

func (p pt) String() string { return fmt.Sprintf("(%d,%d)", p.x, p.y) }

type ints []int

type arr2 [2]int

type flag bool

type holder struct{ err error }

func param(p *node, ch chan np) int {
	select {
	case p = <-ch:
	}
	return p.val
}

func local(ch chan np) int {
	var q *node
	select {
	case q = <-ch:
	}
	return q.val
}

func localOk(ch chan np) (int, bool) {
	var q *node
	var ok bool
	select {
	case q, ok = <-ch:
	}
	return q.val, ok
}

func named(ch chan *node) int {
	var r np
	select {
	case r = <-ch:
	}
	return r.val
}

func (n *node) repoint(ch chan np) int {
	select {
	case n = <-ch:
	}
	return n.val
}

func inClosure(ch chan np) int {
	var q *node
	func() {
		select {
		case q = <-ch:
		}
	}()
	return q.val
}

func captured(ch chan np) int {
	var q *node
	f := func() int { return q.val }
	select {
	case q = <-ch:
	}
	return f()
}

func toAny(ch chan int) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toError(ch chan *myErr) error {
	var e error
	select {
	case e = <-ch:
	}
	return e
}

func toNilError(ch chan *myErr) bool {
	var e error = errors.New("seed")
	select {
	case e = <-ch:
	}
	return e == nil
}

func toStringer(ch chan pt) string {
	var s stringer
	select {
	case s = <-ch:
	}
	return s.String()
}

func (h *holder) take(ch chan *myErr) {
	select {
	case h.err = <-ch:
	}
}

func toMap(ch chan *myErr) string {
	m := map[string]error{}
	select {
	case m["k"] = <-ch:
	}
	return m["k"].Error()
}

func toDeref(ch chan *myErr) string {
	var e error
	pe := &e
	select {
	case *pe = <-ch:
	}
	return e.Error()
}

func toAnyT[T any](ch chan T) any {
	var x any
	select {
	case x = <-ch:
	}
	return x
}

func toSlice(ch chan ints) int {
	var s []int
	select {
	case s = <-ch:
	}
	return len(s)
}

func toArray(ch chan arr2) int {
	var a [2]int
	select {
	case a = <-ch:
	}
	return a[0] + a[1]
}

func namedOk(ch chan int) (int, flag) {
	var v int
	var ok flag
	select {
	case v, ok = <-ch:
	}
	return v, ok
}

type fn func() int

type anyHolder struct{ v any }

func nilIntoAny(ch chan *myErr) (any, bool) {
	var b any
	select {
	case b = <-ch:
	}
	_, isErr := b.(*myErr)
	return b, isErr
}

func nilIntoAnyField(ch chan *myErr) bool {
	h := anyHolder{}
	select {
	case h.v = <-ch:
	}
	return h.v == nil
}

func nilIntoAnyMap(ch chan *myErr) bool {
	m := map[string]any{}
	select {
	case m["k"] = <-ch:
	}
	return m["k"] == nil
}

func nilIntoAnyOk(ch chan *myErr) (bool, bool) {
	var b any
	var ok bool
	select {
	case b, ok = <-ch:
	}
	return b == nil, ok
}

func toFunc(ch chan fn) int {
	var f func() int
	select {
	case f = <-ch:
	}
	return f()
}

func toFn(ch chan func() int) int {
	var f fn
	select {
	case f = <-ch:
	}
	return f()
}

func nilFunc(ch chan fn) bool {
	f := func() int { return 0 }
	select {
	case f = <-ch:
	}
	return f == nil
}

func readFirst(ch chan np) []int {
	var seen []int
	var q *node
	for i := 0; i < 4; i++ {
		select {
		case q = <-ch:
			seen = append(seen, q.val)
		default:
			seen = append(seen, -1)
		}
		if i == 1 {
			ch <- &node{20 + i}
		}
	}
	return seen
}

func main() {
	ch := make(chan np, 1)
	orig := &node{1}
	ch <- &node{2}
	fmt.Println("param:", param(orig, ch), orig.val)
	ch <- &node{3}
	fmt.Println("local:", local(ch))
	ch <- &node{4}
	fmt.Println("local ok:")
	fmt.Println(localOk(ch))
	c2 := make(chan *node, 1)
	c2 <- &node{5}
	fmt.Println("named:", named(c2))
	self := &node{1}
	ch <- &node{6}
	fmt.Println("receiver:", self.repoint(ch), self.val)
	ch <- &node{7}
	fmt.Println("closure:", inClosure(ch))
	ch <- &node{8}
	fmt.Println("captured:", captured(ch))

	ci := make(chan int, 1)
	ci <- 9
	fmt.Println("any:", toAny(ci))
	ce := make(chan *myErr, 1)
	ce <- &myErr{"boom"}
	fmt.Println("error:", toError(ce))
	ce <- nil
	fmt.Println("nil error is nil:", toNilError(ce))
	cp := make(chan pt, 1)
	cp <- pt{1, 2}
	fmt.Println("stringer:", toStringer(cp))
	h := &holder{}
	ce <- &myErr{"held"}
	h.take(ce)
	fmt.Println("field:", h.err)
	ce <- &myErr{"mapped"}
	fmt.Println("map:", toMap(ce))
	ce <- &myErr{"deref"}
	fmt.Println("deref:", toDeref(ce))
	cs := make(chan string, 1)
	cs <- "generic"
	fmt.Println("type param:", toAnyT(cs))

	csl := make(chan ints, 1)
	csl <- ints{1, 2, 3}
	fmt.Println("slice:", toSlice(csl))
	ca := make(chan arr2, 1)
	ca <- arr2{4, 5}
	fmt.Println("array:", toArray(ca))
	ci <- 10
	fmt.Println("named ok:")
	fmt.Println(namedOk(ci))
	close(ci)
	fmt.Println(namedOk(ci))

	ce <- nil
	b, isErr := nilIntoAny(ce)
	fmt.Printf("nil into any: %v %T %v\n", b == nil, b, isErr)
	ce <- nil
	fmt.Println("nil into any field is nil:", nilIntoAnyField(ce))
	ce <- nil
	fmt.Println("nil into any map is nil:", nilIntoAnyMap(ce))
	ce <- nil
	fmt.Println("nil into any ok:")
	fmt.Println(nilIntoAnyOk(ce))
	cf := make(chan fn, 1)
	cf <- func() int { return 11 }
	fmt.Println("func:", toFunc(cf))
	cg := make(chan func() int, 1)
	cg <- func() int { return 12 }
	fmt.Println("fn:", toFn(cg))
	cf <- nil
	fmt.Println("nil func is nil:", nilFunc(cf))
	ch <- &node{13}
	fmt.Println("read first:", readFirst(ch))

	ce <- nil
	tp := toAnyT(ce)
	fmt.Printf("type param nil pointer: %v %T\n", tp == nil, tp)
	cerr := make(chan error, 1)
	cerr <- nil
	fmt.Println("type param nil error is nil:", toAnyT(cerr) == nil)
}
