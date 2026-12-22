// A program that imports nothing recovers its run-time panics as errors, as every Go program does. In the converted
// program the runtime package holds those error values, and this program never loads it. The program has no way to write
// to standard output, so it checks each value itself and ends with a panic (exit status 2) on the first wrong one.
package main

type list struct{ items []int }

type wide struct {
	n     int
	items []int
}

type runtimeError interface {
	error
	RuntimeError()
}

type stringer interface{ String() string }

func kind(v any) string {
	switch v.(type) {
	case nil:
		return "nil"
	case string:
		return "string"
	case error:
		return "error"
	}

	return "other"
}

func check(want string, f func()) {
	defer func() {
		v := recover()

		if k := kind(v); k != "error" {
			panic("want an error for \"" + want + "\", have a value of kind " + k)
		}

		err, ok := v.(error)

		if !ok || err.Error() != want {
			panic("want \"" + want + "\", have \"" + err.Error() + "\"")
		}

		if r, ok := v.(runtimeError); !ok || r.Error() != want {
			panic("not a runtime error: " + want)
		}

		if _, ok := v.(stringer); ok {
			panic("a runtime error has no String method: " + want)
		}
	}()

	f()
}

// same runs f twice and compares what it panicked with.
func same(f func()) bool {
	get := func() (v any) {
		defer func() { v = recover() }()
		f()
		return nil
	}

	return get() == get()
}

// guarded turns a run-time panic into an error result and lets any other panic pass, a common shape.
func guarded(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(error)

			if !ok {
				panic(r)
			}

			err = e
		}
	}()

	f()
	return nil
}

func main() {
	s := []int{1, 2}
	five, zero, negative := 5, 0, -1
	var number any = 3
	var none any
	var m map[string]int
	var p *list
	var c chan int
	var e error
	var f func()

	check("runtime error: index out of range [5] with length 2", func() { _ = s[five] })
	check("runtime error: index out of range [-1]", func() { _ = s[negative] })
	check("runtime error: slice bounds out of range [5:2]", func() { _ = s[five:] })
	check("runtime error: slice bounds out of range [:5] with capacity 2", func() { _ = s[:five] })
	check("runtime error: cannot convert slice with length 2 to array or pointer to array with length 4", func() { _ = [4]int(s) })
	check("runtime error: integer divide by zero", func() { _ = five / zero })
	check("runtime error: negative shift amount", func() { _ = 1 << negative })
	check("runtime error: invalid memory address or nil pointer dereference", func() { _ = p.items })
	check("runtime error: invalid memory address or nil pointer dereference", func() { f() })
	check("runtime error: invalid memory address or nil pointer dereference", func() { _ = e.Error() })
	check("runtime error: hash of unhashable type []int", func() { map[any]int{1: 1}[s] = 1 })
	check("runtime error: hash of unhashable type main.wide", func() { map[any]int{1: 1}[wide{}] = 1 })
	check("hash of unhashable type: main.wide", func() { _ = map[any]int{}[wide{}] })
	check("runtime error: comparing uncomparable type []int", func() { var x any = s; _ = x == x })
	check("runtime error: makeslice: len out of range", func() { _ = make([]int, negative) })
	check("makechan: size out of range", func() { _ = make(chan int, negative) })
	check("assignment to entry in nil map", func() { m["a"] = 1 })
	check("close of nil channel", func() { close(c) })
	check("close of closed channel", func() { c := make(chan int); close(c); close(c) })
	check("send on closed channel", func() { c := make(chan int, 1); close(c); c <- 1 })
	check("interface conversion: interface {} is int, not string", func() { _ = number.(string) })
	check("interface conversion: interface {} is nil, not string", func() { _ = none.(string) })
	check("interface conversion: int is not main.stringer: missing method String", func() { _ = number.(stringer) })
	check("panic called with nil argument", func() { panic(nil) })

	if err := guarded(func() { _ = s[five] }); err == nil {
		panic("guarded lost the error")
	}

	// Two equal bounds errors are equal, and two failed assertions are not: their values are pointers.
	if !same(func() { _ = s[five] }) || !same(func() { m["a"] = 1 }) || same(func() { _ = number.(string) }) {
		panic("wrong equality of two recovered values")
	}

	defer func() {
		if v := recover(); v != "mine" {
			panic("a string panic is a string")
		}
	}()

	panic("mine")
}
