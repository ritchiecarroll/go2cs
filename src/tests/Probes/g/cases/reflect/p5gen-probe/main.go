package main

import (
	"fmt"
	"unsafe"
)

type pair struct{ A int }

type P *pair

type P2 P

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	try("1 unsafe.Pointer(nil P)", func() string {
		var np P
		return fmt.Sprint(unsafe.Pointer(np) == nil)
	})
	try("2 uintptr(unsafe.Pointer(nil P))", func() string {
		var np P
		return fmt.Sprint(uintptr(unsafe.Pointer(np)))
	})
	try("3 unsafe.Pointer(nil P2)", func() string {
		var n2 P2
		return fmt.Sprint(unsafe.Pointer(n2) == nil)
	})
	try("4 (*pair)(nil P) == nil", func() string {
		var np P
		return fmt.Sprint((*pair)(np) == nil)
	})
	try("5 deref nil P", func() string {
		var np P
		return fmt.Sprint(np.A)
	})
	try("6 P(unsafe.Pointer(nil))", func() string {
		np := P(unsafe.Pointer(nil))
		return fmt.Sprint(np == nil)
	})
}
