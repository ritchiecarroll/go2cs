package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type pt struct {
	x, y int32
	in   struct{ a, b uint16 }
	z    [3]int32
}

type nums struct {
	a int32
	b int64
	c [2]uint16
	d float32
}

type rec struct {
	n int32
	s string
	m int64
}

func num[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

func at[T any](n uintptr) *T { return (*T)(unsafe.Pointer(n)) }

func churn() {
	var keep [][]byte
	for i := 0; i < 300; i++ {
		keep = append(keep, make([]byte, 4096))
	}
	runtime.GC()
	runtime.KeepAlive(keep)
}

var (
	table  = [64]uint8{1, 2, 3}
	tables [4][8]int32
	one    int64 = 5
	whole  nums
	many   [3]nums
)

// The number of a package variable is right for as long as the program runs: Go never moves one.
//
//go:noinline
func pkgNumbers() [7]uintptr {
	pt := &table
	return [7]uintptr{num(&table[0]), num(&tables[2][0]), num(&one), num(&whole), num(&whole.d), num(&many[1].b), num(&pt[5])}
}

func pkg() {
	n := pkgNumbers()
	for i := 0; i < 400; i++ {
		b := make([]int64, 4+i%7)
		*at[int64](num(&b[0]) + 8) = int64(i)
		runtime.KeepAlive(b)
	}
	churn()
	churn()
	fmt.Println("package", n == pkgNumbers())
	*at[uint8](n[0] + 3) = 4
	*at[uint8](n[6]) = 6
	*at[int32](n[1] + 8) = 9
	*at[int64](n[2])++
	*at[int32](n[3]) = 1
	*at[float32](n[4]) = 2.5
	*at[int64](n[5]) = 7
	fmt.Println(table[:8], tables[2], one, whole, many)
	fmt.Println(at[uint8](n[0]+3) == &table[3], at[int32](n[1]+8) == &tables[2][2], at[int64](n[2]) == &one, at[float32](n[4]) == &whole.d, at[int64](n[5]) == &many[1].b)
	fmt.Println("end", at[uint8](n[0]+64) == &table[63], at[uint8](n[0]+63) == &table[63], unsafe.Slice(at[uint8](n[0]), 8))
}

// A buffer that holds pointers into itself as numbers, as Windows fills one (GetTokenInformation, GetAdaptersAddresses).
type entry struct {
	name uintptr
	size uint32
	next uintptr
}

var shared []byte

func written() {
	shared = make([]byte, 512) // in the heap: a stack moves when it grows
	buf := shared
	size := unsafe.Sizeof(entry{})
	base := num(&buf[0])
	for i := uintptr(0); i < 3; i++ {
		e := (*entry)(unsafe.Pointer(&buf[i*size]))
		e.name = base + 256 + i*8
		e.size = uint32(copy(buf[256+i*8:], []string{"one", "two", "three"}[i]))
		if i < 2 {
			e.next = base + (i+1)*size
		}
	}
	for e := at[entry](base); e != nil; e = at[entry](e.next) {
		churn()
		fmt.Print(string(unsafe.Slice(at[byte](e.name), e.size)), " ", at[byte](e.name) == &buf[e.name-base], " ")
	}
	fmt.Println("written")
	runtime.KeepAlive(buf)
}

func main() {
	s := make([]int64, 5)
	n := num(&s[0]) + 16
	y := at[int64](n)
	fmt.Println("slice", y == &s[2], num(y) == num(&s[2]), unsafe.Pointer(y) == unsafe.Pointer(&s[2]))
	m := map[*int64]string{&s[2]: "two", &s[4]: "four"}
	fmt.Println("map", m[y], m[at[int64](n+16)])
	um := map[unsafe.Pointer]string{unsafe.Pointer(&s[2]): "two"}
	fmt.Println("umap", um[unsafe.Pointer(n)])
	steps := 0
	for p := num(&s[0]); steps < 10 && at[int64](p) != &s[3]; p += 8 {
		steps++
	}
	fmt.Println("walk", steps)
	*y = 7
	churn()
	*y += 1
	fmt.Println("held", s, *y, y == &s[2])

	var arr [4]pt
	pa := &arr
	b := num(pa)
	sz := unsafe.Sizeof(arr[0])
	fmt.Println("array", at[pt](b+2*sz) == &pa[2], at[int32](b+2*sz+4) == &pa[2].y, at[uint16](b+sz+10) == &pa[1].in.b, at[int32](b+3*sz) == &pa[3].x)
	fmt.Println("inner", at[int32](b+sz+16) == &pa[1].z[1], at[[3]int32](b+sz+12) == &pa[1].z)
	*at[int32](b + 2*sz + 4) = 5
	*at[uint16](b + sz + 10) = 6
	*at[pt](b + 3*sz) = pt{x: 1, y: 2}
	fmt.Println(arr)

	v := &nums{1, 2, [2]uint16{3, 4}, 5}
	k := num(v)
	fmt.Println("struct", at[int64](k+8) == &v.b, at[float32](k+20) == &v.d, at[int32](k) == &v.a, at[nums](k) == v)
	k = num(&v.d) - 12
	fmt.Println("back", at[int64](k) == &v.b, *at[int64](k))
	var x [2]float64
	x[1] = 2.5
	bits := at[uint64](num(&x[0]) + 8)
	fmt.Printf("bits %x\n", *bits)
	*bits = 0x4010000000000000
	fmt.Println(x)

	by := make([]byte, 16)
	w := at[uint32](num(&by[0]) + 4)
	*w = 0x01020304
	churn()
	*w++
	fmt.Println("bytes", by, w == (*uint32)(unsafe.Pointer(&by[4])))

	rs := make([]rec, 3)
	r := num(&rs[0])
	fmt.Println("refs", at[rec](r+unsafe.Sizeof(rs[0])) == &rs[1], at[int64](r+2*unsafe.Sizeof(rs[0])+unsafe.Offsetof(rs[0].m)) == &rs[2].m, at[string](r+8) == &rs[0].s)

	q := reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(num(&s[0])+8))
	q.Elem().SetUint(99)
	fmt.Println("newat", s[1], reflect.NewAt(reflect.TypeOf(int64(0)), unsafe.Pointer(num(&s[0])+8)).Interface().(*int64) == &s[1])

	end := num(&s[4]) + 8
	fmt.Println("end", end-num(&s[0]), at[int64](end) == &s[4], at[int64](end-8) == &s[4])
	var alone int64
	po := &alone
	fmt.Println("one", at[int64](num(po)+8-8) == po, at[int32](num(po)+4) != nil)
	st := struct {
		p uintptr
		k int
	}{num(&s[0]), 3}
	fmt.Println("kept", at[int64](st.p+uintptr(st.k)*8) == &s[3])
	runtime.KeepAlive(s)
	runtime.KeepAlive(v)
	pkg()
	written()
}
