// The price of a conversion to uintptr, ns each, for a program that never takes the number of a variable that holds
// a pointer (PW_REF unset) and for one that has taken one before the loops (PW_REF=1). PW_N = conversions a loop
// (default 10,000,000). The last two loops take numbers of pointer variables themselves.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
	"unsafe"
)

type plain struct{ a, b, c int64 }

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

var n = 10_000_000
var sum uintptr

func bench(name string, f func(i int)) {
	t := time.Now()
	for i := 0; i < n; i++ {
		f(i)
	}
	d := time.Since(t)
	fmt.Printf("%-58s %7.1f ns\n", name, float64(d.Nanoseconds())/float64(n))
}

func main() {
	if v, err := strconv.Atoi(os.Getenv("PW_N")); err == nil {
		n = v
	}
	first := &holder{pad: 1}
	if os.Getenv("PW_REF") == "1" {
		sum += uintptr(unsafe.Pointer(&first.up)) & 1
		fmt.Println("a pointer variable's number was taken first")
	} else {
		fmt.Println("no pointer variable's number taken before the loops")
	}
	buf := make([]byte, 64)
	ints := make([]int64, 64)
	p := &plain{1, 2, 3}
	var local int64
	big := make([]byte, 1<<20)
	bench("no conversion (the loop alone)", func(i int) { sum += uintptr(i) & 1 })
	bench("&buf[i%64] of a []byte", func(i int) { sum += uintptr(unsafe.Pointer(&buf[i%64])) & 1 })
	bench("&ints[i%64] of a []int64", func(i int) { sum += uintptr(unsafe.Pointer(&ints[i%64])) & 1 })
	bench("&p.b of a struct of numbers", func(i int) { sum += uintptr(unsafe.Pointer(&p.b)) & 1 })
	bench("&local of an int64", func(i int) { sum += uintptr(unsafe.Pointer(&local)) & 1 })
	bench("&big[i%len] of a 1 MB []byte", func(i int) { sum += uintptr(unsafe.Pointer(&big[i&(1<<20-1)])) & 1 })
	bench("two buffers compared, as an overlap check does", func(i int) {
		if uintptr(unsafe.Pointer(&buf[0])) <= uintptr(unsafe.Pointer(&ints[0])) {
			sum++
		}
	})
	bench("a new 64-byte buffer and its number", func(i int) {
		b := make([]byte, 64)
		sum += uintptr(unsafe.Pointer(&b[0])) & 1
	})
	bench("a new 64-byte buffer alone", func(i int) {
		b := make([]byte, 64)
		sum += uintptr(len(b))
	})
	bench("unsafe.Pointer(&buf[0]) and back to *byte, no number", func(i int) { sum += uintptr(*(*byte)(unsafe.Pointer(&buf[i%64]))) })
	bench("&first.pad, the number field beside a pointer", func(i int) { sum += uintptr(unsafe.Pointer(&first.pad)) & 1 })
	bench("&first.up, one pointer variable again and again", func(i int) { sum += uintptr(unsafe.Pointer(&first.up)) & 1 })
	bench("a new holder and the number of its pointer field", func(i int) {
		h := &holder{pad: int64(i)}
		sum += uintptr(unsafe.Pointer(&h.up)) & 1
	})
	bench("&buf[i%64] of a []byte, after those", func(i int) { sum += uintptr(unsafe.Pointer(&buf[i%64])) & 1 })
	bench("a new 64-byte buffer and its number, after those", func(i int) {
		b := make([]byte, 64)
		sum += uintptr(unsafe.Pointer(&b[0])) & 1
	})
	fmt.Println("done", sum != 0)
}
