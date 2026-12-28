package main

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"sync"
	"unsafe"
)

type counts []uint
type tally map[string]int
type list struct {
	n  int
	of []int
}
type ulist struct {
	n  uint
	of []uint
}
type span struct{ lo, hi int }
type wide struct{ lo, hi int64 }

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()

	fmt.Print(name, ": ")
	f()
}

var (
	word  = func(key uint16) uintptr { return uintptr(key) * 3 }
	dword = func(key uint32) uintptr { return uintptr(key) * 5 }
	qword = func(key uint64) uintptr { return uintptr(key>>1) + 7 }
	real4 = func(key float32) uintptr { return uintptr(math.Float32bits(key)) }
	real8 = func(key float64) uintptr { return uintptr(math.Float64bits(key) >> 3) }
	pair  = func(key complex64) uintptr { return uintptr(real(key)*10 + imag(key)) }
)

type key interface {
	~int | ~uint | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~complex64
}

type id int64

type table[K key] struct {
	hash func(K) uintptr
}

func newTable[K key]() *table[K] {
	t := &table[K]{}

	switch any(*new(K)).(type) {
	case int16, uint16:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&word))
	case int32, uint32:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&dword))
	case float32:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&real4))
	case float64:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&real8))
	case complex64:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&pair))
	default:
		t.hash = *(*func(K) uintptr)(unsafe.Pointer(&qword))
	}

	return t
}

type half struct {
	lo, hi int32
}

type pair32 struct {
	x uint32
	y int32
}

type name string

type item struct {
	name string
	n    int
}

type other struct {
	text  string
	count int
}

type hashFunc func(uint64) uintptr

type counter struct {
	n int
}

func (c *counter) add(by int) int {
	c.n += by
	return c.n
}

type hooks struct {
	id   int
	call func(uint64) uintptr
}

func keyed() {
	try("int", func() { fmt.Println(newTable[int]().hash(-9), newTable[int]().hash(40)) })
	try("uint", func() { fmt.Println(newTable[uint]().hash(1 << 63)) })
	try("int16", func() { fmt.Println(newTable[int16]().hash(-1)) })
	try("int32", func() { fmt.Println(newTable[int32]().hash(-2)) })
	try("uint64", func() { fmt.Println(newTable[uint64]().hash(12)) })
	try("uintptr", func() { fmt.Println(newTable[uintptr]().hash(14)) })
	try("float32", func() { fmt.Println(newTable[float32]().hash(1.25)) })
	try("float64", func() { fmt.Println(newTable[float64]().hash(-1.25)) })
	try("complex64", func() { fmt.Println(newTable[complex64]().hash(3 + 4i)) })
	try("id", func() { fmt.Println(newTable[id]().hash(20)) })
}

func shapes() {
	try("a struct for a struct", func() {
		f := func(h half) int32 { return h.lo*100 + h.hi }
		g := *(*func(pair32) uint32)(unsafe.Pointer(&f))
		fmt.Println(g(pair32{5, 7}))
	})
	try("results", func() {
		f := func(a int8, b int64) (int32, float64, error) { return int32(a), float64(b) / 2, nil }
		g := *(*func(uint8, uint64) (uint32, float64, error))(unsafe.Pointer(&f))
		x, y, err := g(255, 9)
		fmt.Println(x, y, err)
	})
	try("no parameter", func() {
		n := 0
		f := func() int { n--; return n }
		g := *(*func() uint)(unsafe.Pointer(&f))
		fmt.Println(g(), g(), n)
	})
	try("no result", func() {
		var got []uint32
		f := func(v uint32) { got = append(got, v) }
		g := *(*func(int32))(unsafe.Pointer(&f))
		g(-1)
		g(3)
		fmt.Println(got)
	})
	try("the same type by name", func() {
		f := func(v uint64) uintptr { return uintptr(v) + 1 }
		g := *(*hashFunc)(unsafe.Pointer(&f))
		h := *(*func(uint64) uintptr)(unsafe.Pointer(&g))
		fmt.Println(g(1), h(2))
	})
	try("a string among them", func() {
		f := func(s string, v uint32) string { return fmt.Sprint(s, v) }
		g := *(*func(string, int32) string)(unsafe.Pointer(&f))
		fmt.Println(g("v", -1))
	})
	try("a defined string", func() {
		f := func(n name, all []int) name { return n + name(fmt.Sprint(all)) }
		g := *(*func(string, []int) string)(unsafe.Pointer(&f))
		fmt.Println(g("n", []int{1, 2}))
	})
	try("slices", func() {
		f := func(s []int, grow bool) []int {
			for i := range s {
				s[i] *= 2
			}
			if grow {
				return append(s, 9)
			}
			return s[:1]
		}
		g := *(*func([]uint, bool) counts)(unsafe.Pointer(&f))
		s := make([]uint, 2, 3)
		s[0], s[1] = 1, 2
		r := g(s, true)
		r[0]++
		fmt.Println(s, r, s[:3], len(r), cap(r), g(nil, true), g(s, false))
	})
	try("floats by their bits", func() {
		f := func(s []float64) float64 { return s[0] }
		g := *(*func([]uint64) float64)(unsafe.Pointer(&f))
		fmt.Println(g([]uint64{0x3ff8000000000000}))
	})
	try("structs with a slice", func() {
		f := func(l list) list { l.of[0]++; l.n = -l.n; return l }
		g := *(*func(ulist) ulist)(unsafe.Pointer(&f))
		l := ulist{5, []uint{7}}
		r := g(l)
		fmt.Println(l, int(r.n), r.of)
	})
	try("many results", func() {
		f := func(p span, s string, x float32, b bool) (int8, []int, map[string]int, float64, span, bool, *span) {
			return int8(p.lo), []int{p.hi}, map[string]int{s: 1}, float64(x), p, !b, &p
		}
		g := *(*func(wide, string, float32, bool) (int8, []uint, tally, float64, wide, bool, unsafe.Pointer))(unsafe.Pointer(&f))
		a, b, c, d, e, i, j := g(wide{3, 4}, "s", 1.5, true)
		fmt.Println(a, b, c, d, e, i, *(*span)(j))
	})
	try("pointers", func() {
		f := func(p *item) int { p.n++; return p.n + len(p.name) }
		g := *(*func(unsafe.Pointer) int)(unsafe.Pointer(&f))
		h := *(*func(*other) int)(unsafe.Pointer(&f))
		i, o := item{"abc", 1}, other{"wxyz", 10}
		fmt.Println(g(unsafe.Pointer(&i)), i, h(&o), o)
	})
	try("a pointer for unsafe.Pointer", func() {
		f := func(p unsafe.Pointer) int { return *(*int)(p) }
		g := *(*func(*int) int)(unsafe.Pointer(&f))
		n := 61
		fmt.Println(g(&n))
	})
	try("a method value", func() {
		c := &counter{}
		f := c.add
		g := *(*func(uint) uint)(unsafe.Pointer(&f))
		g(4)
		fmt.Println(g(5), c.n)
	})
	try("nil", func() {
		var f func(uint64) uintptr
		g := *(*func(int) uintptr)(unsafe.Pointer(&f))
		fmt.Println(g == nil)
		g(1)
	})
	try("a panic inside", func() {
		f := func(v uint64) uintptr { panic(fmt.Sprint("in f ", v)) }
		(*(*func(int) uintptr)(unsafe.Pointer(&f)))(8)
	})
}

