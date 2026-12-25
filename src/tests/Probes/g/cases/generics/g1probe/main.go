// G1 probe: generic bodies over T = [3]int, each cell a shape where sharing the caller's array (no ΔCopy)
// would be observable. Every line prints what Go prints; the C# must match.
package main

import "fmt"

type A = [3]int

var glob A

func writeGlob() { glob[0] = 99 }

// --- the parameter's value ESCAPES at its last use --------------------------------------------------------

func id[T any](a T) T { return a }

type holder[T any] struct{ f T }

func store[T any](h *holder[T], a T)      { h.f = a }
func storeSlice[T any](s []T, a T)        { s[0] = a }
func capture[T any](a T) func() T         { return func() T { return a } }
func send[T any](c chan T, a T)           { c <- a }
func storeMap[T any](m map[int]T, a T)    { m[0] = a }
func storeAny[T any](p *any, a T)         { *p = a }
func storeLocalThenRet[T any](a T) T      { b := a; return b }
func twoRet[T any](a T) (T, int)          { return a, 1 }
func viaPtr[T any](a T) *T                { return &a }
func deferRead[T any](a T, out *string)   { defer func() { *out = fmt.Sprint(a) }() }
func goRead[T any](a T, done chan string) { go func() { done <- fmt.Sprint(a) }() }
func readAfterAliasStore[T any](a T, p *T) string {
	q := p // a LOCAL pointer that aliases the caller's array
	var z T
	*q = z
	return fmt.Sprint(a)
}
func readAfterClosureWrite[T any](a T, w func()) string {
	f := w // a local func value
	f()
	return fmt.Sprint(a)
}
func readAfterMethodWrite[T any](a T, h interface{ bump() }) string {
	h.bump()
	return fmt.Sprint(a)
}

type bumper struct{ p *A }

func (b bumper) bump() { b.p[1] = 77 }

func rangeOwned[T any](a T, w func()) string {
	loc := a
	p := &loc
	_ = p
	s := ""
	for i, x := range any(loc).(A) {
		if i == 0 {
			w()
		}
		s += fmt.Sprint(x, " ")
	}
	return s
}

func rangeTP[T [3]int](a T, w func(*T)) string {
	loc := a
	s := ""
	for i, x := range loc {
		if i == 0 {
			w(&loc)
		}
		s += fmt.Sprint(x, " ")
	}
	return s
}

func rangeTPAlias[T [3]int](a T) string {
	loc := a
	p := &loc
	s := ""
	for i, x := range loc {
		if i == 0 {
			(*p)[2] = 55
		}
		s += fmt.Sprint(x, " ")
	}
	return s
}

func loopRead[T any](a T, w func(), n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += fmt.Sprint(a, " ")
		if i == 0 {
			w()
		}
	}
	return s
}

func swap[T any](s []T) { s[0], s[1] = s[1], s[0] }

func main() {
	// escapes
	x := A{1, 2, 3}
	r := id(x)
	x[0] = 9
	fmt.Println("return:", r)

	x = A{1, 2, 3}
	var h holder[A]
	store(&h, x)
	x[0] = 9
	fmt.Println("field store:", h.f)

	x = A{1, 2, 3}
	sl := make([]A, 1)
	storeSlice(sl, x)
	x[0] = 9
	fmt.Println("slice store:", sl[0])

	x = A{1, 2, 3}
	f := capture(x)
	x[0] = 9
	fmt.Println("capture:", f())

	x = A{1, 2, 3}
	c := make(chan A, 1)
	send(c, x)
	x[0] = 9
	fmt.Println("send:", <-c)

	x = A{1, 2, 3}
	m := map[int]A{}
	storeMap(m, x)
	x[0] = 9
	fmt.Println("map store:", m[0])

	x = A{1, 2, 3}
	var an any
	storeAny(&an, x)
	x[0] = 9
	fmt.Println("any store:", an)

	x = A{1, 2, 3}
	r = storeLocalThenRet(x)
	x[0] = 9
	fmt.Println("local then return:", r)

	x = A{1, 2, 3}
	r, _ = twoRet(x)
	x[0] = 9
	fmt.Println("two results:", r)

	x = A{1, 2, 3}
	rp := viaPtr(x)
	x[0] = 9
	fmt.Println("address of param:", *rp)

	x = A{1, 2, 3}
	var out string
	func() {
		deferRead(x, &out)
	}()
	fmt.Println("defer read:", out)

	x = A{1, 2, 3}
	done := make(chan string)
	goRead(x, done)
	x[0] = 9
	fmt.Println("go read:", <-done)

	// writes of the caller's array inside the window
	x = A{1, 2, 3}
	fmt.Println("alias store:", readAfterAliasStore(x, &x))

	x = A{1, 2, 3}
	fmt.Println("closure write:", readAfterClosureWrite(x, func() { x[0] = 9 }))

	x = A{1, 2, 3}
	fmt.Println("method write:", readAfterMethodWrite(x, bumper{&x}))

	glob = A{1, 2, 3}
	fmt.Println("global write:", readAfterClosureWrite(glob, writeGlob))

	x = A{1, 2, 3}
	fmt.Println("loop read:", loopRead(x, func() { x[0] = 9 }, 2))

	// ranges
	x = A{1, 2, 3}
	fmt.Println("range owned:", rangeOwned(x, func() { x[1] = 9 }))

	fmt.Println("range tp written through &loc:", rangeTP(A{1, 2, 3}, func(p *A) { p[1] = 9 }))
	fmt.Println("range tp written through alias:", rangeTPAlias(A{1, 2, 3}))

	// swaps
	ss := []A{{1, 2, 3}, {4, 5, 6}}
	swap(ss)
	ss[0][0] = 0
	fmt.Println("swap:", ss)
}
