// RoundedPointer: unsafe.Pointer((uintptr(p) + 63) &^ 63), the way to an aligned place in a buffer. The result is a pointer into
// the buffer, which keeps the buffer where it is.
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

// churn collects twice with garbage around, so that what nothing holds still moves.
func churn(n int) {
	var keep [][]byte
	for i := 0; i < n; i++ {
		b := make([]byte, 700)
		if i%5 == 0 {
			keep = append(keep, b)
		}
	}
	runtime.GC()
	runtime.GC()
	runtime.KeepAlive(keep)
}

const align = 64
const mask = align - 1

type block struct {
	pad  [3]byte
	data [200]byte
}

type words struct {
	name string
	pair [2]uint32
}

var variableMask, allOnes = uintptr(63), ^uintptr(0)

func at(p unsafe.Pointer) uintptr { return uintptr(p) }

func roundUp(p unsafe.Pointer, n uintptr) unsafe.Pointer {
	return unsafe.Pointer((uintptr(p) + n - 1) &^ (n - 1))
}

// spellings of one rounding, each from the buffer's first byte.
func spellings(buf []byte) []unsafe.Pointer {
	return []unsafe.Pointer{
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + mask) &^ mask),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + variableMask) &^ variableMask),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) & ^uintptr(63)),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) & (allOnes << 6)),
		unsafe.Pointer(((uintptr(unsafe.Pointer(&buf[0]))) + (align - 1)) &^ (align - 1)),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[63]))) &^ 63),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[63])) & ^variableMask),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + (-uintptr(unsafe.Pointer(&buf[0])) & 63)),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + (64-uintptr(unsafe.Pointer(&buf[0]))%64)%64),
		unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.SliceData(buf))) + 63) &^ 63),
		roundUp(unsafe.Pointer(&buf[0]), 64),
		unsafe.Pointer(((uintptr(unsafe.Pointer(&buf[0]))+63)&^63 + 64) &^ 127 &^ 63),
	}
}

var globalBuf = make([]byte, 100)

var globalAt = unsafe.Pointer((uintptr(unsafe.Pointer(&globalBuf[0])) + 15) &^ 15)

type holder struct {
	at unsafe.Pointer
	n  int
}

func rounded(p *byte) bool { return uintptr(unsafe.Pointer(p))&15 == 0 }

func show(name string, p unsafe.Pointer) { fmt.Println(name, uintptr(p)&15 == 0, *(*byte)(p)) }

// places: the form in an initializer, a closure, a condition, a loop, a deferred call, a literal and a generic function.
func places() {
	buf := make([]byte, 200)
	for i := range buf {
		buf[i] = 3
	}
	globalBuf[0], globalBuf[15] = 1, 1
	churn(50)
	*(*byte)(globalAt) = 9
	n := 0
	for _, x := range globalBuf {
		n += int(x)
	}
	fmt.Println("a package variable", n >= 9 && n <= 11)

	f := func(i int) *byte {
		return (*byte)(unsafe.Pointer((uintptr(unsafe.Pointer(&buf[i])) + 15) &^ 15))
	}
	if p := f(1); rounded(p) && unsafe.Pointer(p) == unsafe.Pointer((uintptr(unsafe.Pointer(&buf[1]))+15)&^15) {
		fmt.Println("a closure and a condition", *p)
	}
	steps := 0
	for p := unsafe.Pointer(&buf[0]); unsafe.Pointer(uintptr(p)&^15) != unsafe.Pointer((uintptr(unsafe.Pointer(&buf[64]))+15)&^15); p = unsafe.Add(p, 1) {
		steps++
	}
	fmt.Println("a loop", steps >= 64 && steps < 80)
	defer show("a deferred call", unsafe.Pointer((uintptr(unsafe.Pointer(&buf[2]))+15)&^15))
	h := []holder{{at: unsafe.Pointer((uintptr(unsafe.Pointer(&buf[3])) + 15) &^ 15), n: 1}}
	churn(50)
	show("a literal", h[0].at)
	show("a generic function", roundTo[uint32](unsafe.Pointer(&buf[5]), 16))
	switch unsafe.Pointer((uintptr(unsafe.Pointer(&buf[3])) + 15) &^ 15) {
	case h[0].at:
		fmt.Println("a switch", true)
	}
}

func roundTo[T uint32 | uint64](p unsafe.Pointer, n T) unsafe.Pointer {
	return unsafe.Pointer((uintptr(p) + uintptr(n) - 1) &^ uintptr(n-1))
}

type record struct {
	tag byte
	arr [4]int
	n   int
}

type three struct{ a, b, c int }

type header struct{ first, second uint32 }

