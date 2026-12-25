// A []PT read through unsafe.Slice as []*int (the reviewer's RD6 "slice view" arm, alone), and the same over []*int
// as a control.
package main

import (
	"fmt"
	"unsafe"
)

type PT *int

func arm(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n, m := 7, 8
	arm("slice view", func() string {
		s := []PT{&n, &m}
		sv := unsafe.Slice((**int)(unsafe.Pointer(&s[0])), 2)
		sv[0] = &m
		return fmt.Sprint(*sv[1], *s[0])
	})
	arm("slice view control", func() string {
		s := []*int{&n, &m}
		sv := unsafe.Slice((**int)(unsafe.Pointer(&s[0])), 2)
		sv[0] = &m
		return fmt.Sprint(*sv[1], *s[0])
	})
}
