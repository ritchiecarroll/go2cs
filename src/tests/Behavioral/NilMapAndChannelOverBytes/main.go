// A word of zero in memory is a nil map and a nil channel, reached through the address of a field in a struct laid over the memory. A
// store of nil there writes that word alone: with a channel it wrote zeros over the field behind it as well.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type rec struct {
	N uint64
	C chan int
	A uint64
	M map[string]int
	B uint64
	R <-chan string
	D uint32
}

type table map[int]string

type pipe chan []byte

type named struct {
	T table
	P pipe
	E uint64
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

func main() {
	raw := []uint64{11, 0, 12, 0, 13, 0, 14}
	r := (*rec)(unsafe.Pointer(&raw[0]))
	pm, pc, pr := &r.M, &r.C, &r.R

	try("map", func() { fmt.Println(*pm == nil, len(*pm), (*pm)["x"], *pm) })
	try("map entries", func() {
		for range *pm {
			fmt.Print("one ")
		}
		delete(*pm, "x")
		_, ok := (*pm)["x"]
		fmt.Println(ok)
	})
	try("nil map store", func() { (*pm)["x"] = 1 })
	try("channel", func() { fmt.Println(*pc == nil, len(*pc), cap(*pc), *pr == nil, len(*pr)) })
	try("select", func() {
		select {
		case v := <-*pc:
			fmt.Println(v)
		case s := <-*pr:
			fmt.Println(s)
		default:
			fmt.Println("none")
		}
	})
	try("close", func() { close(*pc) })
	try("copies", func() {
		m, c, d := *pm, *pc, *pr
		runtime.GC()
		fmt.Println(m == nil, c == nil, d == nil, len(c), cap(d))
	})
	try("stores", func() { *pm, *pc, *pr = nil, nil, nil; *pc = nil; fmt.Println(raw) })

	words := []uint64{0, 0, 21}
	n := (*named)(unsafe.Pointer(&words[0]))
	pt, pp := &n.T, &n.P
	try("named", func() {
		fmt.Println(*pt == nil, len(*pt), (*pt)[1] == "", *pp == nil, len(*pp))
		*pt, *pp = nil, nil
		fmt.Println(words, n.E)
	})

	var word uintptr
	try("alone", func() {
		m, c := (*map[string]int)(unsafe.Pointer(&word)), (*chan int)(unsafe.Pointer(&word))
		fmt.Println(*m == nil, len(*m), *c == nil, len(*c), word)
	})
}
