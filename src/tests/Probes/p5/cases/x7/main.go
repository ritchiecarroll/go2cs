package main

import (
	"errors"
	"fmt"
	"unsafe"
)

func labeled(n int) (out string) {
	for i := 0; i < n; i++ {
		if err := errors.New("in"); i == 2 {
			out += err.Error()
			goto skip
		}
	}
	if n > 0 {
		err := errors.New("block")
		return out + err.Error()
	}
skip:
	err := errors.New("end")
	return out + err.Error()
}

type value interface{ s() string }
type num int

func (n num) s() string { return fmt.Sprint(int(n)) }

type tuple []value

func (t tuple) s() string { return fmt.Sprint(len(t), cap(t)) }

func pairs(n int) (out []value) {
	array := make(tuple, 2*n)
	for i := 0; i < n; i++ {
		pair := array[:2:2]
		array = array[2:]
		pair[0], pair[1] = num(i), num(i+1)
		out = append(out, pair)
	}
	return
}

type impl unsafe.Pointer

type holder struct{ p impl }

func (h holder) get() (uintptr, *int) {
	if h.p == nil {
		return 0, nil
	}
	return uintptr(h.p) & 1, (*int)(h.p)
}

type word uintptr

func small(n uintptr) impl { return impl(n + 8) }

func main() {
	fmt.Println(uintptr(small(8)), word(small(16)), uintptr(unsafe.Pointer(small(1))), uintptr(impl(word(3))))
	fmt.Println(labeled(0), labeled(1), labeled(5))
	for _, p := range pairs(2) {
		fmt.Println(p.s(), p)
	}
	x := 5
	a, b := holder{impl(&x)}.get()
	fmt.Println(a, *b)
	fmt.Println(holder{}.get())
	fmt.Println(holder{impl(unsafe.Pointer(&x))}.p != nil)
}
