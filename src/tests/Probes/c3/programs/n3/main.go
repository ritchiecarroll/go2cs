package main

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"reflect"
	"strconv"
	"unsafe"
)

type Flags uint8
type Vec struct{ X, Y, Z float32 }
type Packed struct {
	A uint8
	B uint16
	C uint32
	D uint64
}
type Inner struct{ p, q uint16 }
type Outer struct {
	id int32
	in Inner
	v  Vec
}
type Node struct {
	val  int64
	next *Node
}

func b2s(b []byte) string { return *(*string)(unsafe.Pointer(&b)) }
func b2s2(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(&b[0], len(b))
}
func s2b(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }
func f2u(f float32) uint32 { return *(*uint32)(unsafe.Pointer(&f)) }
func u2f(u uint64) float64 { return *(*float64)(unsafe.Pointer(&u)) }
func add[T any](p *T, n int) *T {
	return (*T)(unsafe.Add(unsafe.Pointer(p), uintptr(n)*unsafe.Sizeof(*p)))
}
func isLittle() bool {
	i := uint16(1)
	return *(*byte)(unsafe.Pointer(&i)) == 1
}
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func main() {
	b := []byte("hello")
	s := b2s(b)
	s2 := b2s2(b[1:3])
	b[1] = 'E'
	fmt.Println("01", s, s2, len(s2), b2s2(nil) == "")
	r := s2b("abc")
	fmt.Println("02", r, len(r), len(s2b("")))
	fmt.Println("03", f2u(1.5), u2f(0x3ff8000000000000), isLittle(), math.Float32frombits(f2u(-0.25)))
	xs := []int64{10, 20, 30}
	p := add(&xs[0], 2)
	*p++
	fmt.Println("04", xs, *add(p, -1))
	vs := []Vec{{1, 2, 3}, {4, 5, 6}}
	pv := add(&vs[0], 1)
	pv.Y = 50
	fmt.Println("05", vs, *(*float32)(unsafe.Add(unsafe.Pointer(pv), unsafe.Offsetof(pv.Z))))
	pk := Packed{1, 2, 3, 4}
	base := unsafe.Pointer(&pk)
	fmt.Println("06", unsafe.Sizeof(pk), *(*uint16)(unsafe.Add(base, unsafe.Offsetof(pk.B))), *(*uint32)(unsafe.Add(base, 4)), *(*uint64)(unsafe.Add(base, 8)))
	o := Outer{7, Inner{1, 2}, Vec{1, 2, 3}}
	po := unsafe.Pointer(&o)
	pq := (*uint16)(unsafe.Add(po, unsafe.Offsetof(o.in)+unsafe.Offsetof(o.in.q)))
	*pq = 22
	pz := (*float32)(unsafe.Pointer(uintptr(po) + unsafe.Offsetof(o.v) + unsafe.Offsetof(o.v.Z)))
	*pz = 33
	fmt.Println("07", o, unsafe.Sizeof(o))
	in := (*Inner)(unsafe.Pointer(&o.in))
	in.p = 11
	fmt.Println("08", o.in, in == &o.in, *(*uint32)(unsafe.Pointer(in)))
	n := &Node{1, &Node{2, nil}}
	up := unsafe.Pointer(n)
	fmt.Println("09", (*Node)(up).next.val, (*Node)(up) == n, up != nil, unsafe.Pointer((*Node)(nil)) == nil)
	q := (*Node)(noescape(up))
	fmt.Println("10", q.val, q == n)
	type MyInts []int64
	mi := *(*MyInts)(unsafe.Pointer(&xs))
	mi[0] = 11
	fmt.Println("11", xs, len(mi), reflect.TypeOf(mi).Name())
	fl := *(*[]Flags)(unsafe.Pointer(&b))
	fl[0] = 'J'
	fmt.Println("12", string(b), fl[:2])
	m := map[string]int{b2s([]byte("k")): 1}
	fmt.Println("13", m["k"])
	h := fnv.New32a()
	h.Write(s2b("abc"))
	fmt.Println("14", h.Sum32())
	buf := make([]byte, 16)
	*(*uint32)(unsafe.Pointer(&buf[4])) = 0xdeadbeef
	fmt.Println("15", binary.LittleEndian.Uint32(buf[4:]), buf[4:8])
	binary.LittleEndian.PutUint64(buf[8:], math.Float64bits(2.5))
	fmt.Println("16", *(*float64)(unsafe.Pointer(&buf[8])))
	ph := (*Packed)(unsafe.Pointer(&buf[0]))
	ph.B = 0x0201
	fmt.Println("17", buf[:4], ph.C == 0xdeadbeef, u2f(ph.D))
	vv := *(*Vec)(unsafe.Pointer(&[]float32{7, 8, 9}[0]))
	fmt.Println("18", vv)
	fa := (*[3]float32)(unsafe.Pointer(&vs[1]))
	fa[0] = 40
	fmt.Println("19", vs[1], fa[2], len(fa))
	var ifc any = 5
	fmt.Println("20", unsafe.Sizeof(ifc), unsafe.Sizeof(uintptr(0)), strconv.IntSize)
	w := uint64(0x1122334455667788)
	lo, hi := (*uint32)(unsafe.Pointer(&w)), (*uint32)(unsafe.Add(unsafe.Pointer(&w), 4))
	*lo, *hi = *hi, *lo
	fmt.Printf("21 %x\n", w)
	arr := [4]uint16{1, 2, 3, 4}
	pa := unsafe.Pointer(&arr)
	*(*uint16)(unsafe.Add(pa, 2)) = 20
	fmt.Println("22", arr, *(*uint64)(pa) == 0x0004000300140001)
	dst := make([]byte, 8)
	copy(dst, (*[8]byte)(unsafe.Pointer(&w))[:])
	fmt.Println("23", dst)
	copy((*[8]byte)(unsafe.Pointer(&w))[2:4], []byte{0, 0})
	fmt.Printf("24 %x\n", w)
	c := unsafe.Slice(&xs[0], len(xs))
	c = append(c, 1)
	c[0] = 500
	fmt.Println("25", xs, len(c), cap(unsafe.Slice(&xs[1], 1)))
	func() {
		defer func() { fmt.Println("26", recover()) }()
		k := -1
		_ = unsafe.Slice(&xs[0], k)
	}()
	bl := true
	i := int(*(*byte)(unsafe.Pointer(&bl)))
	fmt.Println("27", i)
	ru := []rune("hé")
	fmt.Println("28", *(*int32)(unsafe.Add(unsafe.Pointer(&ru[0]), 4)))
	var z Outer
	*(*[24]byte)(unsafe.Pointer(&z)) = *(*[24]byte)(unsafe.Pointer(&o))
	fmt.Println("29", z == o)
	fmt.Println("30", uintptr(unsafe.Pointer(&vs[1]))-uintptr(unsafe.Pointer(&vs[0])), uintptr(unsafe.Pointer(&o.v.Z))-uintptr(unsafe.Pointer(&o)))
}
