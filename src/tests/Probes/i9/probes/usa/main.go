package main

import (
	"fmt"
	"unsafe"
)

type P struct{ X, Y int32 }
type Q struct{ A, B int32 }

func main() {
	// 1. []byte read as []int8 from &b[0]
	b := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	v := unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b))
	v[0] = -1
	b[1] = 200
	fmt.Println("elem int8:", b[0], v[1], len(v), cap(v))

	// 2. the same through SliceData
	c := []byte{1, 2, 3, 4}
	w := unsafe.Slice((*int8)(unsafe.Pointer(unsafe.SliceData(c))), len(c))
	w[2] = -3
	c[3] = 251
	fmt.Println("slicedata int8:", c[2], w[3])

	// 3. a word view of a byte buffer, another element size
	d := make([]byte, 16)
	u := unsafe.Slice((*uint64)(unsafe.Pointer(&d[0])), 2)
	u[0] = 0x0807060504030201
	d[8] = 9
	fmt.Println("words:", d[0], d[7], u[1])

	// 4. from an interior element, another size
	e := []byte{0, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0}
	f := unsafe.Slice((*uint32)(unsafe.Pointer(&e[4])), 2)
	f[1] = 7
	e[4] = 5
	fmt.Println("interior:", e[8], f[0])

	// 5. control: the array-pointer form
	g := []byte{1, 2, 3, 4}
	h := (*[4]int8)(unsafe.Pointer(&g[0]))[:]
	h[0] = -2
	g[1] = 250
	fmt.Println("arrayptr:", g[0], h[1])

	// 6. structs of one layout
	ps := []P{{1, 2}, {3, 4}}
	qs := unsafe.Slice((*Q)(unsafe.Pointer(&ps[0])), len(ps))
	qs[1].A = 30
	ps[0].Y = 20
	fmt.Println("struct:", ps[1].X, qs[0].B)

	// 7. []int64 read as []uint64 (one size, sign only)
	is := []int64{-1, 2}
	us := unsafe.Slice((*uint64)(unsafe.Pointer(&is[0])), 2)
	us[1] = 1 << 63
	is[0] = 5
	fmt.Println("sign:", is[1], us[0])

	// 8. an array's elements, not a slice's
	var arr [4]uint16
	av := unsafe.Slice((*int16)(unsafe.Pointer(&arr[0])), 4)
	av[2] = -1
	arr[3] = 9
	fmt.Println("array:", arr[2], av[3])
}
