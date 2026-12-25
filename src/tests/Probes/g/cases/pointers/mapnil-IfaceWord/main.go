// An interface variable's first word read as *unsafe.Pointer: Go's type word, one number per dynamic type.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type eface struct{ typ, data unsafe.Pointer }

//go:noinline
func first(v any) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&v)) }

//go:noinline
func firstThrough(v any) unsafe.Pointer {
	p := unsafe.Pointer(&v)
	return *(*unsafe.Pointer)(p)
}

//go:noinline
func header(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).typ }

func run(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label+":", "panic:", r)
		}
	}()
	fmt.Println(label+":", f())
}

func main() {
	run("direct same type", func() string { return fmt.Sprint(first(1) == first(2)) })
	run("direct other type", func() string { return fmt.Sprint(first(1) == first("a")) })
	run("direct nil", func() string { return fmt.Sprint(first(nil) == nil) })
	run("direct == header", func() string { return fmt.Sprint(first(1) == header(2)) })
	run("through same type", func() string { return fmt.Sprint(firstThrough(1) == firstThrough(2)) })
	run("through == direct", func() string { return fmt.Sprint(firstThrough(1) == first(2)) })
	run("through nil", func() string { return fmt.Sprint(firstThrough(nil) == nil) })
	run("after GC", func() string {
		a := first(1)
		runtime.GC()
		return fmt.Sprint(a == first(3))
	})
	run("error iface", func() string {
		var e error = fmt.Errorf("x")
		var f error = fmt.Errorf("y")
		return fmt.Sprint(*(*unsafe.Pointer)(unsafe.Pointer(&e)) == *(*unsafe.Pointer)(unsafe.Pointer(&f)))
	})
}
