package main

import (
	"fmt"
	"unsafe"
)

type T struct {
	tag byte
	arr [4]int
	n   int
}

type plain struct{ a, b, c int }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	t := &T{n: 9, arr: [4]int{1, 2, 3, 4}}
	try("up, unsafe.Add", func() {
		p := (*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))
		fmt.Println("up, unsafe.Add", *p)
	})
	try("up, a store", func() {
		*(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.arr[3])) + 8)) = 90
		fmt.Println("up, a store", t.n)
	})
	try("up, rounded", func() {
		fmt.Println("up, rounded", *(*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&t.arr[3])) + 15) &^ 7)))
	})
	try("down, from the field after", func() {
		fmt.Println("down, from the field after", *(*int)(unsafe.Add(unsafe.Pointer(&t.n), -8)))
	})
	try("down, from element 0", func() {
		fmt.Println("down, from element 0", *(*byte)(unsafe.Add(unsafe.Pointer(&t.arr[0]), -8)))
	})
	try("from the first field", func() {
		fmt.Println("from the first field", *(*int)(unsafe.Add(unsafe.Pointer(&t.tag), unsafe.Offsetof(t.n))))
	})
	try("from the struct", func() {
		fmt.Println("from the struct", *(*int)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n))))
	})
	try("a wide view over the end", func() {
		fmt.Println("a wide view over the end", (*[2]int)(unsafe.Pointer(&t.arr[3]))[1])
	})
	s := []int32{1, 2, 3, 4}
	try("a wide element over the end", func() {
		p := (*int64)(unsafe.Add(unsafe.Pointer(&s[0]), 8))
		fmt.Println("inside", *p)
	})
	try("legal", func() {
		end := unsafe.Add(unsafe.Pointer(&s[0]), 16)
		n := 0
		for p := unsafe.Pointer(&s[0]); p != end; p = unsafe.Add(p, 4) {
			n += int(*(*int32)(p))
		}
		back := (*int32)(unsafe.Add(end, -4))
		far := unsafe.Add(unsafe.Pointer(&s[3]), 400)
		fmt.Println("legal", n, *back, back == &s[3], uintptr(far)-uintptr(end), *(*int32)(unsafe.Add(far, -400)))
	})
	c := s[:2]
	try("within the capacity", func() {
		fmt.Println("within the capacity", *(*int32)(unsafe.Add(unsafe.Pointer(&c[0]), 12)))
	})
	q := plain{1, 2, 3}
	try("a struct of numbers", func() {
		*(*int)(unsafe.Add(unsafe.Pointer(&q.a), 16)) = 30
		fmt.Println("a struct of numbers", q, *(*int)(unsafe.Add(unsafe.Pointer(&q.c), -8)))
	})
	str := "abcdef"
	try("a string", func() {
		fmt.Println("a string", *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(str[1:3])), 3)))
	})
}

func init() {
	t := &T{n: 9}
	p := unsafe.Add(unsafe.Pointer(&t.n), 0)
	q := (*int)(p)
	*q = 10
	half := (*int32)(unsafe.Add(unsafe.Pointer(&t.n), 4))
	*half = 1
	fmt.Println("a held field", t.n, q == &t.n, p == unsafe.Pointer(&t.n), map[*int]int{&t.n: 1}[q], map[unsafe.Pointer]int{unsafe.Pointer(&t.n): 1}[p],
		half == (*int32)(unsafe.Add(p, 4)), unsafe.Add(unsafe.Add(p, 100), -100) == p)
}
