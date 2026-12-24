package main

import (
	"fmt"
	"strings"
)

// Go evaluates a call's function value, and a method call's receiver, before its arguments. When the one argument is
// a multi-value call spread into the parameters, the converter hoists its results ahead of the statement, so a callee
// or receiver that is itself a call must be hoisted ahead of them.

var trace []string

func note(s string) { trace = append(trace, s) }

func flush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(trace, ","))
	trace = nil
}

func g() (int, int) {
	note("g")
	return 1, 2
}

func g3() (int, int, int) {
	note("g3")
	return 1, 2, 3
}

func one() int {
	note("one")
	return 7
}

func pick() func(int, int) int {
	note("pick")
	return func(a, b int) int { return a + b }
}

func pick3() func(int, int, int) int {
	note("pick3")
	return func(a, b, c int) int { return a + b + c }
}

func pickOne() func(int) int {
	note("pickOne")
	return func(a int) int { return a }
}

func pickVariadic() func(...int) int {
	note("pickVariadic")
	return func(xs ...int) int { return len(xs) }
}

func gs() []int {
	note("gs")
	return []int{1, 2}
}

func pickGeneric[T any]() func(T, T) T {
	note("pickGeneric")
	return func(a, b T) T { return b }
}

type acc struct{ n int }

func (a acc) add(x, y int) int { return a.n + x + y }

func (a *acc) addPtr(x, y int) int { return a.n + x + y }

func mk() acc {
	note("mk")
	return acc{n: 10}
}

func mkPtr() *acc {
	note("mkPtr")
	return &acc{n: 20}
}

type holder struct{ a acc }

func (h holder) get() acc {
	note("get")
	return h.a
}

func newHolder() holder {
	note("newHolder")
	return holder{a: acc{n: 30}}
}

func pickNote() func(int, int) {
	note("pickNote")
	return func(a, b int) { note(fmt.Sprintf("call %d", a+b)) }
}

func sendTo(ch chan int) func(int, int) {
	note("sendTo")
	return func(a, b int) { ch <- a + b }
}

var fv = func(a, b int) int { return a * b }

var global acc

func main() {
	// The two forms: a callee that is a call, and a method receiver that is a call.
	fmt.Println(pick()(g()))
	flush("callee call")

	fmt.Println(mk().add(g()))
	flush("receiver call")

	fmt.Println(mkPtr().addPtr(g()))
	flush("pointer receiver call")

	fmt.Println(newHolder().get().add(g()))
	flush("chained receiver calls")

	fmt.Println(pick3()(g3()))
	flush("three-value spread")

	fmt.Println((pick())(g()))
	flush("parenthesized callee")

	fmt.Println(pickGeneric[int]()(g()))
	flush("generic callee call")

	// As a statement's right side, in an assignment and a declaration.
	r := pick()(g())
	flush(fmt.Sprintf("declaration %d", r))

	r = mk().add(g())
	flush(fmt.Sprintf("assignment %d", r))

	// Near misses: nothing to hoist ahead of the spread.
	fmt.Println(fv(g()))
	flush("func variable callee")

	fmt.Println(global.add(g()))
	flush("plain receiver")

	fmt.Println(pickOne()(one()))
	flush("one-value argument")

	fmt.Println(pickVariadic()(gs()...))
	flush("ellipsis")

	// go and defer statements evaluate the callee and its arguments at the statement.
	done := make(chan int)
	go func() { done <- pick()(g()) }()
	flush(fmt.Sprintf("go %d", <-done))

	func() {
		defer func() { flush("deferred ran") }()
		defer fmt.Println(pick()(g()))
		flush("defer")
	}()

	// The spread call is itself the go or defer statement's call: its callee and arguments are evaluated at the statement.
	ch := make(chan int)
	go sendTo(ch)(g())
	v := <-ch
	flush(fmt.Sprintf("go spread %d", v))

	func() {
		defer func() { flush("deferred spread ran") }()
		defer pickNote()(g())
		flush("defer spread")
	}()

	printPackageLevel()
	printShortCircuit()
	printLeftCalls()
	printTwoSpreads()
	printDeferredReceivers()
	printStoresByBytes()
	printThunkSpreads()
	varDeclarations(4)
}
