package main

import (
	"fmt"
	"os"
	"unsafe"
)

type D [4]byte
type P struct{ X, Y int32 }

func pass(a [4]byte) byte { a[0]++; return a[0] }

func run(k string) string {
	n := uint64(0x6867666564636261)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&n)), 8)
	a := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	w := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 8)
	i8 := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8)
	m := unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 8)
	switch k {
	case "held ptr":
		p := (*[4]byte)(b)
		p[0] = 'Q'
		return fmt.Sprintf("%s %x", *p, n)
	case "held ptr, offset":
		p := (*[4]byte)(b[4:])
		p[1] = 'Q'
		return fmt.Sprintf("%s %x", p[:], n)
	case "held value":
		c := [4]byte(b)
		c[0] = 'Q'
		return fmt.Sprintf("%s %x", c, n)
	case "held value arg":
		return fmt.Sprint(pass([4]byte(b[2:])), b[2])
	case "held defined":
		p := (*D)(b)
		return fmt.Sprint(len(p), p[3])
	case "held range ptr":
		t := 0
		for _, c := range (*[4]byte)(b) {
			t += int(c)
		}
		return fmt.Sprint(t)
	case "array window ptr":
		p := (*[4]byte)(w[2:])
		p[0] = 9
		return fmt.Sprint(a, *p)
	case "held int8 of array ptr":
		p := (*[4]int8)(i8)
		p[0] = -1
		return fmt.Sprint(a, *p)
	case "my window ptr":
		p := (*[4]int8)(m)
		p[0] = -1
		return fmt.Sprint(a, *p)
	case "held compare":
		return fmt.Sprint([4]byte(b) == [4]byte{'a', 'b', 'c', 'd'})
	case "held to struct bytes":
		p := P{1, 2}
		q := unsafe.Slice((*byte)(unsafe.Pointer(&p)), 8)
		return fmt.Sprint([8]byte(q))
	case "zero length ptr":
		return fmt.Sprint((*[0]byte)(b) != nil, len((*[0]byte)(b)))
	case "one element ptr":
		var x uint32 = 5
		o := unsafe.Slice(&x, 1)
		p := (*[1]uint32)(o)
		p[0]++
		return fmt.Sprint(x, *p)
	}
	return "?"
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic:", r)
		}
	}()
	fmt.Println(run(os.Args[1]))
}
