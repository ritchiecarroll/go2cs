package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

type box[T any] struct{ v T }

func two[T any, U any](a *[25]uint64, t T, u U) uint64 {
	a[1] += 5
	return a[1] + a[24]
}

func (s *state) mix(a *[25]uint64, b *[25]uint64) uint64 {
	a[2] += 7
	b[2] += 9
	return a[2] + b[2]
}

func (b *box[T]) fill(a *[25]uint64) uint64 {
	a[3] += 11
	for i := range a {
		a[i]++
	}
	return a[3]
}

func main() {
	var m [25]uint64
	d := new(state)
	fmt.Println(two[int, string]((*[25]uint64)(unsafe.Pointer(&d.a)), 1, "s"), two[int, string](&m, 1, "s"))
	fmt.Println((*state).mix(d, (*[25]uint64)(unsafe.Pointer(&d.a)), &m), (*state).mix(d, &m, (*[25]uint64)(unsafe.Pointer(&d.a))))
	b := &box[int]{}
	fmt.Println(b.fill((*[25]uint64)(unsafe.Pointer(&d.a))), b.fill(&m))
	bs := &box[string]{}
	fmt.Println(bs.fill((*[25]uint64)(unsafe.Pointer(&d.a))), (*box[string]).fill(bs, &m))
	fmt.Println(d.a[8], d.a[16], d.a[24], m[1], m[2], m[3])
}
