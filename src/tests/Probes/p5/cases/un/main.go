package main

import (
	"fmt"
	"unsafe"
)

type P unsafe.Pointer
type PS []unsafe.Pointer

func main() {
	n := 1
	s := []unsafe.Pointer{unsafe.Pointer(&n)}
	c := append([]unsafe.Pointer(nil), s...)
	d := []unsafe.Pointer(nil)
	e := []*int(nil)
	f := PS(nil)
	g := []P(nil)
	h := map[string]unsafe.Pointer(nil)
	i := (chan unsafe.Pointer)(nil)
	j := (func(unsafe.Pointer))(nil)
	k := [][]unsafe.Pointer(nil)
	l := (*unsafe.Pointer)(nil)
	m := []unsafe.Pointer((nil))
	o := []uintptr(nil)
	fmt.Println(len(c), d == nil, e == nil, f == nil, g == nil, h == nil, i == nil, j == nil, k == nil, l == nil, m == nil, o == nil)
	c = append(c, nil)
	c = append(c, unsafe.Pointer(nil))
	fmt.Println(len(c))
}
