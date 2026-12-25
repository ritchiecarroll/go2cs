package main

import (
	"fmt"
	"unsafe"
)

type Buf [2]int

type rec struct {
	a int32
	b int32
}

func num(p unsafe.Pointer) uintptr { return uintptr(p) }

func main() {
	s := []int{10, 20, 30, 40}
	w := (*[2]int)(s[1:])
	fmt.Println("read", *(*int)(unsafe.Pointer(w)))
	n := uintptr(unsafe.Pointer(w))
	fmt.Println("number", *(*int)(unsafe.Pointer(n)))
	*(*int)(unsafe.Pointer(n)) = 99
	fmt.Println("store", s, *w)
	fmt.Println("same address", unsafe.Pointer(w) == unsafe.Pointer(&s[1]), num(unsafe.Pointer(w))-num(unsafe.Pointer(&s[0])))

	d := []int{1, 2, 3, 4}
	b := (*Buf)(d[2:])
	fmt.Println("defined", *(*int)(unsafe.Pointer(b)), unsafe.Pointer(b) == unsafe.Pointer(&d[2]), &b[1] == &d[3])
	*(*int)(unsafe.Pointer(b)) = 33
	fmt.Println("defined store", d, *b)
	dn := uintptr(unsafe.Pointer(b))
	(*(*Buf)(unsafe.Pointer(dn)))[1] = 44
	fmt.Println("defined number", d)

	e := (*[2]int)(unsafe.Pointer(&s[2]))
	en := uintptr(unsafe.Pointer(e))
	fmt.Println("element source", *(*int)(unsafe.Pointer(en)), en-uintptr(unsafe.Pointer(&s[0])))

	f := []int{10, 20, 30, 40, 50}
	p0 := (*[4]int)(f)
	u := uintptr(unsafe.Pointer(p0))
	p1 := (*[4]int)(f[1:])
	u1 := uintptr(unsafe.Pointer(p1))
	fmt.Println("two windows", (*(*[4]int)(unsafe.Pointer(u)))[0], (*(*[4]int)(unsafe.Pointer(u1)))[0], u1-u)

	bs := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	bw := (*[4]byte)(bs[4:])
	fmt.Println("pun", *(*uint32)(unsafe.Pointer(bw)) == 0x08070605, (*(*[2]uint16)(unsafe.Pointer(bw)))[1] == 0x0807)
	*(*uint32)(unsafe.Pointer(bw)) = 0
	fmt.Println("pun store", bs)
	bv := unsafe.Slice((*byte)(unsafe.Pointer(bw)), 4)
	bv[0] = 9
	fmt.Println("slice view", bs, len(bv))
	last := (*byte)(unsafe.Add(unsafe.Pointer(bw), 3))
	*last = 7
	fmt.Println("add", bs)

	rs := []rec{{1, 2}, {3, 4}, {5, 6}}
	rw := (*[2]rec)(rs[1:])
	fmt.Println("struct", (*rec)(unsafe.Pointer(rw)).b, *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(rw)) + 4)))

	z := []int{1, 2, 3, 4}
	zw := (*[2]int)(z[2:])
	zn := uintptr(unsafe.Pointer(zw))
	*zw = [2]int{7, 8}
	fmt.Println("whole", z, *(*int)(unsafe.Pointer(zn)))
	fmt.Println("control", *(*int)(unsafe.Pointer((*[2]int)(z))), uintptr(unsafe.Pointer((*[2]int)(z))) == uintptr(unsafe.Pointer(&z[0])), zw[0], zw[1])

	str := []string{"a", "b", "c"}
	sw := (*[2]string)(str[1:])
	fmt.Println("string", *(*string)(unsafe.Pointer(sw)))
}
