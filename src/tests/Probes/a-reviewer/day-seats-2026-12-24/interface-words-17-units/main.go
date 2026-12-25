// The two words of an interface variable read as numbers, and the same door over other things.
package main

import (
	"errors"
	"fmt"
	"unsafe"
)

type T struct{ n int }

func (t *T) Error() string  { return "T" }
func (t *T) String() string { return "T" }

type V struct{ n int }

func (v V) String() string { return "V" }

type empty struct{}

// zerolog's test, as it is written there.
func isNilValue(i interface{}) bool {
	return (*[2]uintptr)(unsafe.Pointer(&i))[1] == 0
}

func words(i any) string {
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[0] == 0, (*[2]uintptr)(unsafe.Pointer(&i))[1] == 0)
}

func errWords(e error) string {
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&e))[0] == 0, (*[2]uintptr)(unsafe.Pointer(&e))[1] == 0)
}

func strWords(s fmt.Stringer) string {
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&s))[0] == 0, (*[2]uintptr)(unsafe.Pointer(&s))[1] == 0)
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
	var i any
	var np *T
	x := 5
	return fmt.Sprint(words(i), words(np), words(&T{1}), words(0), words(5), words(""), words("x"), words(empty{}), words(T{}), words(V{2}), words(&x), words(true), words(1.5))
}

func u0002() string {
	var ns []int
	var nm map[string]int
	var nc chan int
	var nf func()
	var nu unsafe.Pointer
	x := 1
	return fmt.Sprint(words(ns), words([]int{}), words([]int{1}), "|", words(nm), words(map[string]int{}), "|", words(nc), words(make(chan int)), "|", words(nf), words(func() {}), "|", words(nu), words(unsafe.Pointer(&x)), "|", words(uintptr(0)), words([0]int{}), words([2]int{}))
}

func u0003() string {
	var np *T
	var e error
	var e2 error = np
	var e3 error = &T{1}
	var s fmt.Stringer
	var s2 fmt.Stringer = np
	var s3 fmt.Stringer = V{1}
	var s4 fmt.Stringer = (*V)(nil)
	return fmt.Sprint(errWords(e), errWords(e2), errWords(e3), errWords(errors.New("x")), "|", strWords(s), strWords(s2), strWords(s3), strWords(s4), "|", words(e), words(e2), words(e3), words(s2))
}

func u0004() string {
	var np *T
	var nm map[int]int
	var nf func()
	var e error = np
	return fmt.Sprint(isNilValue(nil), isNilValue(np), isNilValue(&T{}), isNilValue(e), isNilValue(error(nil)), isNilValue(0), isNilValue(""), isNilValue(empty{}), isNilValue(nm), isNilValue(nf), isNilValue([]int(nil)), isNilValue(fmt.Stringer((*V)(nil))), isNilValue(V{}))
}

func u0005() string {
	var i any
	r := fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[1] == 0)
	t := &T{1}
	i = t
	r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[1] == 0)
	i = (*T)(nil)
	r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[1] == 0, (*[2]uintptr)(unsafe.Pointer(&i))[0] == 0)
	i = 3
	r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[1] == 0)
	i = nil
	r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[1] == 0, (*[2]uintptr)(unsafe.Pointer(&i))[0] == 0)
	return r
}

func u0006() string {
	p, q := &T{1}, &T{2}
	var a, b, c any = p, p, q
	var d any = V{1}
	wa := *(*[2]uintptr)(unsafe.Pointer(&a))
	wb := *(*[2]uintptr)(unsafe.Pointer(&b))
	wc := *(*[2]uintptr)(unsafe.Pointer(&c))
	wd := *(*[2]uintptr)(unsafe.Pointer(&d))
	again := *(*[2]uintptr)(unsafe.Pointer(&a))
	return fmt.Sprint(wa == wb, wa[0] == wc[0], wa[1] == wc[1], wa[0] == wd[0], wa == again, wa[0] != 0, wa[1] != 0, len(wa))
}

