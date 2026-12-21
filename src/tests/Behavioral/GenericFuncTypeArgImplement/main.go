// Regression test: a generic type instantiated over a Go func type and assigned to an interface.
//
// The converter writes a func type as the framework delegate, `Action` or `Func<...>`, and the record
// `[assembly: GoImplement<Box<Action>, Getter>]` names it bare at file scope. Action and Func are in the
// set of System-colliding names, whose bare references are rooted at the package class for a LOCAL type of
// that name. This package declares no Action or Func, so rooting them named nothing (CS0426). Int32, which
// it does declare, must still be rooted (CS0104 otherwise).
package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{ v T }

func (b Box[T]) Get() int { return 1 }

type PBox[T any] struct{ v T }

func (p *PBox[T]) Get() int { return 2 }

// Int32 is named like System.Int32, and this package declares it: its bare reference is rooted.
type Int32 int32

func main() {
	var a Getter = Box[func()]{}
	var b Getter = Box[func() int]{}
	var c Getter = Box[func(int) string]{}
	var d Getter = &PBox[func(string)]{}
	var e Getter = Box[[]func() bool]{}
	var f Getter = Box[map[string]func(int) int]{}
	var g Getter = Box[Int32]{}
	var h Getter = Box[func(Int32) Int32]{}
	fmt.Println(a.Get(), b.Get(), c.Get(), d.Get(), e.Get(), f.Get(), g.Get(), h.Get())

	run := func(x Getter) int { return x.Get() * 10 }
	fmt.Println(run(Box[func()]{}), run(&PBox[func() int]{}))
}
