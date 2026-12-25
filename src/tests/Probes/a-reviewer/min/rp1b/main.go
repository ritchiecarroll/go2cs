package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type T struct {
	tag byte
	arr [4]int
	n   int
}

const align = 8

func keys(xs ...any) int {
	m := map[any]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return len(m)
}

func found(k, q any) bool {
	var sm sync.Map
	sm.Store(k, 1)
	_, ok := sm.Load(q)
	return ok
}

func main() {
	a := [4]int{1, 2, 3, 4}
	// round up to the next element
	p := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 9) &^ 7))
	q := (*int)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	fmt.Println("up", p == q, p == &a[1], map[*int]int{q: 1}[p], map[*int]int{&a[1]: 2}[p], keys(p, q, &a[1]), found(p, &a[1]), found(q, p), *p)
	*p = 20
	fmt.Println("up write", a, *q)
	// the other spellings of the same rounding
	p2 := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 15) & ^uintptr(7)))
	p3 := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 2*align - 1) &^ (align - 1)))
	fmt.Println("spellings", p2 == &a[1], p3 == &a[1], keys(p2, p3, &a[1]), *p2, *p3)
	// rounding an aligned pointer gives the same pointer; rounding down goes back
	same := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[2])) + 7) &^ 7))
	down := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[2])) - 1) &^ 7))
	down2 := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[3])) + 4) &^ 7))
	fmt.Println("same and down", same == &a[2], down == &a[1], down2 == &a[3], keys(same, &a[2]), keys(down, &a[1], p), found(down, p), *same, *down, *down2)
	*down = 21
	*same = 30
	fmt.Println("writes", a)
	// through the array pointer and through unsafe.Pointer comparisons
	pa := (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[1])) + 9) &^ 7))
	fmt.Println("array view", pa == (*[2]int)(a[2:]), keys(pa, (*[2]int)(a[2:])), pa[:], unsafe.Pointer(pa) == unsafe.Pointer(&a[2]))
	pa[:][1] = 40
	// inside a struct
	t := &T{arr: [4]int{1, 2, 3, 4}, n: 9}
	e := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&t.arr[0])) + 12) &^ 7))
	n := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&t.arr[3])) + 9) &^ 7))
	fmt.Println("struct", e == &t.arr[1], n == &t.n, keys(e, &t.arr[1]), keys(n, &t.n), found(e, &t.arr[1]), *e, *n)
	*e, *n = 22, 90
	fmt.Println("struct writes", a, *t)
	// a slice's elements
	s := []int{5, 6, 7, 8}
	se := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&s[1])) + 11) &^ 7))
	fmt.Println("slice", se == &s[2], keys(se, &s[2]), map[*int]string{&s[2]: "found"}[se], *se)
	*se = 70
	s = append(s, 9)
	fmt.Println("slice after append", s[2], *se)
	// an aligned place in a byte buffer: the offset depends on the address, the properties do not
	buf := make([]byte, 64+63)
	at := unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)
	*(*byte)(at) = 0xAB
	*(*byte)(unsafe.Add(at, 63)) = 0xCD
	first, last, count := -1, -1, 0
	for i, b := range buf {
		if b != 0 {
			count++
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	fmt.Println("aligned buffer", count, last-first, first >= 0 && first < 64, uintptr(at)%64 == 0, buf[first] == 0xAB, buf[last] == 0xCD, (*byte)(at) == &buf[first])
	big := make([]byte, 1<<16)
	for i := 0; i < 50; i++ {
		_ = make([]byte, 1<<12)
	}
	_ = big
	fmt.Println("aligned buffer later", *(*byte)(at), buf[first], (*byte)(at) == &buf[first], keys((*byte)(at), &buf[first]))
}
