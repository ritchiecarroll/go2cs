// ChanDirectionAssert guards a channel's DIRECTION through an interface. In Go, chan int,
// <-chan int and chan<- int are three dynamic types. go2cs emits one channel<T> for all three
// and carries the direction on the value, so a type assertion, a type switch, interface ==
// and an interface-keyed map must each read that direction. Before the fix, an assertion to
// any of the three answered true for every value, a switch with two of the labels did not
// build (CS8120), and interface == and map[any] keys ignored the direction.
package main

import (
	"fmt"
	"reflect"
)

type C chan int

func kind(v any) string {
	switch v.(type) {
	case <-chan int:
		return "recv"
	case chan<- int:
		return "send"
	case chan int:
		return "bidi"
	case chan (<-chan int):
		return "bidi of recv"
	case chan chan int:
		return "bidi of bidi"
	}
	return "other"
}

// Two labels in one case: Go binds x at the switch operand's type, any.
func either(v any) string {
	switch x := v.(type) {
	case chan int, <-chan int:
		return fmt.Sprintf("bidi or recv: %T", x)
	}
	return "neither"
}

// An array element: the value carries its length beside the direction, and the direction still decides.
func arrays(v any) string {
	switch v.(type) {
	case chan [2]int:
		return "bidi"
	case <-chan [2]int:
		return "recv"
	case chan<- [2]int:
		return "send"
	}
	return "other"
}

func assertPanic(f func()) (msg string) {
	defer func() { msg = fmt.Sprint(recover()) }()
	f()
	return "no panic"
}

func main() {
	c := make(chan int, 1)
	var ri any = (<-chan int)(c)
	var si any = (chan<- int)(c)
	var bi any = c

	_, isBidi := ri.(chan int)
	_, isRecv := ri.(<-chan int)
	_, isSend := ri.(chan<- int)
	fmt.Println("recv value:", isBidi, isRecv, isSend)

	_, isBidi = bi.(chan int)
	_, isRecv = bi.(<-chan int)
	_, isSend = bi.(chan<- int)
	fmt.Println("bidi value:", isBidi, isRecv, isSend)

	r := ri.(<-chan int)
	s := si.(chan<- int)
	s <- 7
	fmt.Println("asserted:", cap(r), <-r)

	fmt.Println(assertPanic(func() { _ = ri.(chan int) }))
	fmt.Println(assertPanic(func() { _ = bi.(chan<- int) }))

	fmt.Println(kind(c), kind(ri), kind(si), kind(make(chan (<-chan int))), kind(make(chan chan int)), kind(C(c)))
	fmt.Println(either(c), "|", either(ri), "|", either(si))

	ac := make(chan [2]int, 1)
	var ari any = (<-chan [2]int)(ac)
	_, isArr := ari.(chan [2]int)
	fmt.Println("array element:", arrays(ac), arrays(ari), arrays((chan<- [2]int)(ac)), isArr)

	// The element's length and the direction are both part of the type, and either alone refuses.
	_, sameBoth := ari.(<-chan [2]int)
	_, otherLen := ari.(<-chan [3]int)
	fmt.Println("array lengths:", sameBoth, otherLen, arrays(make(chan [3]int)))
	fmt.Println(assertPanic(func() { _ = ari.(chan [2]int) }))
	fmt.Println(assertPanic(func() { _ = ari.(<-chan [3]int) }))

	// The same for a map key's length, and for a chain of two directions. The length below a second channel is not
	// asked here: `make` does not record it (KnownIssues, "Some assertions to a type that holds an array ignore its length").
	var mk any = (<-chan map[[2]int]string)(make(chan map[[2]int]string))
	_, keyBoth := mk.(<-chan map[[2]int]string)
	_, keyDir := mk.(chan map[[2]int]string)
	_, keyLen := mk.(<-chan map[[3]int]string)
	var nest any = make(chan (<-chan [2]int))
	_, nestBoth := nest.(chan (<-chan [2]int))
	_, nestDir := nest.(chan chan [2]int)
	fmt.Println("key and chain:", keyBoth, keyDir, keyLen, nestBoth, nestDir)

	// A DEFINED channel type is its own dynamic type: neither assertion widens across it.
	var di any = C(c)
	_, defToBidi := di.(chan int)
	_, bidiToDef := bi.(C)
	fmt.Println("defined:", defToBidi, bidiToDef)

	// Interface == and map[any] keys see the dynamic type, direction included.
	fmt.Println("==:", ri == bi, ri == si, ri == any((<-chan int)(c)), bi == any(c))
	keys := map[any]int{}
	keys[ri]++
	keys[si]++
	keys[bi]++
	keys[any((<-chan int)(c))]++
	fmt.Println("keys:", len(keys), keys[ri])

	fmt.Println(reflect.TypeOf(r), reflect.TypeOf(s))

	values()
	generic()
}
