package main

import (
	"fmt"
	"math"
	"sync"
	"unsafe"
)

// The hash function out of a map's type, as github.com/dolthub/maphash and github.com/cockroachdb/swiss take it.

type hashFunc func(unsafe.Pointer, uintptr) uintptr

type mapIface struct {
	typ *mapType
	val *mapHeader
}

type mapType struct {
	typ    typeHeader
	key    *typeHeader
	elem   *typeHeader
	bucket *typeHeader
	hasher func(unsafe.Pointer, uintptr) uintptr
	sizes  [2]uint8
}

type mapHeader struct {
	count int
}

type typeHeader struct {
	size       uintptr
	ptrdata    uintptr
	hash       uint32
	tflag      uint8
	align      uint8
	fieldAlign uint8
	kind       uint8
	equal      func(unsafe.Pointer, unsafe.Pointer) bool
	gcdata     *byte
	str        int32
	ptrToThis  int32
}

func hasherOf[K comparable]() hashFunc {
	a := any(make(map[K]struct{}))
	i := (*mapIface)(unsafe.Pointer(&a))

	return i.typ.hasher
}

// The second form: the types embedded and exported, the map nil.
type rtType struct {
	Size_       uintptr
	PtrBytes    uintptr
	Hash        uint32
	TFlag       uint8
	Align_      uint8
	FieldAlign_ uint8
	Kind_       uint8
	Equal       func(unsafe.Pointer, unsafe.Pointer) bool
	GCData      *byte
	Str         int32
	PtrToThis   int32
}

type rtMapType struct {
	rtType
	Key    *rtType
	Elem   *rtType
	Bucket *rtType
	Hasher func(unsafe.Pointer, uintptr) uintptr
}

type rtEface struct {
	typ  *rtMapType
	data unsafe.Pointer
}

func hasherOf2[K comparable]() hashFunc {
	a := any((map[K]struct{})(nil))
	return (*rtEface)(unsafe.Pointer(&a)).typ.Hasher
}

func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()

	fmt.Print(name, ": ")
	f()
}

type point struct {
	x, y int
}

type mixed struct {
	name string
	at   point
	any  any
}

type id string

func same[K comparable](name string, a, b, c K) {
	try(name, func() {
		for _, h := range []hashFunc{hasherOf[K](), hasherOf2[K]()} {
			x, y, z := h(noescape(unsafe.Pointer(&a)), 7), h(unsafe.Pointer(&b), 7), h(unsafe.Pointer(&c), 7)
			fmt.Print(x == y, " ", x == z, " ", x == h(unsafe.Pointer(&a), 8), " ")
		}

		fmt.Println(hasherOf[K]()(unsafe.Pointer(&a), 9) == hasherOf2[K]()(unsafe.Pointer(&b), 9))
	})
}

func main() {
	text := []byte("go")

	same("int", 1, 1, 2)
	same("uint8", uint8(4), 4, 5)
	same("int64", int64(math.MinInt64), math.MinInt64, 0)
	same("string", "go", string(text), "GO")
	same("id", id("go"), id(text), "og")
	same("bool", true, true, false)
	same("float64", 0.0, math.Copysign(0, -1), 1)
	same("NaN", math.NaN(), math.NaN(), 1)
	same("complex128", 1i, 1i, 2i)
	same("struct", point{1, 2}, point{1, 2}, point{2, 1})
	same("array", [3]int{1, 2, 3}, [3]int{1, 2, 3}, [3]int{3, 2, 1})
	same("mixed", mixed{"a", point{1, 2}, 3}, mixed{"a", point{1, 2}, 3}, mixed{"a", point{1, 2}, "3"})
	same[any]("any", 1, 1, "1")
	same[any]("nil", nil, nil, 1)
	same[fmt.Stringer]("an interface", nil, nil, nil)

	p, q := new(int), new(int)
	same("pointer", p, p, q)

	ch := make(chan int)
	same("chan", ch, ch, make(chan int))

	try("a slice in an any", func() {
		var key any = []int{1}
		fmt.Println(hasherOf[any]()(unsafe.Pointer(&key), 1))
	})

	try("an element and a field", func() {
		all := []point{{1, 2}, {3, 4}, {1, 2}}
		h, w := hasherOf[point](), hasherOf[int]()
		fmt.Println(h(unsafe.Pointer(&all[0]), 3) == h(unsafe.Pointer(&all[2]), 3), h(unsafe.Pointer(&all[0]), 3) == h(unsafe.Pointer(&all[1]), 3))
		two := 2
		fmt.Println(w(unsafe.Pointer(&all[0].y), 3) == w(unsafe.Pointer(&two), 3))
	})

	try("spread", func() {
		h := hasherOf[int]()
		var used [64]int

		for i := range 6400 {
			used[h(unsafe.Pointer(&i), 11)%64]++
		}

		least, most := used[0], used[0]

		for _, n := range used {
			least, most = min(least, n), max(most, n)
		}

		fmt.Println(least > 40, most < 200)
	})

	try("the header", func() {
		a := any(map[string]int{"a": 1, "b": 2})
		i := (*mapIface)(unsafe.Pointer(&a))
		fmt.Println(i.typ.typ.size, i.typ.typ.kind&31, i.typ.key.size, i.typ.elem.size, i.typ.key.kind&31, i.typ.typ.equal == nil, i.typ.key == i.typ.key)
	})

	var wg sync.WaitGroup
	sums := make([]bool, 8)

	for g := range sums {
		wg.Go(func() {
			ok := true

			for i := range 2000 {
				a, b := fmt.Sprint(i), fmt.Sprint(i)
				ok = ok && hasherOf[string]()(unsafe.Pointer(&a), 5) == hasherOf2[string]()(unsafe.Pointer(&b), 5)
			}

			sums[g] = ok
		})
	}

	wg.Wait()
	fmt.Println(sums)
}
