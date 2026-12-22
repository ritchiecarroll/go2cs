package main

import (
	"fmt"
	"iter"
)

func one(yield func(int) bool)           { _ = yield(1) && yield(2) }
func pairs(yield func(int, string) bool) { _ = yield(1, "a") && yield(2, "b") }
func none(yield func() bool)             { _ = yield() && yield() }
func repeat[T any](yield func(T) bool)   { var zero T; _ = yield(zero) && yield(zero) }
func words(yield func([]string) bool)    { _ = yield([]string{"x", "y"}) && yield(nil) }

type counter struct{ n int }

func (c counter) up(yield func(int) bool) {
	for i := range c.n {
		if !yield(i) {
			return
		}
	}
}

func (c *counter) each(yield func(*counter, int) bool) {
	for c.n > 0 && yield(c, c.n) {
		c.n--
	}
}

type walker interface {
	up(yield func(int) bool)
}

// A function named in the range clause, with a defer in the loop's body.
func byName() {
	for x := range one {
		defer fmt.Println("one", x)
	}
	fmt.Println("after one")
}

func noVariable() (n int) {
	for range one {
		defer func() { n++ }()
	}
	for range none {
		defer func() { n += 10 }()
	}
	for range pairs {
		defer func() { n += 100 }()
	}
	return 1000
}

func byPair() {
	for k, s := range pairs {
		defer fmt.Println("pair", k, s)
	}
	for k := range pairs {
		defer fmt.Println("key", k)
	}
	for _, s := range pairs {
		defer fmt.Println("value", s)
	}
}

func byMethod(w walker) {
	c := counter{2}
	for i := range c.up {
		defer fmt.Println("method", i)
	}
	for i := range (counter{1}).up {
		defer fmt.Println("literal's method", i)
	}
	for p, i := range c.each {
		defer fmt.Println("pointer method", p.n, i)
	}
	for i := range w.up {
		defer fmt.Println("interface method", i)
	}
}

func byInstance() {
	for s := range repeat[string] {
		defer fmt.Printf("instance %q\n", s)
	}
	for s := range words {
		defer fmt.Println("slice", len(s))
	}
}

func byValue(seq iter.Seq[int]) {
	f := one
	for x := range f {
		defer fmt.Println("variable", x)
	}
	for x := range seq {
		defer fmt.Println("iter.Seq", x)
	}
	for x := range func(yield func(int) bool) { yield(7) } {
		defer fmt.Println("literal", x)
	}
}

// A loop left early, and a recover that ends a panic of the loop's body.
func early() (n int) {
	defer func() { fmt.Println("recovered", recover()) }()
	for x := range one {
		defer func() { n += x }()
		if x == 2 {
			panic("two")
		}
	}
	return 5
}

func main() {
	byName()
	fmt.Println(noVariable())
	byPair()
	byMethod(counter{1})
	byInstance()
	byValue(one)
	fmt.Println(early())
}
