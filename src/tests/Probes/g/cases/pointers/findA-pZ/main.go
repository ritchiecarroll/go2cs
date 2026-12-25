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

func main() {
	a := [4]int{1, 2, 3, 4}
	p := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 9) &^ 7))
	q := (*int)(unsafe.Add(unsafe.Pointer(&a[0]), 8))
	fmt.Println("equality", p == q, p == &a[1], q == &a[1], map[*int]int{q: 1}[p], map[*int]int{&a[1]: 1}[p], map[any]int{p: 1}[&a[1]])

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
}
