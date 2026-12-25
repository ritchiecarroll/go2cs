package main

import (
	"fmt"
	"unsafe"
)

type P struct{ X, Y int32 }
type Named uint32
type RGBA struct{ R, G, B, A uint8 }

func main() {
	u8 := make([]byte, 16)
	a := unsafe.Slice((*uint32)(unsafe.Pointer(&u8[0])), 4)
	a[0] = 1
	fmt.Println("01 u8->u32", u8[0])
	b := unsafe.Slice((*P)(unsafe.Pointer(&u8[0])), 2)
	b[1].X = 2
	fmt.Println("02 u8->struct", u8[8])
	u32 := make([]uint32, 4)
	c := unsafe.Slice((*byte)(unsafe.Pointer(&u32[0])), 16)
	c[0] = 3
	fmt.Println("03 u32->u8", u32[0])
	u16 := make([]uint16, 4)
	d := unsafe.Slice((*byte)(unsafe.Pointer(&u16[0])), 8)
	copy(d, "\x04")
	fmt.Println("04 u16->u8 copy", u16[0])
	f := make([]float32, 4)
	e := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(f))), 16)
	e[3] = 0x40
	fmt.Println("05 f32->u8 SliceData", f[0])
	ps := make([]P, 2)
	g := unsafe.Slice((*int32)(unsafe.Pointer(&ps[0])), 4)
	g[2] = 6
	fmt.Println("06 struct->i32", ps)
	var arr [4]uint32
	h := unsafe.Slice((*byte)(unsafe.Pointer(&arr[0])), 16)
	h[4] = 7
	fmt.Println("07 array elem->u8", arr)
	i := (*[16]byte)(unsafe.Pointer(&u32[0]))[:]
	i[4] = 8
	fmt.Println("08 (*[16]byte)[:]", u32)
	j := (*[1 << 28]byte)(unsafe.Pointer(&u32[0]))[:16:16]
	j[8] = 9
	fmt.Println("09 big array[:n:n]", u32)
	i32 := make([]int32, 2)
	k := unsafe.Slice((*uint32)(unsafe.Pointer(&i32[0])), 2)
	k[0] = 10
	fmt.Println("10 i32->u32", i32)
	i8 := make([]int8, 2)
	l := unsafe.Slice((*byte)(unsafe.Pointer(&i8[0])), 2)
	l[0] = 11
	fmt.Println("11 i8->u8", i8)
	nm := make([]Named, 2)
	m := unsafe.Slice((*uint32)(unsafe.Pointer(&nm[0])), 2)
	m[0] = 12
	fmt.Println("12 Named->u32", nm)
	u32[1] = 0
	i[4] = 0
	u32[0] = 13
	fmt.Println("13 read after write to source", c[0], i[0])
	u16[0] = 14
	fmt.Println("14 read after write to source", d[0])
	n := unsafe.Slice((*byte)(unsafe.Pointer(&u16[1])), 6)
	n[0] = 15
	fmt.Println("15 offset elem", u16)
	x := uint32(0)
	o := unsafe.Slice((*byte)(unsafe.Pointer(&x)), 4)
	o[1] = 1
	fmt.Println("16 var->u8", x)
	p := P{}
	q := (*[8]byte)(unsafe.Pointer(&p))[:]
	q[0] = 17
	fmt.Println("17 struct var (*[8]byte)[:]", p)
	m2 := [2][2]int32{{1, 2}, {3, 4}}
	r := unsafe.Slice(&m2[0][0], 4)
	r[1] = 18
	fmt.Println("18 nested array", m2, r)
	pb := (*byte)(unsafe.Pointer(&u32[0]))
	*(*byte)(unsafe.Add(unsafe.Pointer(pb), 1)) = 1
	fmt.Println("20 add byte", u32[0])
	c128 := make([]complex64, 1)
	t := unsafe.Slice((*float32)(unsafe.Pointer(&c128[0])), 2)
	t[1] = 21
	fmt.Println("21 c64->f32", c128)
	bs := make([]bool, 2)
	u := unsafe.Slice((*byte)(unsafe.Pointer(&bs[0])), 2)
	u[0] = 1
	fmt.Println("22 bool->u8", bs)
	ip := make([]int, 2)
	w := unsafe.Slice((*byte)(unsafe.Pointer(&ip[0])), 16)
	w[8] = 23
	fmt.Println("23 int->u8", ip)
}
