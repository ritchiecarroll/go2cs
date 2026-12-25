package main

import (
	"fmt"
	"unsafe"
)

type P struct{ X, Y int32 }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC")
		}
	}()
	fmt.Println(n, f())
}

func main() {
	x := uint32(0x01020304)
	f := 1.5
	p := P{1, 2}
	xs := []uint32{1, 2}
	bs := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	try("01", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return b[1] })
	try("02", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return *b })
	try("03", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); c := *b; return c })
	try("04", func() any { return *(*[4]byte)(unsafe.Pointer(&x)) })
	try("05", func() any { b := (*[8]byte)(unsafe.Pointer(&f)); return len(b) })
	try("06", func() any { b := (*[8]byte)(unsafe.Pointer(&f)); s := 0; for _, v := range b { s += int(v) }; return s })
	try("07", func() any { b := (*[8]byte)(unsafe.Pointer(&p)); return b[4] })
	try("08", func() any { b := (*[8]byte)(unsafe.Pointer(&p)); return string(b[:2]) })
	try("09", func() any { b := (*[2]int32)(unsafe.Pointer(&p)); return *b })
	try("10", func() any { b := (*[2]int32)(unsafe.Pointer(&p)); *b = [2]int32{5, 6}; return p })
	try("11", func() any { b := (*[8]byte)(unsafe.Pointer(&xs[0])); c := *b; return c })
	try("12", func() any { b := (*[2]uint32)(unsafe.Pointer(&bs[0])); c := *b; return c })
	try("13", func() any { b := (*[2]uint32)(unsafe.Pointer(&bs[0])); b[1] = 9; return bs })
	try("14", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); c := (*[4]byte)(unsafe.Pointer(&x)); return b == c })
	try("15", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return *b == [4]byte{4, 3, 2, 1} })
	try("16", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return &b[0] == (*byte)(unsafe.Pointer(&x)) })
	try("17", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return fmt.Sprintf("%x", b[:]) })
	try("18", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); return fmt.Sprintf("%x", *b) })
	try("19", func() any { b := (*[4]byte)(unsafe.Pointer(&x)); m := map[[4]byte]int{*b: 1}; return len(m) })
}
