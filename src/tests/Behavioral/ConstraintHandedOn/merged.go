// A constraint with a pointer term, or comparable, and two interfaces that declare one method.
package main

import (
	"fmt"
)

type mOne interface {
	Close() error
	One() int
}
type mTwo interface {
	Close() error
	Two() int
}

type fresh[T any] interface {
	*T
	mOne
	mTwo
}
type conn struct{ n int }

func (c *conn) Close() error { c.n = -1; return nil }
func (c *conn) One() int     { return c.n }
func (c *conn) Two() int     { return c.n * 2 }

func build[T any, P fresh[T]]() (P, int) {
	p := P(new(T))
	n := p.One() + p.Two()
	p.Close()
	return p, n + p.One()
}

type mBoth interface {
	comparable
	mOne
	mTwo
}
type mVal int

func (v mVal) Close() error { return nil }
func (v mVal) One() int     { return int(v) }
func (v mVal) Two() int     { return int(v) * 2 }

func mUse[T mBoth](a, b T) (bool, int) {
	err := a.Close()
	return a == b && err == nil, a.One() + b.Two()
}

func merged() {
	p, n := build[conn]()
	fmt.Println(p.n, n)
	fmt.Println(mUse(mVal(3), mVal(3)))
	fmt.Println(sumBoth(mVal(1), mVal(2)))
	fmt.Println(handOn(mVal(5)))
}

type mTyped interface {
	~int | ~int64
	mOne
	mTwo
}

func sumBoth[T mTyped](a, b T) (T, int, error)        { return a + b, (a + b).Two(), a.Close() }
func closeIt[T interface{ Close() error }](t T) error { return t.Close() }
func handOn[T mTyped](t T) (int, error)               { return t.One(), closeIt(t) }
