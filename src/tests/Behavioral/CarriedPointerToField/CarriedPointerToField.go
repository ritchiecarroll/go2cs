package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

// A pointer to a number field of a struct that holds a string, kept in an unsafe.Pointer or passed as one, and converted to a
// pointer to another type. Go's pointer stays the field's. The struct is moved by .NET's collector, and the converted pointer
// has to go with it.

type one struct{ V int32 }

type two struct{ A, B int32 }

type words struct{ A, B uint32 }

type longer struct {
	A, B uint32
	C    [4]uint64
}

type record struct {
	name string
	num  int32
	pair two
	rate float64
	tail [3]int32
	lo   uint32
	hi   uint32
}

type outer struct {
	next *outer
	in   record
}

func view[T any](p unsafe.Pointer) *T { return (*T)(p) }

func asWords(p unsafe.Pointer) *words { return (*words)(p) }

func bytesOf(p unsafe.Pointer) *[4]byte { return (*[4]byte)(p) }

func unsignedOf(p unsafe.Pointer) *[3]uint32 { return (*[3]uint32)(p) }

var garbage [][]byte

// Garbage between the structs, and room for them to move.
func churn() {
	for i := 0; i < 3000; i++ {
		garbage = append(garbage, make([]byte, 300+i%900))

		if len(garbage) > 200 {
			garbage = nil
		}
	}

	garbage = nil
	runtime.GC()
	runtime.GC()
}

type kept struct {
	r     *record
	store func(int)
	right func(int) bool
}

// The ways to make the pointer, each over its own struct.
func make1(way int, r *record) (k kept) {
	k.r = r

	switch way {
	case 0: // through a generic function
		q := view[uint32](unsafe.Pointer(&r.num))
		k.store = func(n int) { *q = uint32(n) }
		k.right = func(n int) bool { return r.num == int32(n) && *q == uint32(n) }
	case 1: // through a function
		q := asWords(unsafe.Pointer(&r.pair))
		k.store = func(n int) { q.B = uint32(n) }
		k.right = func(n int) bool { return r.pair.B == int32(n) && unsafe.Pointer(q) == unsafe.Pointer(&r.pair) }
	case 2: // through a variable
		p := unsafe.Pointer(&r.rate)
		q := (*uint64)(p)
		k.store = func(n int) { *q = uint64(n) }
		k.right = func(n int) bool { return *(*uint64)(unsafe.Pointer(&r.rate)) == uint64(n) }
	case 3: // moved by nothing, to a struct that the field begins
		q := (*one)(unsafe.Add(unsafe.Pointer(&r.num), 0))
		k.store = func(n int) { q.V = int32(n) }
		k.right = func(n int) bool { return r.num == int32(n) && q.V == int32(n) }
	case 4: // as an array
		q := bytesOf(unsafe.Pointer(&r.num))
		k.store = func(n int) { q[0], q[1], q[2], q[3] = byte(n), byte(n>>8), 0, 0 }
		k.right = func(n int) bool { return r.num == int32(n) }
	case 5: // an array field as another array
		q := unsignedOf(unsafe.Pointer(&r.tail))
		k.store = func(n int) { q[2] = uint32(n) }
		k.right = func(n int) bool { return r.tail[2] == int32(n) }
	case 6: // longer than the field: two fields as one number
		q := view[uint64](unsafe.Pointer(&r.lo))
		k.store = func(n int) { *q = uint64(n)<<32 | uint64(n) }
		k.right = func(n int) bool { return r.lo == uint32(n) && r.hi == uint32(n) && *q>>32 == uint64(n) }
	case 7: // the pointer out of a map's key
		m := map[unsafe.Pointer]bool{unsafe.Pointer(&r.pair.B): true}
		var q *uint32

		for p := range m {
			q = (*uint32)(p)
		}

		k.store = func(n int) { *q = uint32(n) }
		k.right = func(n int) bool { return r.pair.B == int32(n) }
	case 8: // one field of a struct that is longer
		q := (*longer)(unsafe.Add(unsafe.Pointer(&r.lo), 0))
		k.store = func(n int) { q.B = uint32(n) }
		k.right = func(n int) bool { return r.hi == uint32(n) && q.B == uint32(n) }
	}

	return k
}

var ways = []string{"generic function", "function", "variable", "moved by nothing", "array of bytes", "array", "two fields", "map key", "longer struct"}

func main() {
	for where, name := range []string{"variable", "element", "field of a struct"} {
		for way, text := range ways {
			var all []kept

			for i := 0; i < 60; i++ {
				_ = make([]byte, 200+i%7*40)
				var r *record

				switch where {
				case 0:
					r = &record{name: "r"}
				case 1:
					s := make([]record, 3)
					s[1].name = "s"
					r = &s[1]
				case 2:
					r = &(&outer{in: record{name: "o"}}).in
				}

				all = append(all, make1(way, r))
			}

			churn()
			lost := 0

			for i, k := range all {
				k.store(i + 1)
			}

			churn()

			for i, k := range all {
				if !k.right(i + 1) {
					lost++
				}
			}

			fmt.Println(name+",", text+":", lost, "lost")
		}
	}
}
