// Review probe: a result that outlives the value its number was computed from, and a live array whose range was let go by the hold.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type trio struct{ a, b, c int64 }

var sink [][]byte
var gtrio *trio
var gword *int64
var junk []*trio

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

//go:noinline
func wordsAt(n uintptr, l, c int) []int64 {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]int64)(unsafe.Pointer(&h))
}

//go:noinline
func bytesAt(n uintptr, l, c int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]byte)(unsafe.Pointer(&h))
}

//go:noinline
func tail(i int) []int64 {
	t := &trio{1, 2, 3}
	gtrio = t
	v := wordsAt(uintptr(unsafe.Pointer(t))+8, 2, 2)
	v[0] = int64(i)
	gtrio = nil
	return v
}

//go:noinline
func wordBytes(i int) []byte {
	w := new(int64)
	gword = w
	*w = 0x0807060504030201
	v := bytesAt(uintptr(unsafe.Pointer(w))+3, 4, 5)
	v[0] = byte(i)
	gword = nil
	return v
}

//go:noinline
func dataOf(b []byte) uintptr { return (*reflect.SliceHeader)(unsafe.Pointer(&b)).Data }

func fill() {
	junk = junk[:0]
	for i := 0; i < 200000; i++ {
		junk = append(junk, &trio{-1, -1, -1})
	}
}

func main() {
	show("01 the tail of a struct, kept after the struct is gone", func() any {
		var views [][]int64
		for i := 0; i < 300; i++ {
			views = append(views, tail(i))
		}
		churn()
		fill()
		churn()
		bad := 0
		for i, v := range views {
			if v[0] != int64(i) || v[1] != 3 {
				bad++
			}
		}
		return fmt.Sprint(bad, " of ", len(views), " changed")
	})
	show("02 bytes of an int64, kept after the variable is gone", func() any {
		var views [][]byte
		for i := 0; i < 300; i++ {
			views = append(views, wordBytes(i))
		}
		churn()
		fill()
		churn()
		bad := 0
		for i, v := range views {
			if v[0] != byte(i) || v[1] != 5 || v[3] != 7 {
				bad++
			}
		}
		return fmt.Sprint(bad, " of ", len(views), " changed")
	})
	show("03 a large array after five other headers were read", func() any {
		big := make([]byte, 200000)
		copy(big, "0123456789abcdefghij")
		total := dataOf(big) & 1
		for i := 0; i < 5; i++ {
			total += dataOf(make([]byte, 64)) & 1
		}
		v := bytesAt(uintptr(unsafe.Pointer(&big[0]))+8, 4, 4)
		return fmt.Sprint(string(v), " ", total)
	})
	show("04 a small array with a live pointer, after five other headers were read", func() any {
		small := []byte(fmt.Sprint("0123456789", "abcdefghij"))
		p := &small[0]
		total := uintptr(unsafe.Pointer(p)) & 1
		total += dataOf(small) & 1
		for i := 0; i < 5; i++ {
			total += dataOf(make([]byte, 64)) & 1
		}
		v := bytesAt(uintptr(unsafe.Pointer(&small[0]))+8, 4, 4)
		runtime.KeepAlive(p)
		return fmt.Sprint(string(v), " ", total)
	})
	show("05 the same large array, the exact number", func() any {
		big := make([]byte, 200000)
		copy(big, "0123456789abcdefghij")
		total := dataOf(big) & 1
		for i := 0; i < 5; i++ {
			total += dataOf(make([]byte, 64)) & 1
		}
		v := bytesAt(uintptr(unsafe.Pointer(&big[8])), 4, 4)
		return fmt.Sprint(string(v), " ", total)
	})
}
