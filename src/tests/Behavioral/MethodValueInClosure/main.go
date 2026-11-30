package main

import "fmt"

// A method value taken INSIDE a function literal, with its receiver reached through a pointer parameter, a pointer
// receiver or a captured local. Go saves the receiver when the method value is evaluated; the converter evaluates it
// once into a temp declared ahead of the statement. Inside a literal that temp is still inside a lambda, so it must
// read a pointer parameter through its box, never through the `ref var` entry alias, which a lambda cannot capture
// (CS8175: the whole package failed to build).

type node struct{ kind int }

func (n *node) Kind() int { return n.kind }

func (n node) Val() int { return n.kind }

type holder struct {
	attrs *node
	inner node
}

func (h *holder) First() int { return h.attrs.kind }

// A pointer-receiver method value through a pointer field of a pointer parameter.
func viaParam(h *holder) func() int {
	return func() int {
		f := h.attrs.Kind
		return f()
	}
}

// A value-receiver method value through the same field: the temp holds the pointee's copy.
func valueThroughField(h *holder) func() int {
	return func() int {
		f := h.attrs.Val
		return f()
	}
}

// A value-receiver method value on the pointer parameter itself.
func valueOnParam(n *node) func() int {
	return func() int {
		f := n.Val
		return f()
	}
}

// The enclosing method's own pointer receiver.
func (h *holder) viaReceiver() func() int {
	return func() int {
		f := h.attrs.Kind
		return f()
	}
}

// Two literals deep.
func nested(h *holder) func() int {
	return func() int {
		g := func() int {
			f := h.attrs.Val
			return f()
		}
		return g()
	}
}

// The copy is taken when the method value is evaluated, so a later write does not reach it.
func writeAfter(h *holder) func() int {
	return func() int {
		f := h.attrs.Val
		h.attrs.kind = 99
		return f()
	}
}

// A captured local that escapes to the heap: the temp reads the literal's own view of it.
func boxedLocal() func() int {
	n := node{kind: 5}
	p := &n
	return func() int {
		f := n.Val
		n.kind = 6
		return f() + p.kind*0
	}
}

// Forms that never declared a temp, kept beside them: a field's address, the parameter's own method, a returned
// method value and one passed as an argument.
func fieldAddress(h *holder) func() int {
	return func() int {
		f := h.inner.Kind
		return f()
	}
}

func paramMethod(h *holder) func() int {
	return func() int {
		f := h.First
		return f()
	}
}

func returned(h *holder) func() func() int {
	return func() func() int {
		return h.attrs.Kind
	}
}

func call(f func() int) int { return f() }

func argument(h *holder) func() int {
	return func() int {
		return call(h.attrs.Kind)
	}
}

func main() {
	h := &holder{attrs: &node{kind: 7}, inner: node{kind: 3}}
	fmt.Println(viaParam(h)(), valueThroughField(h)(), valueOnParam(&node{kind: 4})(), h.viaReceiver()(), nested(h)())

	w := &holder{attrs: &node{kind: 8}}
	fmt.Println(writeAfter(w)(), w.attrs.kind, boxedLocal()())

	fmt.Println(fieldAddress(h)(), paramMethod(h)(), returned(h)()(), argument(h)())
}
