package main

// A number whose hold was lost, stored after more than 256 other holds were lost, and stored twice.

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

var others [5][]byte

func shares(b, data []byte) bool {
	if len(b) != len(data) {
		return false
	}
	data[1] = 0x77
	return b[1] == 0x77
}

func store(b *[]byte, d uintptr, n int) (refused bool) {
	defer func() {
		if recover() != nil {
			refused = true
		}
	}()
	bh := (*reflect.SliceHeader)(unsafe.Pointer(b))
	bh.Data = d
	bh.Len = n
	bh.Cap = n
	return false
}

func lose(rounds int) int {
	n := 0
	for r := 0; r < rounds; r++ {
		for j := range others {
			others[j] = make([]byte, 16)
			n += (*reflect.SliceHeader)(unsafe.Pointer(&others[j])).Len
		}
	}
	return n
}

func run(size, rounds int, twice bool) (bad, refused int) {
	for i := 0; i < 40; i++ {
		data := make([]byte, size)
		d := (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
		lose(rounds)
		runtime.GC()
		var b []byte
		r := store(&b, d, len(data))
		if twice {
			runtime.GC()
			var c []byte
			r = store(&c, d, len(data))
			b = c
		}
		if r {
			refused++
		} else if !shares(b, data) {
			bad++
		}
		runtime.KeepAlive(data)
	}
	return
}

func main() {
	for _, size := range []int{24, 200000} {
		for _, rounds := range []int{1, 60, 400} {
			for _, twice := range []bool{false, true} {
				bad, refused := run(size, rounds, twice)
				fmt.Println("size", size, "lost holds between", rounds*5, "stored twice", twice, "bad", bad, "refused", refused)
			}
		}
	}
}
