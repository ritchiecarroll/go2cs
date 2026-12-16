package main

import (
	"fmt"
	"runtime"
)

// Go dereferences the receiver to call a VALUE-receiver method through a pointer, so the call
// panics on a nil pointer even when the method never touches its receiver. A POINTER-receiver
// method is called with the nil pointer itself and does not panic until it dereferences it.
// Covered: a call in a closure, a direct call in a named function, a method value (Go panics at
// the binding), and a call through an interface holding the nil pointer.
//
// Through an interface, Go's text depends on its optimizer: a call in a //go:noinline function runs Go's (*T).Hello
// wrapper and panics with "value method main.T.Hello called using nil *T pointer"; a conversion and call in one
// closure is devirtualized and faults as a nil dereference. go2cs gives the wrapper's text for both, so the
// devirtualized arm prints only that the panic is a runtime.Error (docs/KnownIssues.md, "A value method called
// through a nil pointer can panic with Go's wrapper text where Go prints the nil-pointer text").

type T struct{ n int }

func (T) Hello() string { return "hello" }

func (t T) N() int { return t.n }

func (*T) PtrHello() string { return "ptr hello" }

type Helloer interface{ Hello() string }

func direct(p *T) string { return p.Hello() }

//go:noinline
func viaInterface(h Helloer) string { return h.Hello() }

func isRuntimeError(f func() string) (s string) {
	defer func() {
		_, ok := recover().(runtime.Error)
		s = fmt.Sprint("panicked with a runtime.Error: ", ok)
	}()
	return f()
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked:", r)
		}
	}()
	fmt.Println(name, "returned:", f())
}

func main() {
	var p *T = nil
	try("value receiver, receiver unused", func() string { return p.Hello() })
	try("value receiver, reads a field", func() string { return fmt.Sprint(p.N()) })
	try("pointer receiver, receiver unused", func() string { return p.PtrHello() })
	try("direct call in a named func", func() string { return direct(p) })
	try("method value", func() string { f := p.Hello; return "bound " + f() })
	try("through an interface", func() string { return viaInterface(p) })
	try("through an interface, devirtualized", func() string {
		return isRuntimeError(func() string { var h Helloer = p; return h.Hello() })
	})

	q := &T{n: 7}
	try("value receiver via non-nil pointer", func() string { return fmt.Sprint(q.Hello(), " ", q.N()) })
}