func variables() {
	try("a pointer kept", func() {
		f := func(v uint64) uintptr { return uintptr(v) }
		p := (*func(int) uintptr)(unsafe.Pointer(&f))
		fmt.Println((*p)(5))
		f = func(v uint64) uintptr { return uintptr(v) * 2 }
		fmt.Println((*p)(5))
		fmt.Println((*(*func(uint64) uintptr)(unsafe.Pointer(p)))(6))
	})
	try("a field", func() {
		h := hooks{1, func(v uint64) uintptr { return uintptr(v) + 30 }}
		g := *(*func(int) uintptr)(unsafe.Pointer(&h.call))
		fmt.Println(g(3))
	})
	try("an element", func() {
		all := []func(uint64) uintptr{nil, qword}
		g := *(*func(id) uintptr)(unsafe.Pointer(&all[1]))
		fmt.Println(g(100))
	})
	try("a store", func() {
		f := func(v uint64) uintptr { return 1 }
		*(*func(int) uintptr)(unsafe.Pointer(&f)) = func(v int) uintptr { return uintptr(v * -2) }
		fmt.Println(f(1<<64 - 4))
	})
	try("a store through a pointer", func() {
		f := func(v uint64) uintptr { return 1 }
		e := unsafe.Pointer(&f)
		*(*func(int) uintptr)(e) = func(v int) uintptr { return uintptr(v * -3) }
		fmt.Println(f(1<<64-4), (*(*func(int) uintptr)(e))(-5))
	})
	try("a store into a field and an element", func() {
		h := hooks{1, nil}
		all := []func(uint64) uintptr{nil, qword}
		*(*func(int) uintptr)(unsafe.Pointer(&h.call)) = func(v int) uintptr { return uintptr(v * -4) }
		*(*func(int) uintptr)(unsafe.Pointer(&all[0])) = func(v int) uintptr { return uintptr(v * -5) }
		fmt.Println(h.id, h.call(1<<64-4), all[0](1<<64-4), all[1](4))
	})
	try("a store of nil", func() {
		f := func(v uint64) uintptr { return 1 }
		p := (*func(int) uintptr)(unsafe.Pointer(&f))
		*p = nil
		fmt.Println(f == nil)
	})
	try("a store kept", func() {
		f := func(v uint64) uintptr { return 1 }
		p := (*func(int) uintptr)(unsafe.Pointer(&f))
		*p = func(v int) uintptr { return uintptr(v + 1) }
		fmt.Println(f(5), (*p)(6))
		f = nil
		fmt.Println(*p == nil)
	})
	try("the caller", func() {
		f := func(v uint64) uintptr {
			_, file, line, ok := runtime.Caller(1)
			return uintptr(line)*10 + uintptr(len(file[len(file)-7:])) + map[bool]uintptr{true: 1}[ok]
		}
		g := *(*func(int) uintptr)(unsafe.Pointer(&f))
		fmt.Println(g(1))
		fmt.Println(runtime.FuncForPC(reflect.ValueOf(g).Pointer()).Name() == runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name())
		fmt.Println(reflect.ValueOf(g).Call([]reflect.Value{reflect.ValueOf(3)})[0].Uint() > 0)
	})
	try("passed on", func() {
		apply := func(f func(int32) uintptr, v int32) uintptr { return f(v) }
		fmt.Println(apply(*(*func(int32) uintptr)(unsafe.Pointer(&dword)), 9))
	})
}

func shared() {
	p := (*func(int) uintptr)(unsafe.Pointer(&qword))
	sums := make([]uintptr, 8)

	var wg sync.WaitGroup

	for g := range sums {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for i := range 1000 {
				sums[g] += (*p)(i) + (*(*func(id) uintptr)(unsafe.Pointer(&qword)))(id(i)) + newTable[int32]().hash(int32(i))
			}
		}()
	}

	wg.Wait()
	fmt.Println(sums)
}

func main() {
	keyed()
	shapes()
	variables()
	shared()
}
