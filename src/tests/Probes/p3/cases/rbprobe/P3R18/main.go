// Review probe: a struct's field by offset, before and after an array's address is taken near it.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type trio struct{ a, b, c int64 }

var keep []*trio
var arrays [][]byte

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

//go:noinline
func wordsAt(n uintptr, l, c int) []int64 {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]int64)(unsafe.Pointer(&h))
}

//go:noinline
func tail(i int64) int64 {
	t := &trio{1, i, 3}
	keep = append(keep, t)
	v := wordsAt(uintptr(unsafe.Pointer(t))+8, 2, 2)
	return v[0] + v[1]
}

func count(n int) string {
	right, wrong, refused := 0, 0, 0
	for i := 0; i < n; i++ {
		func() {
			defer func() {
				if recover() != nil {
					refused++
				}
			}()
			if tail(int64(i)) == int64(i)+3 {
				right++
			} else {
				wrong++
			}
		}()
	}
	return fmt.Sprint("right ", right, " wrong ", wrong, " refused ", refused)
}

func main() {
	show("01 a struct by offset, before any array's address is taken", func() any { return count(200) })
	show("02 the address of 200 small arrays is taken", func() any {
		total := uintptr(0)
		for i := 0; i < 200; i++ {
			b := make([]byte, 64)
			arrays = append(arrays, b)
			total += uintptr(unsafe.Pointer(&b[0])) & 1
		}
		return total
	})
	show("03 a struct by offset, after", func() any { return count(200) })
	show("04 one of them, the text of the refusal", func() any { return tail(7) })
}
