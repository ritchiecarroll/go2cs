// fcsem: what a deferred call observes while a panic runs, read on Go, on today's emitted shape, and on route F-run
// (deferred calls run in the catch filter, on the first pass). COORD 2026-10-12, the filter-capture design's item 1.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// The Go functions on the stack from the caller of frames(), innermost first, package path trimmed.
func frames() string {
	pc := make([]uintptr, 64)
	n := runtime.Callers(2, pc)
	fs := runtime.CallersFrames(pc[:n])
	var names []string
	for {
		f, more := fs.Next()
		name := f.Function
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		names = append(names, name)
		if !more || name == "main.main" {
			break
		}
	}
	return strings.Join(names, " > ")
}

// 1. runtime.Callers from a recovering deferred call, the panic two deferring frames below.
func c() { panic("boom") }
func b() { defer func() {}(); c() }
func a() (r string) {
	defer func() {
		v := recover()
		r = fmt.Sprint("recovered=", v, " callers=[", frames(), "]")
	}()
	b()
	return "no panic"
}

// 2. Callers from a NON-recovering deferred call in a middle frame, while the panic runs through it.
var midCallers string

func c3() { panic("mid") }
func b3() { defer func() { midCallers = frames() }(); c3() }
func a3() (r string) {
	defer func() { recover(); r = "mid callers=[" + midCallers + "]" }()
	b3()
	return
}

// 3. A panic during a panic: the second replaces the first, an outer recover sees the second.
func chain() (r string) {
	defer func() { r = fmt.Sprint("chain recovered=", recover()) }()
	defer func() { panic("second") }()
	panic("first")
}

// 4. recover() answers the value exactly once.
func once() (r string) {
	defer func() { r += fmt.Sprint(" then=", recover()) }()
	defer func() { r += fmt.Sprint("first=", recover()) }()
	panic("v")
}

// 5. A mapped runtime fault (nil dereference) through a non-recovering deferring frame keeps ONE panic.
type T struct{ x int }

var faultSeen []string

func deref(p *T) int { defer func() { faultSeen = append(faultSeen, "deref-defer") }(); return p.x }
func mid(p *T) int   { defer func() { faultSeen = append(faultSeen, "mid-defer") }(); return deref(p) }
func fault() (r string) {
	defer func() {
		e := recover()
		var re runtime.Error
		err, isErr := e.(error)
		r = fmt.Sprint("fault runtime.Error=", isErr && errors.As(err, &re), " seen=", faultSeen, " msg=", e)
	}()
	mid(nil)
	return
}

// 6. debug.Stack from a recovering deferred call: does it show the frames the panic ran through?
func c2() { panic("s") }
func b2() { defer func() {}(); c2() }
func stackProbe() (r string) {
	defer func() {
		recover()
		s := string(debug.Stack())
		r = fmt.Sprint("debug.Stack shows c2=", strings.Contains(s, "main.c2("), " b2=", strings.Contains(s, "main.b2("), " gopanic=", strings.Contains(s, "panic("))
	}()
	b2()
	return
}

// 7. Defers of every frame between the panic and the recovery run innermost first, each frame's own in LIFO.
var order []string

func l3() {
	defer func() { order = append(order, "l3a") }()
	defer func() { order = append(order, "l3b") }()
	panic("x")
}
func l2() { defer func() { order = append(order, "l2") }(); l3() }
func l1() (r string) {
	defer func() { recover(); order = append(order, "l1"); r = "order=" + strings.Join(order, ",") }()
	l2()
	return
}

// 8. A recovered panic's frame returns its named result; the caller continues normally.
func named() (n int) {
	defer func() { recover(); n = 42 }()
	panic("named")
}

// 9. A panic left unrecovered through a deferring frame, re-panicked by the recovering frame's caller chain.
func rethrow() (r string) {
	defer func() { r = fmt.Sprint("outer recovered=", recover()) }()
	func() {
		defer func() { panic(fmt.Sprint("re:", recover())) }()
		panic("inner")
	}()
	return
}

func main() {
	fmt.Println("1", a())
	fmt.Println("2", a3())
	fmt.Println("3", chain())
	fmt.Println("4", once())
	fmt.Println("5", fault())
	fmt.Println("6", stackProbe())
	fmt.Println("7", l1())
	fmt.Println("8 named=", named())
	fmt.Println("9", rethrow())
}