func u0007() string {
	p := &T{1}
	var a any = p
	var e error = p
	wa := (*[2]uintptr)(unsafe.Pointer(&a))[1]
	we := (*[2]uintptr)(unsafe.Pointer(&e))[1]
	return fmt.Sprint(wa == we, wa == uintptr(unsafe.Pointer(p)), (*[2]uintptr)(unsafe.Pointer(&a))[0] == (*[2]uintptr)(unsafe.Pointer(&e))[0])
}

func u0008() string {
	a := any(5)
	b := a
	c := any(5)
	_ = c
	wa := (*[2]uintptr)(unsafe.Pointer(&a))[1]
	wb := (*[2]uintptr)(unsafe.Pointer(&b))[1]
	wa2 := (*[2]uintptr)(unsafe.Pointer(&a))[1]
	s := any("text")
	ws := (*[2]uintptr)(unsafe.Pointer(&s))[1]
	return fmt.Sprint(wa == wb, wa == wa2, wa != 0, ws != 0, (*[2]uintptr)(unsafe.Pointer(&a))[0] == (*[2]uintptr)(unsafe.Pointer(&c))[0], (*[2]uintptr)(unsafe.Pointer(&a))[0] == (*[2]uintptr)(unsafe.Pointer(&s))[0])
}

func u0009() string {
	var i any = (*T)(nil)
	r := ""
	for k := 0; k < 2; k++ {
		r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[k] == 0)
	}
	k := 1
	return r + fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&i))[k] == 0, (*[2]uintptr)(unsafe.Pointer(&i))[k-1] != 0)
}

func u0010() string {
	var i any = (*T)(nil)
	var j any = &T{}
	pw := (*[2]uintptr)(unsafe.Pointer(&i))
	pj := (*[2]uintptr)(unsafe.Pointer(&j))
	return fmt.Sprint(pw[1] == 0, pw[0] == 0, pj[1] == 0)
}

func u0011() string {
	st := struct {
		i any
		n int
	}{nil, 1}
	r := fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&st.i))[1] == 0)
	st.i = &T{}
	r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&st.i))[1] == 0)
	ifs := []any{nil, (*T)(nil), 7}
	for k := range ifs {
		r += fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&ifs[k]))[0] == 0, (*[2]uintptr)(unsafe.Pointer(&ifs[k]))[1] == 0)
	}
	return r
}

func u0012() string {
	x := [2]uintptr{7, 9}
	y := struct{ a, b uintptr }{3, 4}
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&x))[0], (*[2]uintptr)(unsafe.Pointer(&x))[1], (*[2]uintptr)(unsafe.Pointer(&y))[1], *(*[2]uintptr)(unsafe.Pointer(&x)))
}

func u0013() string {
	x := [2]uintptr{7, 9}
	(*[2]uintptr)(unsafe.Pointer(&x))[1] = 11
	(*[2]uintptr)(unsafe.Pointer(&x))[0]++
	(*[2]uintptr)(unsafe.Pointer(&x))[0] += 2
	p := &(*[2]uintptr)(unsafe.Pointer(&x))[1]
	*p += 1
	return fmt.Sprint(x)
}

func u0014() string {
	s := "hello"
	return fmt.Sprint((*[2]uintptr)(unsafe.Pointer(&s))[1])
}

func u0015() string {
	var i any = (*T)(nil)
	return fmt.Sprint((*[2]unsafe.Pointer)(unsafe.Pointer(&i))[1] == nil, (*[2]unsafe.Pointer)(unsafe.Pointer(&i))[0] == nil)
}

func u0016() string {
	var i any = &T{1}
	(*[2]uintptr)(unsafe.Pointer(&i))[1] = 0
	return fmt.Sprint(i == nil, (*[2]uintptr)(unsafe.Pointer(&i))[1] == 0)
}

func u0017() string {
	var i any
	var e error
	var z [2]uintptr
	return fmt.Sprint(*(*[2]uintptr)(unsafe.Pointer(&i)) == z, *(*[2]uintptr)(unsafe.Pointer(&e)) == z, *(*[2]uintptr)(unsafe.Pointer(&i)))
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
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
}
