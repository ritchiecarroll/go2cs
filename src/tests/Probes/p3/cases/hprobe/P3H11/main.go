package main

// What the receiving slice is after the hold on its number was lost: does it still share bytes with the source.

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

func sh(p *[]byte) *reflect.SliceHeader { return (*reflect.SliceHeader)(unsafe.Pointer(p)) }

var others [4][]byte
var junk [][]byte

func main() {
	for j := range others {
		others[j] = make([]byte, 8)
	}

	atOnce, later, lost := 0, 0, 0

	for i := 0; i < 200; i++ {
		data := make([]byte, 24+i%8)
		var b []byte
		d := sh(&data).Data
		n := 0
		for j := range others {
			n += sh(&others[j]).Len
		}
		runtime.GC()
		bh := sh(&b)
		bh.Data = d
		bh.Len = len(data)
		bh.Cap = len(data)

		if len(b) != len(data) {
			lost++
			continue
		}

		data[1] = 0x77
		if b[1] != 0x77 {
			atOnce++
		}

		junk = junk[:0]
		for k := 0; k < 64; k++ {
			junk = append(junk, make([]byte, 1024))
		}
		runtime.GC()
		runtime.GC()

		data[2] = 0x66
		if b[2] != 0x66 {
			later++
		}
	}

	fmt.Println("rounds whose length was not stored:", lost)
	fmt.Println("rounds where a byte written through the source is not read through the receiver, at once:", atOnce)
	fmt.Println("the same after two more collections:", later)
}
