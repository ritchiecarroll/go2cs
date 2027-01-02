// A struct over part of a slice, `h := (*header)(unsafe.Pointer(&b[0]))`, whose own pointer is read as an array,
// `(*[8]byte)(unsafe.Pointer(h))`: the array is the slice's memory, whatever the slice holds, and it stays so after a collection.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type header struct{ Kind, Size uint32 }

type table struct {
	Kind uint32
	Row  [3]uint32
	Size uint32
}

type packet struct {
	Name string
	Body [32]byte
}

var garbage [][]byte

//go:noinline
func collect() {
	for range 200 {
		garbage = append(garbage, make([]byte, 64))
	}
	garbage = garbage[:0]
	runtime.GC()
}

func number(b []byte) []byte {
	for i := range b {
		b[i] = byte(i + 1)
	}
	return b
}

//go:noinline
func sum(raw *[8]byte) (n int) {
	for _, x := range raw {
		n += int(x)
	}
	return n
}

// body reads and writes the header h, which lies at b[8:], as arrays.
func body(name string, b []byte, h *header) {
	raw := (*[8]byte)(unsafe.Pointer(h))
	fmt.Println(name, raw[0], raw[7], len(raw), *raw, sum(raw))

	raw[0] = 100
	collect()
	raw[7]++
	h.Size &= 0xff00ffff
	copy(raw[1:3], "go")
	fmt.Println(" ", b[7:17], h.Kind, h.Size>>24)

	words := (*[2]uint32)(unsafe.Pointer(h))
	words[1] = 7
	*raw = [8]byte{1, 2, 3, 4, raw[4]}
	fmt.Println(" ", b[7:17], h.Size, words[0])

	again := (*header)(unsafe.Pointer(raw))
	again.Size = 9
	fmt.Println(" ", h.Size, again == h, unsafe.Pointer(raw) == unsafe.Pointer(&b[8]), raw == (*[8]byte)(unsafe.Pointer(words)))
}

// kept gives the array alone: nothing else holds the slice.
//
//go:noinline
func kept() *[20]byte {
	b := number(make([]byte, 40))
	t := (*table)(unsafe.Pointer(&b[4]))
	t.Row[1] = 0
	return (*[20]byte)(unsafe.Pointer(t))
}

// rows reads and writes the table t, which lies at b[4:], and the header h at b[12:] as arrays of arrays.
func rows(b []byte, t *table, h *header) {
	all := (*[5][4]byte)(unsafe.Pointer(t))
	tail := (*[2][4]byte)(unsafe.Pointer(h))
	fmt.Println("rows", *all, *tail)

	all[1][0] = 101
	collect()
	tail[1][3] = 102
	all[4] = [4]byte{103}
	for i := range tail {
		tail[i][1] += 100
	}
	row := &all[2]
	row[2] = 104
	fmt.Println("  ", b[4:24], t.Row[0]&0xff, t.Size, tail[0], *row == all[2], row == &tail[0])
}

func main() {
	b := number(make([]byte, 32))
	body("bytes", b, (*header)(unsafe.Pointer(&b[8])))

	part := number(make([]byte, 64)[16:48])
	body("part of a slice", part, (*header)(unsafe.Pointer(&part[8])))

	words := make([]uint32, 8)
	view := number(unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 32))
	body("words", view, (*header)(unsafe.Pointer(&words[2])))

	var array [32]byte
	number(array[:])
	body("array", array[:], (*header)(unsafe.Pointer(&array[8])))

	p := &packet{Name: "p"}
	number(p.Body[:])
	body("array in a struct", p.Body[:], (*header)(unsafe.Pointer(&p.Body[8])))

	r := number(make([]byte, 40))
	rows(r, (*table)(unsafe.Pointer(&r[4])), (*header)(unsafe.Pointer(&r[12])))

	k := kept()
	collect()
	k[19]++
	collect()
	fmt.Println("kept", *k)

	// The array assigned whole is the same variable.
	h := (*header)(unsafe.Pointer(&array[8]))
	array = [32]byte{8: 50, 15: 60}
	raw := (*[8]byte)(unsafe.Pointer(h))
	raw[1] = 51
	fmt.Println("assigned", *raw, array[8:10], h.Kind)

	// Moved from the header, forward and back.
	next := (*[8]byte)(unsafe.Add(unsafe.Pointer(h), 8))
	before := (*[8]byte)(unsafe.Add(unsafe.Pointer(h), -8))
	next[0], before[7] = 1, 2
	fmt.Println("moved", array[7:17])
}
