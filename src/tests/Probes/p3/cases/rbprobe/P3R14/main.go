// Review probe: a fresh array at an address whose number was refused before, and a number computed into a value that is no array.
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
func wordsAt(n uintptr, l, c int) []int64 {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]int64)(unsafe.Pointer(&h))
}

//go:noinline
func bytesAt(n uintptr, l, c int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]byte)(unsafe.Pointer(&h))
}

func main() {
	refusedBefore := map[uintptr]bool{}
	show("01 64 numbers, each kept across a collection", func() any {
		var counts [3]int
		for i := 0; i < 64; i++ {
			a := make([]int64, 8)
			a[1] = int64(i)
			n := uintptr(unsafe.Pointer(&a[0])) + 8
			runtime.GC()
			runtime.GC()
			r := try(func() bool { return wordsAt(n, 1, 1)[0] == int64(i) })
			counts[r]++
			if r == 2 {
				refusedBefore[n] = true
			}
			runtime.KeepAlive(a)
		}
		return counts[1]
	})
	show("02 30000 fresh arrays, each used at once", func() any {
		var counts [3]int
		same, sameRefused := 0, 0
		for i := 0; i < 30000; i++ {
			a := make([]int64, 8)
			a[1] = int64(i)
			n := uintptr(unsafe.Pointer(&a[0])) + 8
			r := try(func() bool { return wordsAt(n, 1, 1)[0] == int64(i) })
			counts[r]++
			if refusedBefore[n] {
				same++
				if r == 2 {
					sameRefused++
				}
			}
			runtime.KeepAlive(a)
		}
		return fmt.Sprint("right/wrong/refused ", counts, ", at a number refused before: ", same, ", of those refused: ", sameRefused)
	})
	show("03 a struct by offset, used at once", func() any {
		gtrio = &trio{1, 2, 3}
		v := wordsAt(uintptr(unsafe.Pointer(gtrio))+8, 2, 2)
		return fmt.Sprint(v)
	})
	show("04 an int64 variable, its fourth byte", func() any {
		gword = new(int64)
		*gword = 0x0807060504030201
		v := bytesAt(uintptr(unsafe.Pointer(gword))+3, 4, 5)
		return fmt.Sprint(v)
	})
	show("05 a struct by offset, a collection, then reads and writes through the result", func() any {
		var counts [3]int
		stale, lostWrites := 0, 0
		for i := 0; i < 40; i++ {
			t := &trio{1, 2, 3}
			gtrio = t
			var v []int64
			r := try(func() bool { v = wordsAt(uintptr(unsafe.Pointer(t))+8, 2, 2); return v[0] == 2 })
			counts[r]++
			if r != 0 {
				continue
			}
			churn()
			t.b = int64(100 + i)
			if v[0] != int64(100+i) {
				stale++
			}
			v[1] = int64(1000 + i)
			if t.c != int64(1000+i) {
				lostWrites++
			}
		}
		return fmt.Sprint("built right/wrong/refused ", counts, ", stale reads ", stale, ", writes that did not arrive ", lostWrites)
	})
}
