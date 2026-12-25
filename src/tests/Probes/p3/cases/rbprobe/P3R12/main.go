// Review probe: the number of an address in C memory, kept across a collection and then given to a header.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"syscall"
	"unsafe"
)

var sink [][]byte

func churn() {
	for i := 0; i < 3000; i++ {
		sink = append(sink[:0], make([]byte, 2048))
	}
	runtime.GC()
	runtime.GC()
}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

//go:noinline
func bytesAt(n uintptr, l, c int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]byte)(unsafe.Pointer(&h))
}

//go:noinline
func textAt(n uintptr, l int) string {
	h := reflect.StringHeader{Data: n, Len: l}
	return *(*string)(unsafe.Pointer(&h))
}

//go:noinline
func numberOf(mem []byte, i int) uintptr { return uintptr(unsafe.Pointer(&mem[i])) }

//go:noinline
func printed(mem []byte, i int) int { return len(fmt.Sprintf("%p", unsafe.Pointer(&mem[i]))) }

//go:noinline
func reflected(mem []byte, i int) uintptr { return reflect.ValueOf(unsafe.Pointer(&mem[i])).Pointer() }

func main() {
	mem, err := syscall.Mmap(-1, 0, 1<<16, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		fmt.Println("mmap:", err)
		return
	}
	for i := 0; i < 4096; i += 16 {
		copy(mem[i:], "C memory bytes..")
	}

	show("01 the number of a C address, used at once", func() any {
		n := numberOf(mem, 320)
		return string(bytesAt(n, 8, 8))
	})
	show("02 the number of a C address, a collection, then a slice header", func() any {
		n := numberOf(mem, 640)
		churn()
		return string(bytesAt(n, 8, 8))
	})
	show("03 the same, a string header", func() any {
		n := numberOf(mem, 960)
		churn()
		return textAt(n, 8)
	})
	show("04 a C address printed with %p, a collection, then its number", func() any {
		printed(mem, 1280)
		churn()
		n := numberOf(mem, 1280)
		churn()
		return string(bytesAt(n, 8, 8))
	})
	show("05 a C address through reflect, a collection, then a header", func() any {
		n := reflected(mem, 1600)
		churn()
		return string(bytesAt(n, 8, 8))
	})
	show("06 the number of the first byte, a collection, then a header", func() any {
		n := numberOf(mem, 0)
		churn()
		v := bytesAt(n, 8, 16)
		v = append(v, '!')
		return string(v) + " " + string(mem[:9])
	})
	show("07 the number, a collection, then plus 8", func() any {
		n := numberOf(mem, 1920)
		churn()
		return string(bytesAt(n+8, 8, 8))
	})
	show("08 the number, a collection, then a pointer", func() any {
		n := numberOf(mem, 2240)
		churn()
		return string(unsafe.Slice((*byte)(unsafe.Pointer(n)), 8))
	})
}
