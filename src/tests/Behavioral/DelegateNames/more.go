package main

import (
	"fmt"
	"reflect"

	"go2cs/DelegateNames/lib"
)

// Pipe is a generic func type.
type Pipe[T any] func(T) T

func (p Pipe[T]) Invoke(v T) T        { return p(p(v)) }
func (p Pipe[T]) Combine(q Pipe[T]) T { var zero T; return q.Invoke(p(zero)) }

// transformer is implemented by Pipe at the same type argument, inside and outside a generic function.
type transformer[T any] interface{ Invoke(T) T }

func through[T any](t transformer[T], v T) T { return t.Invoke(v) }

func wrapped[T any](f func(T) T) transformer[T] { return Pipe[T](f) }

// holder promotes Pipe's Invoke.
type holder[T any] struct{ Pipe[T] }

// deep has an Invoke one level further down than nearer's Handler does, so Handler's is the one selected.
type deep struct{ base }

type base struct{}

func (base) Invoke(s string) string { return "base " + s }
func (base) Clone() string          { return "base clone" }

type nearer struct {
	Handler
	deep
}

// boxed embeds the func type by pointer.
type boxed struct{ *Handler }

// mixed embeds the func type by pointer beside a struct with an Invoke one level down.
type mixed struct {
	*Handler
	deep
}

// foreign reaches the other package's Handler through that package's struct.
type foreign struct{ lib.Middle }

// renamed has Middle's fields, so Handler's methods are promoted through it.
type renamed Middle

// again is a func type defined from another one, and has none of its methods.
type again Handler

func (a again) Clone() string { return "again " + a("x") }

// same has a method named like a static member of System.Object.
type same struct{ n int }

func (s same) ReferenceEquals(a, b any) string { return fmt.Sprint(s.n, a == b) }

// value is a func value with fields around it, whose type declares the method.
type value struct {
	run  Handler
	runs []Handler
	by   map[string]Handler
}

func more(h Handler) {
	inc := Pipe[int](func(n int) int { return n + 1 })
	fmt.Println(inc.Invoke(1), inc(1), inc.Combine(inc))
	pf := inc.Invoke
	fmt.Println(pf(7), Pipe[int].Invoke(inc, 8))

	fmt.Println(through[int](inc, 6), holder[int]{inc}.Invoke(7), wrapped(func(s string) string { return s + "." }).Invoke("q"))
	var ti transformer[int] = inc
	_, isPipe := ti.(Pipe[int])
	fmt.Println(ti.Invoke(8), isPipe)

	n := nearer{Handler: h}
	fmt.Println(n.Invoke("r"), n.deep.Invoke("s"), n.Clone())
	var i Invoker = n
	fmt.Println(i.Invoke("t"))
	var x any = n
	fmt.Println(x.(Invoker).Invoke("u"))
	i = n.deep
	fmt.Println(i.Invoke("v"))

	b := boxed{&h}
	fmt.Println(b.Invoke("w"), b.Handler.Invoke("x"))
	i = b
	fmt.Println(i.Invoke("y"))

	i = &b
	fmt.Println(i.Invoke("I"))
	i = &h
	fmt.Println(i.Invoke("J"))
	mx := mixed{Handler: &h}
	i = mx
	fmt.Println(i.Invoke("K"), mx.Clone())
	i = &mx
	fmt.Println(i.Invoke("L"))

	lh := lib.Handler(func(s string) string { return s + "?" })
	i = lib.Middle{Handler: lh}
	fmt.Println(i.Invoke("M"))
	i = &lib.Middle{Handler: lh}
	fmt.Println(i.Invoke("N"))
	i = lib.Boxed{Handler: &lh}
	fmt.Println(i.Invoke("O"))
	i = &lib.Boxed{Handler: &lh}
	fmt.Println(i.Invoke("P"))
	i = &lh
	fmt.Println(i.Invoke("Q"))
	i = foreign{lib.Middle{Handler: lh}}
	fmt.Println(i.Invoke("R"))

	r := renamed{Handler: h}
	fmt.Println(r.Invoke("z"))
	i = r
	fmt.Println(i.Invoke("A"))

	fmt.Println(again(h).Clone())
	fmt.Println(same{1}.ReferenceEquals(2, 2))

	v := value{run: h, runs: []Handler{h}, by: map[string]Handler{"k": h}}
	fmt.Println(v.run.Invoke("B"), v.runs[0].Invoke("C"), v.by["k"].Invoke("D"))
	fmt.Println(Handler(func(s string) string { return "lit " + s }).Invoke("E"))

	x = h
	if inv, ok := x.(Invoker); ok {
		fmt.Println(inv.Invoke("F"))
	}
	switch t := x.(type) {
	case Handler:
		fmt.Println(t.Invoke("G"))
	}
	_, isClone := x.(interface{ Clone() string })
	fmt.Println(isClone)

	t := reflect.TypeOf(h)
	fmt.Println(t.NumMethod(), t.Method(0).Name)
	out := reflect.ValueOf(h).MethodByName("Invoke").Call([]reflect.Value{reflect.ValueOf("H")})
	fmt.Println(out[0])
	bt := reflect.TypeOf(bits(nil))
	for k := range bt.NumMethod() {
		fmt.Print(bt.Method(k).Name, " ")
	}
	fmt.Println()

	a := lib.Action{Name: "named"}
	fmt.Println(a.Name)
}
