// Guards a func literal assigned to a local that returns an interface while its only return arm is a value.
//
// C# infers a `var` lambda's delegate type from its return arms, so `fn := func(h Handler) Handler { return
// canonical{…} }` became `Func<Handler, canonical>`. Delegate covariance converts a result of reference type
// only, so passing that local on as `func(Handler) Handler` failed to compile (CS0029, gorilla/handlers'
// CanonicalHost middleware). The literal now states its declared result.
//
// Struct, Generic and Named return a struct, a generic struct and a named int through the interface. Called
// only calls its local. Pointer (an adapter class) and Same (the interface itself) convert through covariance
// and keep the inferred form. VarForm is Go's `var fn = func…`, which already declares its func type.
package main

import "fmt"

type Handler interface{ lock() string }

type canonical struct {
	next Handler
	host string
}

func (c canonical) lock() string {
	if c.next == nil {
		return "canonical " + c.host
	}

	return "canonical " + c.host + " -> " + c.next.lock()
}

type wrap[T any] struct{ v T }

func (w wrap[T]) lock() string { return fmt.Sprint("wrap ", w.v) }

type code int

func (c code) lock() string { return fmt.Sprint("code ", int(c)) }

type ptrOnly struct{ s string }

func (p *ptrOnly) lock() string { return "ptr " + p.s }

type leaf string

func (l leaf) lock() string { return "leaf " + string(l) }

func Struct(host string) func(h Handler) Handler {
	fn := func(h Handler) Handler {
		return canonical{h, host}
	}

	return fn
}

func Generic[T any](v T) func(h Handler) Handler {
	fn := func(h Handler) Handler {
		return wrap[T]{v}
	}

	return fn
}

func Named(n int) func(h Handler) Handler {
	fn := func(h Handler) Handler {
		return code(n)
	}

	return fn
}

func Called() string {
	fn := func(host string) Handler { return canonical{nil, host} }
	return fn("called").lock()
}

func Pointer(s string) func(h Handler) Handler {
	fn := func(h Handler) Handler {
		return &ptrOnly{s}
	}

	return fn
}

func Same() func(h Handler) Handler {
	fn := func(h Handler) Handler {
		return h
	}

	return fn
}

func VarForm(host string) func(h Handler) Handler {
	var fn = func(h Handler) Handler { return canonical{h, host} }
	return fn
}

func main() {
	middleware := []func(h Handler) Handler{Struct("example.org"), Generic(42), Generic("x"), Named(7), Pointer("p"), Same(), VarForm("var.example.org")}

	for _, m := range middleware {
		fmt.Println(m(leaf("next")).lock())
	}

	fmt.Println(Called())
	fmt.Println(Struct("outer")(Struct("inner")(leaf("end"))).lock())
}
