// DeferPointerMethodResults guards a deferred call of a POINTER-receiver method that RETURNS results,
// called with its full argument list: `defer out.Write([]byte{']'})` with `out *bytes.Buffer` (klog
// k8s_references.go:197). Go discards the results at unwind and binds the receiver at the defer statement.
//
// The defect (measured at 85f14bbaf4): the arity-N method-group path asked for the receiver's BOX group
// (`Ꮡout.Write`) only for a method without results, so a result-returning one kept the deref-alias group
// `Ꮡout.Value.Write`, a `this ref` extension that makes no delegate. The C# build failed with CS1503,
// CS1620 and CS1615 at each such site. golib's arity-N defer takes a Func, so the box group binds.
//
// Arms: a std type (bytes.Buffer.Write, two results) and a local type (two results, one result) through a
// pointer parameter; through a field of a pointed-to struct; on an escaping local; and with the pointer
// re-assigned after the defer, where Go still runs the method on the receiver the defer statement saw; and
// on a method's own pointer receiver; on a value local that does not escape (a later defer reads it), a
// parenthesized receiver, and a generic type's pointer method.
// promoted.go: a pointer method promoted through a value embed, on an element or behind a pointer field.
// Controls: a value-receiver method with a result, and a result-returning pointer method started by a go
// statement, which keeps its lambda (goǃ takes Actions only).
package main

import (
	"bytes"
	"fmt"
)

type acc struct{ n int }

func (a *acc) Add(x int) (int, error) { a.n += x; return a.n, nil }
func (a *acc) One(x int) int          { a.n += x; return a.n }
func (a acc) Peek(x int) int          { fmt.Println("peek", a.n, x); return a.n }

func (a *acc) Send(x int, done chan bool) (int, error) {
	a.n += x
	done <- true
	return a.n, nil
}

type box[T any] struct{ items []T }

func (b *box[T]) Put(x T) (int, error) { b.items = append(b.items, x); return len(b.items), nil }

// own receiver: the deferred method runs on the method's own pointer receiver
func (a *acc) Twice(x int) { defer a.Add(x); a.n += x }

type holder struct {
	buf bytes.Buffer
	a   acc
}

func paramStd(out *bytes.Buffer) {
	out.Write([]byte{'['})
	defer out.Write([]byte{']'})
	out.WriteString("param")
}

func paramTwo(a *acc) { defer a.Add(10); a.n++ }

func paramOne(a *acc) { defer a.One(100); a.n++ }

func fieldStd(h *holder) {
	defer h.buf.Write([]byte{')'})
	h.buf.WriteString("(field")
}

func fieldLocal(h *holder) { defer h.a.Add(1000); h.a.n++ }

func escapingLocal() int {
	var a acc
	p := &a
	func() { defer a.Add(5); a.n++ }()
	return p.n
}

func valueLocal() {
	var a acc
	defer func() { fmt.Println("value local:", a.n) }()
	defer a.Add(5)
	a.n++
}

func parenthesized(a *acc) { defer (a).Add(11); a.n++ }

func generic(b *box[int]) { defer b.Put(3); b.items = append(b.items, 1) }

func rebound(a *acc) *acc {
	first := a
	defer a.Add(7)
	a = &acc{n: 50}
	_ = a
	return first
}

func valueControl(a *acc) { defer a.Peek(3); a.n++ }

func goControl(a *acc, done chan bool) {
	go a.Send(2, done)
}

func main() {
	var b bytes.Buffer
	paramStd(&b)
	fmt.Println("std param:", b.String())

	a := &acc{}
	paramTwo(a)
	fmt.Println("two results:", a.n)
	paramOne(a)
	fmt.Println("one result:", a.n)

	h := &holder{}
	fieldStd(h)
	fieldLocal(h)
	fmt.Println("field:", h.buf.String(), h.a.n)

	fmt.Println("escaping local:", escapingLocal())
	valueLocal()

	p := &acc{}
	parenthesized(p)
	fmt.Println("parenthesized:", p.n)

	g := &box[int]{}
	generic(g)
	fmt.Println("generic:", g.items)

	r := &acc{n: 1}
	first := rebound(r)
	fmt.Println("rebound:", first.n, r.n)

	a.Twice(20)
	fmt.Println("own receiver:", a.n)

	valueControl(a)
	fmt.Println("value control:", a.n)

	done := make(chan bool)
	goControl(a, done)
	<-done
	fmt.Println("go control:", a.n)
	promoted()
}
