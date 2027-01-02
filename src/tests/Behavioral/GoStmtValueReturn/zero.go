package main

import (
	"fmt"
	"time"
)

type level int
type ratio float64
type number = int
type failure interface{ Error() string }

const zeroInt = 0
const ZeroTyped int = 0
const none level = 0

func kind(x any) string {
	switch x.(type) {
	case int:
		return "int"
	case rune:
		return "rune"
	case float64:
		return "float64"
	case nil:
		return "nil"
	}
	return "other"
}

// zeroAsAny starts a literal of one parameter, an empty interface, with a constant that is zero. As a void(object) the
// literal also fits golib's goǃ of a WaitCallback with a GoStack, and C# converts a constant zero to any enum: the
// goroutine ran with x nil. The other arguments and the other callees are the controls.
func zeroAsAny() {
	c := make(chan any)
	show := func(label string) {
		x := <-c
		fmt.Printf("%s: %v %T %s %v\n", label, x, x, kind(x), x == nil)
	}

	go func(x any) { c <- x }(0)
	show("literal")
	go func(x any) { c <- x }(-0)
	show("negated")
	go func(x any) { c <- x }(1 - 1)
	show("folded")
	go func(x any) { c <- x }((0))
	show("in parentheses")
	go func(x any) { c <- x }(0.0)
	show("float")
	go func(x any) { c <- x }('\x00')
	show("rune")
	go func(x any) { c <- x }(0i)
	show("complex")
	go func(x any) { c <- x }(0x0)
	show("hexadecimal")

	go func(x any) { c <- x }(int8(0))
	show("int8")
	go func(x any) { c <- x }(int16(0))
	show("int16")
	go func(x any) { c <- x }(int32(0))
	show("int32")
	go func(x any) { c <- x }(int64(0))
	show("int64")
	go func(x any) { c <- x }(uint(0))
	show("uint")
	go func(x any) { c <- x }(uint8(0))
	show("uint8")
	go func(x any) { c <- x }(uint16(0))
	show("uint16")
	go func(x any) { c <- x }(uint32(0))
	show("uint32")
	go func(x any) { c <- x }(uint64(0))
	show("uint64")
	go func(x any) { c <- x }(uintptr(0))
	show("uintptr")
	go func(x any) { c <- x }(float32(0))
	show("float32")
	go func(x any) { c <- x }(complex64(0))
	show("complex64")
	go func(x any) { c <- x }(number(0))
	show("alias")
	go func(x any) { c <- x }(level(0))
	show("defined")
	go func(x any) { c <- x }(ratio(0))
	show("defined float")

	const (
		first = iota
		second
	)
	const local int64 = 0
	const mark = 'a' - 'a'
	go func(x any) { c <- x }(zeroInt)
	show("package constant")
	go func(x any) { c <- x }(ZeroTyped)
	show("typed constant")
	go func(x any) { c <- x }(none)
	show("defined constant")
	go func(x any) { c <- x }(first)
	show("iota")
	go func(x any) { c <- x }(local)
	show("local constant")
	go func(x any) { c <- x }(mark)
	show("rune constant")
	go func(x any) { c <- x }(len(""))
	show("length")
	go func(x any) { c <- x }(len([0]string{}))
	show("length of an array")
	go func(x any) { c <- x }(time.Duration(0))
	show("duration")
	go func(x interface{}) { c <- x }(0)
	show("interface{}")
	for range 2 {
		go func(x any) { c <- x }(0)
		show("loop")
	}

	go func(x any) {}(0)

	// The goroutines above cannot recurse, and go2cs records that: the record did not fit the call (GO2CS0010). One that
	// prints is not recorded, and ran with nil, without a message.
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }(0)
	show("printed int")
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }(0.0)
	show("printed float")
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }('\x00')
	show("printed rune")
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }(uint8(0))
	show("printed uint8")
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }(ZeroTyped)
	show("printed constant")
	go func(x any) { c <- fmt.Sprintf("%v %T", x, x) }(none)
	show("printed defined constant")

	// Right before: no constant, no zero, another parameter, another callee.
	n := 0
	go func(x any) { c <- x }(n)
	show("variable")
	go func(x any) { c <- x }(second)
	show("one")
	go func(x any) { c <- x }(false)
	show("bool")
	go func(x any) { c <- x }("")
	show("string")
	go func(x any) { c <- x }(nil)
	show("nil")
	go func(x any, y int) { c <- x }(0, 0)
	show("two")
	go func(x ...any) { c <- x[0] }(0)
	show("variadic")
	go func(x int) { c <- x }(0)
	show("int parameter")
	go func(x failure) { c <- x == nil }(nil)
	show("interface with a method")
	go func(x any) bool { c <- x; return true }(0)
	show("with a result")
	send := func(x any) { c <- x }
	go send(0)
	show("func value")
	go deliver(c, 0)
	show("function")
	done := make(chan bool)
	go func() {
		defer func(x any) { c <- x }(0)
		done <- true
	}()
	<-done
	show("deferred")
}

func deliver(c chan any, x any) { c <- x }
