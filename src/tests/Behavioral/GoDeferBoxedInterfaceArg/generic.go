package main

import "fmt"

// A generic function under go or defer, with an argument of a defined type for a parameter written out, or the other way
// round (J442): the function's type arguments are fixed, and the argument is converted when the call is made.

type names []string

type table map[string]int

type grid [2]string

type step func(int) int

type pipe chan int

type list[T any] []T

var done = make(chan bool, 1)

func tell(a ...any) {
	fmt.Println(a...)
	done <- true
}

func plainSlice(xs []string) { tell("plain", len(xs)) }

func overSlice[T any](xs []T) { xs[0], xs[1] = xs[1], xs[0]; tell("slice", len(xs), xs[0]) }

func overMap[K comparable, V any](m map[K]V) { tell("map", len(m)) }

func overArray[T any](a [2]T) { tell("array", a[1]) }

func overFunc[T any](f func(T) T) { var v T; tell("func", f(v)) }

func overChan[T any](c <-chan T) { tell("chan", cap(c)) }

func overList[T any](xs list[T]) { tell("list", len(xs)) }

func overTwo[T any](xs []T, n int) { tell("two", len(xs), n) }

func withResult[T any](xs []T) (T, int) { tell("result", len(xs)); return xs[0], len(xs) }

func pair() (names, int) { return names{"p"}, 7 }

func genericCallees() {
	ns, tb, a, f, c := names{"a", "b"}, table{"k": 1}, grid{"x", "y"}, step(func(i int) int { return i + 1 }), make(pipe, 3)

	go plainSlice(ns)
	<-done
	go overSlice(ns)
	<-done
	fmt.Println(ns)
	go overMap(tb)
	<-done
	go overArray(a)
	<-done
	go overFunc(f)
	<-done
	go overChan(c)
	<-done
	go overList([]string{"l"})
	<-done
	go overTwo(ns, 3)
	<-done
	go overTwo(pair())
	<-done
	go withResult(ns)
	<-done
	go overSlice(append(ns, "c"))
	<-done
	overTwo(pair())
	<-done
	overList([]int{1, 2, 3})
	<-done

	drop := func() { <-done }

	func() {
		defer drop()
		defer overSlice(ns)
	}()
	func() {
		defer drop()
		defer overMap(tb)
	}()
	func() {
		b := a
		defer drop()
		defer overArray(b)
		b[1] = "late"
	}()
	func() {
		defer drop()
		defer overList([]string{"m", "n"})
	}()
	func() {
		defer drop()
		defer overTwo(pair())
	}()
	func() {
		defer drop()
		defer withResult(ns)
	}()
	fmt.Println(ns)
}
