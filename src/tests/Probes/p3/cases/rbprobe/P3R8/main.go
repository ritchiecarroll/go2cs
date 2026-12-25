// Review probe: numbers computed from the address of a Go value, given to a header later, with other arrays and collections between.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type trio struct{ a, b, c int64 }

type rec struct {
	id  int64
	buf [16]byte
}

var sink [][]byte
var others [][]byte
var gtrio *trio
var grec *rec
var garr [32]byte

func churn() {
	for i := 0; i < 3000; i++ {
		sink = append(sink[:0], make([]byte, 2048))
	}
	runtime.GC()
	runtime.GC()
}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

// 0 right, 1 wrong, 2 refused
func try(f func() bool) (r int) {
	defer func() {
		if recover() != nil {
			r = 2
		}
	}()
	if f() {
		return 0
	}
	return 1
}

//go:noinline
func bytesAt(n uintptr, l, c int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]byte)(unsafe.Pointer(&h))
}

//go:noinline
func wordsAt(n uintptr, l, c int) []int64 {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]int64)(unsafe.Pointer(&h))
}

//go:noinline
func textAt(n uintptr, l int) string {
	h := reflect.StringHeader{Data: n, Len: l}
	return *(*string)(unsafe.Pointer(&h))
}

func fresh(text string) []byte { return []byte(fmt.Sprint(text, "")) }

func between(count int) {
	others = others[:0]
	total := uintptr(0)
	for i := 0; i < count; i++ {
		o := make([]byte, 16+i%5)
		others = append(others, o)
		total += uintptr(unsafe.Pointer(&o[0])) & 1
	}
	if total > uintptr(count) {
		fmt.Println("impossible")
	}
}

