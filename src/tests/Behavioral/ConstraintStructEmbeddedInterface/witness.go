package main

import (
	"bytes"
	"fmt"
	"go2cs/ConstraintStructEmbeddedInterface/lib"
	"io"
	"strings"
)

func names[T lib.Namer](xs ...T) (s string) {
	for _, x := range xs {
		s += x.Name() + ";"
	}
	return
}

func logs[T lib.Logger](xs []T) {
	for i, x := range xs {
		var into []int
		n, err := x.Move(i, 5, &into)
		fmt.Println(x.Name(), x.Logf("(%d,%v)", i, "z"), n, err, into)
		x.Reset()
		fmt.Println(x.Name())
	}
}

func keys[A any, T lib.Pair[A]](xs []T, a A) (r []A) {
	for _, x := range xs {
		r = append(r, x.Put(a), x.Key())
	}
	return
}

func drain[T io.Reader](xs []T) (s string) {
	for _, x := range xs {
		b := make([]byte, 4)
		n, err := x.Read(b)
		s += fmt.Sprint(string(b[:n]), err, ";")
	}
	return
}

type kv struct{ k int }

func (p *kv) Key() int      { return p.k }
func (p *kv) Put(n int) int { o := p.k; p.k = n; return o }

type a1 struct{ lib.Logger }
type a2 struct {
	a1
	x int
}
type a3 struct {
	*a2
	y string
}
type a4 struct{ lib.Logged }
type a5 struct{ *lib.Logged }
type a6 struct{ lib.Hid }
type a7 struct {
	lib.Logger
	lib.Low
	z int
}
type a8 struct {
	a1
	lib.Low
}
type g1[T any] struct {
	lib.Logger
	v T
}
type g2[T any] struct {
	g1[T]
	w T
}
type p1 struct{ lib.Pair[int] }
type p2[A any] struct{ lib.Pair[A] }
type rd struct {
	io.Reader
	n int
}
type rw struct{ io.ReadWriter }
type own struct{ lib.Logger }

func (o *own) Name() string { return "own+" + o.Logger.Name() }

type nested struct{ own }

func attempt(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

// witnesses calls each constraint method on the elements of a slice: the constraint is another package's, so the call
// goes through its dynamic witness, which finds the method in the generated method set of the struct.
func witnesses() {
	it := func(s string) *lib.Log { return &lib.Log{N: s} }
	x := a1{it("a")}
	attempt("a1", func() { logs([]*a1{&x}); logs([]a1{x}) })
	attempt("a2", func() { logs([]*a2{{a1{it("b")}, 1}}); logs([]a2{{a1{it("c")}, 1}}) })
	attempt("a3", func() { logs([]*a3{{&a2{a1{it("d")}, 1}, "y"}}); logs([]a3{{&a2{a1{it("e")}, 1}, "y"}}) })
	attempt("a4", func() { logs([]*a4{{lib.Logged{Logger: it("f")}}}); logs([]a4{{lib.Logged{Logger: it("g")}}}) })
	attempt("a5", func() { logs([]*a5{{&lib.Logged{Logger: it("h")}}}); logs([]a5{{&lib.Logged{Logger: it("i")}}}) })
	attempt("a6", func() { fmt.Println(names([]*a6{{lib.NewHid(it("j"))}}...), names([]a6{{lib.NewHid(it("k"))}}...)) })
	attempt("a8", func() {
		fmt.Println(names([]*a8{{a1{it("l")}, lib.Low{N: 3}}}...), names([]a8{{a1{it("l")}, lib.Low{N: 4}}}...))
	})
	attempt("g1", func() { logs([]*g1[int]{{it("m"), 1}}); logs([]g1[string]{{it("n"), "s"}}) })
	attempt("g2", func() { logs([]*g2[int]{{g1[int]{it("o"), 1}, 2}}) })
	attempt("p1", func() { fmt.Println(keys([]*p1{{&kv{3}}}, 9), keys([]p1{{&kv{4}}}, 8)) })
	attempt("p2", func() { fmt.Println(keys([]*p2[int]{{&kv{5}}}, 7), keys([]p2[int]{{&kv{6}}}, 6)) })
	attempt("rd", func() {
		fmt.Println(drain([]*rd{{strings.NewReader("hello"), 1}}), drain([]rd{{strings.NewReader("abc"), 1}}))
	})
	attempt("rw", func() { fmt.Println(drain([]*rw{{bytes.NewBufferString("wxyz")}})) })
	attempt("own", func() { logs([]*own{{it("q")}}); logs([]*nested{{own{it("r")}}}) })
	attempt("nil", func() { fmt.Println(names([]*a1{nil}...)) })
	attempt("empty", func() { fmt.Println(names([]*a1{{}}...)) })
	attempt("empty value", func() { fmt.Println(names([]a1{{}}...)) })
	y := &a7{it("s"), lib.Low{N: 1}, 2}
	fmt.Println(y.z, y.Logger.Name(), y.Low.Name())
}
