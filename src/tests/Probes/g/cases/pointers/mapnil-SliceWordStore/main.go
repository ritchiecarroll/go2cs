// A store through the word of a slice variable: Go replaces only the data pointer, len and cap stay.
package main

import (
	"fmt"
	"unsafe"
)

func store(p unsafe.Pointer, v unsafe.Pointer) { *(*unsafe.Pointer)(p) = v }

func run(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label+":", "panic:", r)
		}
	}()
	fmt.Println(label+":", f())
}

func main() {
	run("slice through pointer", func() string {
		sl := []int{1, 2, 3}
		store(unsafe.Pointer(&sl), nil)
		return fmt.Sprint(len(sl), cap(sl), unsafe.SliceData(sl) == nil)
	})
	run("slice direct", func() string {
		sl := []int{1, 2, 3}
		*(*unsafe.Pointer)(unsafe.Pointer(&sl)) = nil
		return fmt.Sprint(len(sl), cap(sl), unsafe.SliceData(sl) == nil)
	})
}