// moves: pointers that leave their array and come back, and moves inside a struct, all as in Go. A read outside the array is
// refused by go2cs, which keeps the array apart from its struct (Known issues).
func moves() {
	s := []int32{1, 2, 3, 4}
	end := unsafe.Add(unsafe.Pointer(&s[0]), 16)
	n := 0
	for p := unsafe.Pointer(&s[0]); p != end; p = unsafe.Add(p, 4) {
		n += int(*(*int32)(p))
	}
	far := unsafe.Add(unsafe.Pointer(&s[3]), 400)
	back := (*int32)(unsafe.Add(far, -400))
	fmt.Println("a walk", n, *back, back == &s[3], uintptr(far)-uintptr(end), *(*int64)(unsafe.Add(unsafe.Pointer(&s[0]), 8)))
	c := s[:2]
	fmt.Println("within the capacity", *(*int32)(unsafe.Add(unsafe.Pointer(&c[0]), 12)))
	q := three{1, 2, 3}
	*(*int)(unsafe.Add(unsafe.Pointer(&q.a), 16)) = 30
	fmt.Println("a struct of numbers", q, *(*int)(unsafe.Add(unsafe.Pointer(&q.c), -8)))
	t := &record{n: 9}
	*(*int)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n))) = 10
	m := (*int)(unsafe.Add(unsafe.Pointer(&t.n), 0))
	churn(50)
	*m++
	fmt.Println("from the struct", t.n, m == &t.n, map[*int]int{&t.n: 1}[m])
	b := []byte{0, 0, 0, 0, 1, 0, 0, 0}
	h := (*header)(unsafe.Add(unsafe.Pointer(&b[0]), 4))
	fmt.Println("a short buffer", h.first)
	str := "abcdef"
	fmt.Println("a string", *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(str[1:3])), 3)))
}

func main() {
	a := [4]int{1, 2, 3, 4}
	p := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 9) &^ 7))
	q := (*int)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	fmt.Println("equality", p == q, p == &a[1], q == &a[1], map[*int]int{q: 1}[p], map[*int]int{&a[1]: 1}[p], map[*int]int{p: 1}[&a[1]], map[any]int{p: 1}[&a[1]], *p)

	buf := make([]byte, 400)
	ps := spellings(buf)
	same, held := 0, 0
	for _, s := range ps[:12] {
		if s == ps[0] && uintptr(s)&63 == 0 {
			same++
		}
	}
	churn(200)
	for i, s := range ps {
		*(*byte)(s) = byte(i + 1)
		off := uintptr(s) - uintptr(unsafe.Pointer(&buf[0]))
		if off < 400 && buf[off] == byte(i+1) {
			held++
		}
	}
	fmt.Println("spellings", len(ps), same, held)

	wrong := 0
	for i := 0; i < 200; i++ {
		b := make([]byte, 256+63)
		at := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63)
		off := int(uintptr(at) - uintptr(unsafe.Pointer(&b[0])))
		churn(20)
		w := (*[256]byte)(at)
		for k := range w {
			w[k] = byte(k + i)
		}
		churn(20)
		u := unsafe.Slice((*byte)(at), 256)
		for k := range u {
			if u[k] != byte(k+i) || b[off+k] != byte(k+i) {
				wrong++
				break
			}
		}
		b[off] = 200
		if *(*byte)(at) != 200 {
			wrong++
		}
	}
	fmt.Println("buffers wrong", wrong)

	only := func() unsafe.Pointer {
		b := make([]byte, 200)
		for i := range b {
			b[i] = 7
		}
		return unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63)
	}()
	churn(300)
	sum := 0
	for _, x := range unsafe.Slice((*byte)(only), 100) {
		sum += int(x)
	}
	fmt.Println("the only pointer to its buffer", sum)

	bl := &block{}
	f := unsafe.Pointer((uintptr(unsafe.Pointer(&bl.data[0])) + 15) &^ 15)
	churn(100)
	*(*byte)(f) = 5
	n := 0
	for _, x := range bl.data {
		n += int(x)
	}
	fmt.Println("a field", n)

	arr := [128]byte{}
	g := unsafe.Pointer((uintptr(unsafe.Pointer(&arr)) + 63) &^ 63)
	churn(100)
	*(*byte)(g) = 6
	n = 0
	for _, x := range arr {
		n += int(x)
	}
	fmt.Println("an array variable", n)

	// the atomic byte helpers: the word a byte is in.
	flags := []uint32{0, 0x01020304, 0}
	bp := (*byte)(unsafe.Add(unsafe.Pointer(&flags[1]), 2))
	addr32 := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(bp)) &^ 3))
	shift := (uintptr(unsafe.Pointer(bp)) & 3) * 8
	churn(100)
	atomic.AddUint32(addr32, 1<<shift)
	fmt.Printf("atomic %x %v\n", flags, addr32 == &flags[1])

	str := "a string that is long enough to round into, twice over"
	sp := unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.StringData(str))) + 7) &^ 7)
	churn(50)
	so := uintptr(sp) - uintptr(unsafe.Pointer(unsafe.StringData(str)))
	fmt.Println("a string", *(*byte)(sp) == str[so], so < 8)

	fmt.Println("nil", unsafe.Pointer(uintptr(unsafe.Pointer(nil))&^63) == nil, at(unsafe.Pointer((uintptr(unsafe.Pointer(nil))+100)&^63)))

	ws := &words{name: "w", pair: [2]uint32{1, 2}}
	wp := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws.pair[1])) &^ 3))
	churn(50)
	*wp = 9
	fmt.Println("beside a string", ws.pair, ws.name)
	places()
	moves()
}
