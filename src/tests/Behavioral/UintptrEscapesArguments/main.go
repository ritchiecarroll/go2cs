// UintptrEscapesArguments guards the pointer arguments of a function declared //go:uintptrescapes, as syscall's
// (*Proc).Call and (*LazyProc).Call are on Windows: what `uintptr(unsafe.Pointer(p))` names in the argument list stays
// alive, and in its place, until the call returns. Each callee here collects garbage, which moves what nothing holds,
// and only then writes through the number it was given.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type proc struct{ calls int }

var churn [][]byte

// collect moves what can move: garbage of the size of the test's buffers lies before them, and three collections compact.
func collect() {
	for i := 0; i < 3; i++ {
		for k := 0; k < 2000; k++ {
			churn = append(churn, make([]byte, 40+k%50))
		}

		churn = nil
		runtime.GC()
	}
}

func write(words ...uintptr) uintptr {
	collect()
	sum := uintptr(0)

	for i := 0; i+1 < len(words); i += 2 {
		if words[i] != 0 {
			*(*int64)(unsafe.Pointer(words[i])) = int64(words[i+1])
		}

		sum += words[i+1]
	}

	return sum
}

//go:uintptrescapes
func (p *proc) Call(a ...uintptr) (uintptr, error) {
	p.calls++
	return write(a...), nil
}

//go:uintptrescapes
func call(dst, value uintptr) uintptr { return write(dst, value) }

//go:uintptrescapes

// tell has a blank line below its directive, as the Call of golang.org/x/sys/windows has.
func tell(dst, value uintptr) { write(dst, value) }

//go:uintptrescapes
func same[T any](kept T, dst, value uintptr) T {
	write(dst, value)
	return kept
}

//go:uintptrescapes
func signal(done chan bool, dst, value uintptr) {
	write(dst, value)
	done <- true
}

type record struct {
	a, b int64
	in   [4]int64
}

func newProc() *proc { return &proc{} }

// fresh returns a new buffer with garbage before it, which a compacting collection takes away.
func fresh() []int64 {
	for i := 0; i < 1000; i++ {
		churn = append(churn, make([]byte, 40))
	}

	churn = nil
	return make([]int64, 4)
}

func value() uintptr { return 100 }

//go:uintptrescapes
func pair(dst, value uintptr) (uintptr, string) { return write(dst, value), "pair" }

var early, late = fresh(), fresh()

var earlyValue = call(uintptr(unsafe.Pointer(&early[1])), 34)

var lateValue, lateText = pair(uintptr(unsafe.Pointer(&late[2])), 35)

// label calls in its case labels, which no statement stands before or after.
func label(n uintptr, s []int64) string {
	switch {
	case n == 0:
		return "zero"
	case call(uintptr(unsafe.Pointer(&s[0])), 36) == n:
		return "first"
	case n > 36 && call(uintptr(unsafe.Pointer(&s[1])), 37) == n:
		return "second"
	}

	switch n {
	case call(uintptr(unsafe.Pointer(&s[2])), 38), call(uintptr(unsafe.Pointer(&s[3])), 39):
		return "third"
	}

	return "none"
}

func result(p *proc, s []int64) (n uintptr, err error) {
	defer func() { recover() }()
	return p.Call(uintptr(unsafe.Pointer(&s[2])), 14)
}

func plain(s []int64) uintptr {
	return call(uintptr(unsafe.Pointer(&s[3])), 15)
}

