// Review probe: the number of a C address stored into the header of a slice variable, after the address was printed or reflected.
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
func viewStore(n uintptr) string {
	var s []byte
	h := (*reflect.SliceHeader)(unsafe.Pointer(&s))
	h.Data, h.Len, h.Cap = n, 8, 8
	return string(s)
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
	show("01 a C number stored into a slice's header", func() any { return viewStore(numberOf(mem, 320)) })
	show("02 the same after a collection", func() any {
		n := numberOf(mem, 640)
		churn()
		return viewStore(n)
	})
	show("03 printed with %p, a collection, then stored", func() any {
		printed(mem, 1280)
		churn()
		n := numberOf(mem, 1280)
		churn()
		return viewStore(n)
	})
	show("04 through reflect, a collection, then stored", func() any {
		n := reflected(mem, 1600)
		churn()
		return viewStore(n)
	})
	show("05 printed with %p, a collection, then a pointer", func() any {
		printed(mem, 1920)
		churn()
		n := numberOf(mem, 1920)
		churn()
		return string(unsafe.Slice((*byte)(unsafe.Pointer(n)), 8))
	})
}
