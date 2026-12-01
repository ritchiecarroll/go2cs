package main

import (
	"errors"
	"fmt"
)

type Stop func(error)
type Cause func(error)

type T struct{ name string }

func (t T) use(n int, s Stop)            { fmt.Println(t.name, n, s == nil) }
func (t *T) usePtr(n int, f func(error)) { fmt.Println(t.name, n, f == nil) }

type User interface{ use(n int, s Stop) }

func two() (int, func(error))    { return 4, func(error) { fmt.Println("called two") } }
func twoNil() (int, func(error)) { return 5, nil }
func twoCause() (int, Cause)     { return 6, func(err error) { fmt.Println("cause", err) } }

func useNamed(n int, s Stop) {
	if s != nil {
		s(errors.New("e"))
	}
	fmt.Println("named", n, s == nil)
}

func useFunc(n int, f func(error)) {
	if f != nil {
		f(errors.New("f"))
	}
	fmt.Println("func", n, f == nil)
}

func useG[E any](n int, f func(E)) { fmt.Println("generic", n, f == nil) }

func useVar(n int, fs ...Stop) { fmt.Println("variadic", n, len(fs), fs[0] == nil) }

func mk[E any]() (int, func(E)) { return 7, func(E) {} }

func wrapNamed() (int, Stop)        { return two() }
func wrapFunc() (int, func(error))  { return twoCause() }

func order(tag string) int { fmt.Print(tag, " "); return 1 }

func main() {
	t := T{"t"}
	t.use(two())
	t.usePtr(twoCause())
	var u User = t
	u.use(twoNil())

	f := useNamed
	f(two())
	g := T.use
	_ = g
	func(n int, s Stop) { fmt.Println("literal", n, s == nil) }(two())

	useFunc(twoCause())
	useG[error](twoCause())
	useG(mk[error]())
	useVar(two())

	n, s := wrapNamed()
	fmt.Println(n, s == nil)
	n2, c := wrapFunc()
	c(errors.New("w"))
	fmt.Println(n2)

	defer useNamed(two())
	defer t.use(twoNil())
	done := make(chan bool)
	go func() { useNamed(twoNil()); done <- true }()
	<-done

	r := useR(two())
	fmt.Println(r + order("after"))
}

func useR(n int, s Stop) int { return n * 2 }
