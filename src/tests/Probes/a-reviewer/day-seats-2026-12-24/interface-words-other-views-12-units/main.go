// Other views over an interface variable, and the [2]uintptr door over other things: each compared with the release.
package main

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

type words [2]uintptr
type wordsAlias = [2]uintptr
type eface struct{ typ, data unsafe.Pointer }
type pair struct{ a, b uintptr }
type holder struct {
	w [2]uintptr
	n int
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC\n", n)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	var i any = (*T)(nil)
	var j any = &T{1}
	return fmt.Sprint((*words)(unsafe.Pointer(&i))[1] == 0, (*words)(unsafe.Pointer(&j))[1] == 0, (*wordsAlias)(unsafe.Pointer(&i))[1] == 0, (*wordsAlias)(unsafe.Pointer(&j))[0] == 0)
}

func u0002() string {
	var i any = (*T)(nil)
	var j any = &T{1}
	return fmt.Sprint((*eface)(unsafe.Pointer(&i)).data == nil, (*eface)(unsafe.Pointer(&j)).data == nil, (*eface)(unsafe.Pointer(&i)).typ == nil)
}

func u0003() string {
	var i any = (*T)(nil)
	var j any = &T{1}
	return fmt.Sprint((*[2]unsafe.Pointer)(unsafe.Pointer(&i))[1] == nil, (*[2]unsafe.Pointer)(unsafe.Pointer(&j))[1] == nil, (*[2]unsafe.Pointer)(unsafe.Pointer(&j))[0] == nil)
}

func u0004() string {
	var i any = (*T)(nil)
	return fmt.Sprint((*[2]uint64)(unsafe.Pointer(&i))[1] == 0)
}

func u0005() string {
	var i any = (*T)(nil)
	return fmt.Sprint((*[2]int)(unsafe.Pointer(&i))[1] == 0)
}

func u0006() string {
	var i any = (*T)(nil)
	b := (*[16]byte)(unsafe.Pointer(&i))
	z := true
	for k := 8; k < 16; k++ {
		z = z && b[k] == 0
	}
	return fmt.Sprint(z)
}

func u0007() string {
	p := pair{3, 4}
	h := holder{w: [2]uintptr{5, 6}, n: 7}
	xs := []uintptr{8, 9, 10}
	var arr [4]uintptr = [4]uintptr{11, 12, 13, 14}
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&p))[0], (*[2]uintptr)(unsafe.Pointer(&p))[1], (*[2]uintptr)(unsafe.Pointer(&h))[1], (*[2]uintptr)(unsafe.Pointer(&h.w))[0],
		(*[2]uintptr)(unsafe.Pointer(&xs[1]))[1], (*[2]uintptr)(unsafe.Pointer(&arr[2]))[0], (*[2]uintptr)(unsafe.Pointer(&arr))[1], (*[2]uintptr)(xs)[1])
}

func u0008() string {
	x := [2]uintptr{1, 2}
	p := (*[2]uintptr)(unsafe.Pointer(&x))
	p[0], p[1] = p[1], p[0]
	(*[2]uintptr)(unsafe.Pointer(&x))[0], (*[2]uintptr)(unsafe.Pointer(&x))[1] = (*[2]uintptr)(unsafe.Pointer(&x))[1]+10, (*[2]uintptr)(unsafe.Pointer(&x))[0]+20
	for k := range (*[2]uintptr)(unsafe.Pointer(&x)) {
		(*[2]uintptr)(unsafe.Pointer(&x))[k] *= 2
	}
	sum := uintptr(0)
	for _, v := range (*[2]uintptr)(unsafe.Pointer(&x)) {
		sum += v
	}
	return fmt.Sprint(x, sum, len((*[2]uintptr)(unsafe.Pointer(&x))), (*[2]uintptr)(unsafe.Pointer(&x))[:1])
}

func u0009() string {
	var x uint64 = 0x0000000200000001
	var f float64 = 1
	n := [2]int64{-1, 5}
	return fmt.Sprint((*[2]uint32)(unsafe.Pointer(&x))[1], (*[1]uintptr)(unsafe.Pointer(&x))[0] == uintptr(x), (*[1]uint64)(unsafe.Pointer(&f))[0], (*[2]uintptr)(unsafe.Pointer(&n))[1], (*[2]uintptr)(unsafe.Pointer(&n))[0] == ^uintptr(0))
}

func u0010() string {
	s := []int{1, 2, 3}
	str := "hello"
	return fmt.Sprint((*[3]uintptr)(unsafe.Pointer(&s))[1], (*[3]uintptr)(unsafe.Pointer(&s))[2], (*[2]uintptr)(unsafe.Pointer(&str))[1], (*[2]int)(unsafe.Pointer(&str))[1])
}

func u0011() string {
	var p unsafe.Pointer
	defer func() { recover() }()
	return fmt.Sprint((*[2]uintptr)(p)[1])
}

func u0012() string {
	var i any = &T{1}
	var e error
	k := 2
	r := ""
	func() {
		defer func() {
			if recover() != nil {
				r += "range-panic "
			}
		}()
		r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[k])
	}()
	return r + fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&e))[0], (*[2]uintptr)(unsafe.Pointer(&e))[1])
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
}