func main() {
	p := newProc()

	s := fresh()
	p.Call(uintptr(unsafe.Pointer(&s[1])), 5)
	fmt.Println("statement", s)

	s = fresh()
	newProc().Call(uintptr(unsafe.Pointer(&s[0])), 6)
	fmt.Println("receiver from a call", s)

	s = fresh()
	n, _ := p.Call(uintptr(unsafe.Pointer(&s[1])), 7, uintptr(unsafe.Pointer(&s[3])), 8)
	fmt.Println("two pointers", s, n)

	s = fresh()
	p.Call(uintptr(unsafe.Pointer(&s[1])), value(), uintptr(unsafe.Pointer(&fresh()[1])), value())
	fmt.Println("beside calls", s)

	s = fresh()
	if n, _ := p.Call(uintptr(unsafe.Pointer(&s[0])), 9); n == 9 {
		fmt.Println("if", s)
	}

	s = fresh()
	if call(uintptr(unsafe.Pointer(&s[0])), 10) == 10 && call(uintptr(unsafe.Pointer(&s[1])), 11) == 11 {
		fmt.Println("condition", s)
	}

	s = fresh()
	tell(uintptr(unsafe.Pointer(&s[2])), 12)
	fmt.Println("no result", s)

	s = fresh()
	q := unsafe.Pointer(&s[3])
	tell(uintptr(q), 13)
	fmt.Println("a pointer variable", s)

	s = fresh()
	n, _ = result(p, s)
	fmt.Println("named results", s, n)

	s = fresh()
	n = plain(s)
	fmt.Println("result", s, n)

	s = fresh()
	n = call(uintptr(unsafe.Pointer(&s[0])), call(uintptr(unsafe.Pointer(&s[1])), 16))
	fmt.Println("nested", s, n)

	s = fresh()
	for i := 0; i < 3 && call(uintptr(unsafe.Pointer(&s[i])), 17) == 17; i++ {
	}
	fmt.Println("loop condition", s)

	s = fresh()
	i := 0
	for n, _ := p.Call(uintptr(unsafe.Pointer(&s[0])), 18); n < 21; n, _ = p.Call(uintptr(unsafe.Pointer(&s[i])), 18+uintptr(i)) {
		i++
	}
	fmt.Println("loop clauses", s)

	s = fresh()
	func() {
		defer tell(uintptr(unsafe.Pointer(&s[1])), value())
		defer p.Call(uintptr(unsafe.Pointer(&s[2])), 28, uintptr(unsafe.Pointer(&s[3])), 29)
		first := unsafe.Pointer(&s[0])
		defer tell(uintptr(unsafe.Pointer((uintptr(first)+7)&^7)), value())
	}()
	fmt.Println("deferred", s)

	s = fresh()
	third := unsafe.Pointer(&s[2])
	if s[0] == 1 || call(uintptr(unsafe.Pointer(uintptr(third)+value()-92)), 31) == 31 {
		tell(uintptr(unsafe.Pointer((uintptr(third)-1)&^7)), 32)
	}
	fmt.Println("arithmetic", s)

	s = fresh()
	done := make(chan bool)
	go signal(done, uintptr(unsafe.Pointer(&s[0])), 30)
	<-done
	fmt.Println("goroutine", s)

	s = fresh()
	fmt.Println("generic", same("kept", uintptr(unsafe.Pointer(&s[0])), 31), same[int](1, uintptr(unsafe.Pointer(&s[1])), 32), s)

	s = fresh()
	words := []uintptr{0, 33}
	p.Call(words...)
	fmt.Println("spread", s, p.calls)

	var x int64
	r := &record{}
	tell(uintptr(unsafe.Pointer(&x)), 22)
	tell(uintptr(unsafe.Pointer(&r.b)), 23)
	tell(uintptr(unsafe.Pointer(&r.in[2])), 24)
	tell(uintptr(unsafe.Pointer(r)), 25)
	tell(uintptr(unsafe.Pointer(nil)), 26)
	fmt.Println("a variable and fields", x, *r)

	func() {
		s := fresh()
		p.Call(uintptr(unsafe.Pointer(&s[1])), 27)
		fmt.Println("in a function literal", s)
	}()

	fmt.Println("package variables", early, earlyValue, late, lateValue, lateText)

	s = fresh()
	fmt.Println("case labels", label(0, s), label(36, s), label(37, s), label(39, s), label(40, s), s)

	fmt.Println("calls", p.calls)
}