func main() {
	show("01 one expression", func() any {
		src := fresh("0123456789abcdefghij")
		v := bytesAt(uintptr(unsafe.Pointer(&src[0]))+8, 4, 12)
		return fmt.Sprint(string(v), " ", len(v), " ", cap(v))
	})
	show("02 300 arrays between, the pointer kept", func() any {
		src := fresh("0123456789abcdefghij")
		p := &src[0]
		n := uintptr(unsafe.Pointer(p)) + 8
		between(300)
		v := bytesAt(n, 4, 4)
		runtime.KeepAlive(p)
		return string(v)
	})
	show("03 300 arrays between, the slice kept", func() any {
		src := fresh("0123456789abcdefghij")
		n := uintptr(unsafe.Pointer(&src[0])) + 8
		between(300)
		v := bytesAt(n, 4, 4)
		runtime.KeepAlive(src)
		return string(v)
	})
	show("04 200 arrays between, the slice kept", func() any {
		src := fresh("0123456789abcdefghij")
		n := uintptr(unsafe.Pointer(&src[0])) + 8
		between(200)
		v := bytesAt(n, 4, 4)
		runtime.KeepAlive(src)
		return string(v)
	})
	show("05 a collection between, the slice kept", func() any {
		src := fresh("0123456789abcdefghij")
		n := uintptr(unsafe.Pointer(&src[0])) + 8
		churn()
		v := bytesAt(n, 4, 4)
		runtime.KeepAlive(src)
		return string(v)
	})
	show("06 300 arrays and a collection between, the slice kept", func() any {
		src := fresh("0123456789abcdefghij")
		n := uintptr(unsafe.Pointer(&src[0])) + 8
		between(300)
		churn()
		v := bytesAt(n, 4, 4)
		runtime.KeepAlive(src)
		return string(v)
	})
	show("07 one past the end, empty", func() any {
		src := fresh("0123456789abcdef")
		v := bytesAt(uintptr(unsafe.Pointer(&src[0]))+uintptr(len(src)), 0, 0)
		w := append(v, 'x')
		return fmt.Sprint(len(v), " ", cap(v), " ", v != nil, " ", string(w))
	})
	show("08 the end of a subslice, inside its array", func() any {
		big := fresh("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ..")
		src := big[8:24]
		v := bytesAt(uintptr(unsafe.Pointer(&src[0]))+16, 8, 8)
		return string(v)
	})
	show("09 longer than the slice, inside its array", func() any {
		big := fresh("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ..")
		src := big[:16]
		v := bytesAt(uintptr(unsafe.Pointer(&src[0]))+8, 32, 32)
		return string(v)
	})
	show("10 capacity to the end of the array, append inside it", func() any {
		big := fresh("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ..")
		v := bytesAt(uintptr(unsafe.Pointer(&big[0]))+8, 8, 56)
		v = append(v, '#')
		return fmt.Sprint(string(v), " ", string(big[:20]), " ", cap(v))
	})
	show("11 the middle of an int64, as bytes", func() any {
		words := make([]int64, 8)
		for i := range words {
			words[i] = int64(0x0101010101010101 * (i + 1))
		}
		others = append(others[:0], nil)
		v := bytesAt(uintptr(unsafe.Pointer(&words[0]))+3, 8, 8)
		runtime.KeepAlive(words)
		return fmt.Sprint(v)
	})
	show("12 int64s at the third element", func() any {
		words := make([]int64, 8)
		for i := range words {
			words[i] = int64(i * 11)
		}
		v := wordsAt(uintptr(unsafe.Pointer(&words[0]))+16, 3, 3)
		v[1] = -5
		return fmt.Sprint(v, words)
	})
	show("13 int64s over a byte array at offset 8", func() any {
		raw := make([]byte, 64)
		for i := range raw {
			raw[i] = byte(i)
		}
		v := wordsAt(uintptr(unsafe.Pointer(&raw[0]))+8, 2, 2)
		return fmt.Sprintf("%x %x", v[0], v[1])
	})
	show("14 a struct, its second field by offset", func() any {
		gtrio = &trio{1, 2, 3}
		v := wordsAt(uintptr(unsafe.Pointer(gtrio))+8, 2, 2)
		v[1] = 30
		return fmt.Sprint(v, *gtrio)
	})
	show("15 a struct, the address of its second field", func() any {
		gtrio = &trio{1, 2, 3}
		v := wordsAt(uintptr(unsafe.Pointer(&gtrio.b)), 2, 2)
		return fmt.Sprint(v)
	})
	show("16 an array field of a struct, by offset", func() any {
		grec = &rec{id: 9}
		copy(grec.buf[:], "0123456789abcdef")
		v := bytesAt(uintptr(unsafe.Pointer(grec))+unsafe.Offsetof(grec.buf)+4, 8, 12)
		return string(v)
	})
	show("17 an array field of a struct, the address of an element", func() any {
		grec = &rec{id: 9}
		copy(grec.buf[:], "0123456789abcdef")
		v := bytesAt(uintptr(unsafe.Pointer(&grec.buf[2]))+2, 8, 12)
		return string(v)
	})
	show("18 an array variable", func() any {
		copy(garr[:], "0123456789abcdefghijklmnopqrstuv")
		v := bytesAt(uintptr(unsafe.Pointer(&garr))+5, 4, 27)
		w := bytesAt(uintptr(unsafe.Pointer(&garr[0]))+10, 4, 22)
		return string(v) + " " + string(w)
	})
	show("19 the bytes of a string", func() any {
		s := fmt.Sprint("hello, ", "header world")
		return textAt(uintptr(unsafe.Pointer(unsafe.StringData(s)))+7, 6)
	})
	show("20 600 arrays, each used at once and a third of them again later", func() any {
		var kept [][]int64
		var numbers []uintptr
		var wants []int64
		var now, later [3]int
		for i := 0; i < 600; i++ {
			a := make([]int64, 8)
			for k := range a {
				a[k] = int64(i*10 + k)
			}
			n := uintptr(unsafe.Pointer(&a[0])) + 8*uintptr(i%7)
			r := try(func() bool { return wordsAt(n, 1, 1)[0] == int64(i*10+i%7) })
			now[r]++
			if i%3 == 0 {
				kept, numbers, wants = append(kept, a), append(numbers, n), append(wants, int64(i*10+i%7))
			}
			if i%50 == 49 {
				churn()
			}
		}
		churn()
		for i := range kept {
			r := try(func() bool { return wordsAt(numbers[i], 1, 1)[0] == wants[i] })
			later[r]++
		}
		return fmt.Sprint("at once right/wrong/refused ", now, " later ", later, " ", len(kept))
	})
	show("21 a write through a number after 300 arrays and a collection", func() any {
		src := make([]int64, 64)
		v := wordsAt(uintptr(unsafe.Pointer(&src[0]))+8, 8, 8)
		between(300)
		churn()
		for i := range v {
			v[i] = int64(i + 1)
		}
		churn()
		return fmt.Sprint(src[:10], v)
	})
}
