package main

import (
	"fmt"
	"unsafe"
)

// unsafe.Sizeof, Offsetof and Alignof of a type that depends on a type parameter are not constants: the converted
// program computes them when it runs, and they must be Go's numbers for every type argument.

type pairOf[T any] struct {
	f1 T
	f2 int
}

func (r *pairOf[T]) offset() uintptr { return unsafe.Offsetof(r.f2) }
func (r pairOf[T]) sizes() (uintptr, uintptr) {
	return unsafe.Sizeof(r), unsafe.Alignof(r)
}

type mixed[K comparable, V any] struct {
	a bool
	k K
	b bool
	v V
	c [3]V
	d byte
}

func (m *mixed[K, V]) all() []uintptr {
	return []uintptr{unsafe.Offsetof(m.k), unsafe.Offsetof(m.b), unsafe.Offsetof(m.v), unsafe.Offsetof(m.c), unsafe.Offsetof(m.d), unsafe.Sizeof(*m), unsafe.Alignof(*m)}
}

func field[T any]() uintptr {
	type loc struct {
		p bool
		v T
	}
	var l loc
	return unsafe.Offsetof(l.v)
}

func main() {
	fmt.Println(new(pairOf[int]).offset(), new(pairOf[any]).offset(), new(pairOf[string]).offset(), new(pairOf[int8]).offset(), new(pairOf[[]int]).offset(), new(pairOf[inner]).offset())
	fmt.Println(new(pairOf[struct{}]).offset(), new(pairOf[*int]).offset(), new(pairOf[func()]).offset(), new(pairOf[pairOf[string]]).offset(), new(pairOf[complex128]).offset())
	fmt.Println(pairOf[any]{}.sizes())
	fmt.Println(pairOf[int8]{}.sizes())
	fmt.Println(new(mixed[string, int16]).all())
	fmt.Println(new(mixed[int8, any]).all())
	fmt.Println(new(mixed[byte, byte]).all())
	fmt.Println(field[int32](), field[string](), field[bool]())
}

type celsius int8
type words [2]uint16
type inner struct {
	x celsius
	w words
}

func align[T any](x T) uintptr { return unsafe.Alignof(x) }

func fieldAlign[T any]() []uintptr {
	var s struct {
		one T
		arr [2]T
		in  pairOf[T]
	}
	return []uintptr{unsafe.Alignof(s.one), unsafe.Alignof(s.arr), unsafe.Alignof(s.in), unsafe.Alignof(s)}
}

func init() {
	fmt.Println(align(true), align(int16(0)), align(int32(0)), align(1), align(1.5), align(float32(1)), align(complex64(0)), align(complex128(0)), align("s"), align(uintptr(0)))
	fmt.Println(align(celsius(0)), align(words{}), align(inner{}), align([3]byte{}), align([]byte{}), align(map[int8]int8{}), align((*int8)(nil)), align(func() {}), align(struct{}{}), align[any](nil), align[error](nil), align(make(chan int8)))
	fmt.Println(align([0]int64{}), align([2][3]int16{}), align(struct {
		a [2]bool
		b complex64
	}{}), align([2]inner{}), align(unsafe.Pointer(nil)))
	fmt.Println(fieldAlign[int8](), fieldAlign[int32](), fieldAlign[string](), fieldAlign[inner]())
}
