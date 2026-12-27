// A type parameter compared with nil where its set mixes the kinds that have one, and `case nil:` over a type parameter.
package main

import (
	"fmt"
	"unsafe"
)

type IntPtr *int
type Ints []int
type Dict map[string]int
type Pipe chan int

type Nilable interface {
	~*int | ~[]int | ~map[string]int | ~chan int
}
type Named interface{ Nilable }

func isNil[T ~*int | ~[]int](p T) bool          { return p == nil }
func notNil[T ~*int | ~[]int](p T) bool         { return nil != p }
func anyNil[T Nilable](p T) bool                { return p == nil }
func named[T Named](p T) (bool, bool)           { return (nil) == p, p != (nil) }
func raw[T unsafe.Pointer | *int](p T) bool     { return p == nil }
func chans[T ~chan int | ~<-chan int](p T) bool { return p == nil }
func narrowed[T interface {
	~*int | ~[]int | ~string
	~*int | ~[]int
}](p T) bool {
	return p == nil
}

func zero[T Nilable]() (T, bool) {
	var z T
	var y T = nil
	return y, z == nil && y == nil
}

func orElse[T Nilable](p, other T) T {
	if p == nil {
		return other
	}
	return p
}

func pick[T ~*int | ~[]int](p T) string {
	switch p {
	case nil:
		return "nil"
	}
	return "value"
}

func set[T Nilable](p *T) bool {
	*p = nil
	return *p == nil
}

type holder[T Nilable] struct{ v T }

func (h holder[T]) empty() bool { return h.v == nil }

func both[T, U Nilable](a T, b U) bool { return a == nil && b != nil || a != nil && b == nil }

func main() {
	switches()
	labels()

	x := 1
	var ip IntPtr
	fmt.Println(isNil(&x), isNil[*int](nil), isNil([]int{1}), isNil[[]int](nil), isNil([]int{}), isNil(ip), isNil(IntPtr(&x)), isNil(Ints(nil)), isNil(Ints{}))
	fmt.Println(notNil(&x), notNil[*int](nil), notNil([]int{1}), notNil[[]int](nil), notNil(Ints{}))
	fmt.Println(anyNil(&x), anyNil(map[string]int{}), anyNil[map[string]int](nil), anyNil(Dict(nil)), anyNil(Dict{}), anyNil(make(chan int)), anyNil[chan int](nil), anyNil(Pipe(nil)), anyNil(make(Pipe)))
	fmt.Println(named(&x))
	fmt.Println(named(Dict(nil)))
	fmt.Println(raw(unsafe.Pointer(&x)), raw[unsafe.Pointer](nil), raw(&x), raw[*int](nil))
	fmt.Println(chans(make(<-chan int)), chans[<-chan int](nil), chans(Pipe(nil)))
	fmt.Println(narrowed(&x), narrowed[[]int](nil))
	p, ok := zero[*int]()
	s, ok2 := zero[Ints]()
	m, ok3 := zero[Dict]()
	fmt.Println(p == nil, ok, s == nil, ok2, m == nil, ok3)
	fmt.Println(*orElse(nil, &x), orElse(nil, []int{7}), orElse(Ints{}, Ints{8}), orElse(Dict(nil), Dict{"a": 1}))
	fmt.Println(pick(&x), pick[*int](nil), pick([]int{}))
	q, l, d := &x, []int{1}, Dict{"b": 2}
	fmt.Println(set(&q), set(&l), set(&d), q == nil, l == nil, d == nil)
	fmt.Println(holder[*int]{}.empty(), holder[Ints]{Ints{}}.empty(), holder[Dict]{}.empty(), both(&x, Ints(nil)), both(Dict{}, Pipe(nil)), both[*int, Ints](nil, nil))
}

func sl[S ~[]int](p S) string {
	switch p {
	case nil:
		return "nil"
	}
	return "value"
}
func mp[M ~map[string]int](p M) string {
	switch p {
	case nil:
		return "nil"
	default:
		return "value"
	}
}
func ch[C ~chan int](p C) string {
	switch p {
	case nil:
		return "nil"
	}
	return "value"
}
func mixedSwitch[T ~*int | ~[]int | ~map[string]int](p T) string {
	switch p {
	case nil:
		return "nil"
	}
	return "value"
}
func plain(p []int, q Ints, m map[string]int, f func()) string {
	r := ""
	switch p {
	case nil:
		r += "nil "
	default:
		r += "value "
	}
	switch q {
	case nil:
		r += "nil "
	default:
		r += "value "
	}
	switch m {
	case nil:
		r += "nil "
	default:
		r += "value "
	}
	switch f {
	case nil:
		r += "nil"
	default:
		r += "value"
	}
	return r
}
func tagged[S ~[]int](p S, n int) string {
	switch q := p; q {
	case nil:
		return "nil"
	default:
		return fmt.Sprint("value ", n)
	}
}

func switches() {
	x := 1
	fmt.Println(sl([]int{}), sl([]int(nil)), sl(Ints{}), sl(Ints(nil)), sl([]int{0}))
	fmt.Println(mp(map[string]int{}), mp[map[string]int](nil))
	fmt.Println(ch(make(chan int)), ch[chan int](nil))
	fmt.Println(mixedSwitch([]int{}), mixedSwitch[[]int](nil), mixedSwitch(Ints{}), mixedSwitch(&x), mixedSwitch[*int](nil), mixedSwitch(map[string]int{}), mixedSwitch[map[string]int](nil))
	fmt.Println(plain(nil, nil, nil, nil), plain([]int{}, Ints{}, map[string]int{}, func() {}))
	fmt.Println(tagged([]int{}, 1), tagged[[]int](nil, 2))
}

func several[S ~[]int](p S, a, b int) string {
	switch {
	case p == nil, a == 1:
		return "one"
	}
	return "none"
}

func ptr[P ~*int](p, q P) string {
	switch p {
	case q, nil:
		return "q or nil"
	}
	return "other"
}

func labels() {
	x, y := 1, 2
	fmt.Println(several([]int{}, 0, 0), several([]int{}, 1, 0), ptr(&x, &x), ptr(nil, &x), ptr(&x, &y))
}
