package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"unsafe"
)

type Hdr struct {
	tag  byte
	pad  [3]byte
	n    int32
	data [64]byte
	tail int64
}

type holder struct {
	at unsafe.Pointer
	b  *byte
}

var sink [][]byte

func churn(n int) {
	for i := 0; i < n; i++ {
		sink = append(sink, make([]byte, 1024+i%512))
		if len(sink) > 64 {
			sink = sink[32:]
		}
	}
	runtime.GC()
}

func num(p unsafe.Pointer) uintptr { return uintptr(p) }

func keys(xs ...any) int {
	m := map[any]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return len(m)
}

var calls int

func next(p *byte) unsafe.Pointer { calls++; return unsafe.Pointer(p) }

func mask() uintptr { calls += 10; return 16 }

// aligned returns only the rounded pointer: nothing else keeps the buffer.
func aligned(seed byte) unsafe.Pointer {
	b := make([]byte, 256)
	for i := range b {
		b[i] = seed + byte(i)
	}
	return unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63)
}

func fill(p unsafe.Pointer, n int, v byte) {
	for i := 0; i < n; i++ {
		*(*byte)(unsafe.Add(p, i)) = v + byte(i)
	}
}

func check(p unsafe.Pointer, n int, v byte) int {
	bad := 0
	for i := 0; i < n; i++ {
		if *(*byte)(unsafe.Add(p, i)) != v+byte(i) {
			bad++
		}
	}
	return bad
}

func main() {
	buf := make([]byte, 256)
	for i := range buf {
		buf[i] = byte(i)
	}
	p0 := unsafe.Pointer(&buf[0])

	// 1. the forms
	up := unsafe.Pointer((uintptr(p0) + 63) &^ 63)
	off := int(num(up) - num(p0))
	forms := []unsafe.Pointer{
		unsafe.Pointer((uintptr(p0) + 63) & ^uintptr(63)),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 64 - 1) &^ (64 - 1)),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[off+5])) &^ 63),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[off+64])) - 1) &^ 63),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[off+70]))&^63 - 64),
		unsafe.Pointer((uintptr(unsafe.Pointer(&buf[off+1])) - 64 + 63) &^ 63),
		unsafe.Pointer(uintptr(unsafe.Add(p0, off+3)) &^ 63),
		unsafe.Add(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[off+64+9]))&^63), -64),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[off+9])) - uintptr(unsafe.Pointer(&buf[off+9]))%64),
		unsafe.Pointer(uintptr(unsafe.Pointer(&buf[off+9])) &^ 7 &^ 63),
		unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.SliceData(buf[1:]))) + 62) &^ 63),
	}
	for i, f := range forms {
		fmt.Println("form", i, f == up, f == unsafe.Pointer(&buf[off]), num(f) == num(up), *(*byte)(f) == byte(off), keys(f, up, unsafe.Pointer(&buf[off])), map[unsafe.Pointer]int{up: 7}[f])
	}

	// 2. by a variable, by a function, by another integer type, evaluated once and in order
	m := uintptr(32)
	var m32 uint32 = 32
	v1 := unsafe.Pointer((uintptr(p0) + m - 1) &^ (m - 1))
	v2 := unsafe.Pointer((uintptr(p0) + uintptr(m32) - 1) &^ uintptr(m32-1))
	calls = 0
	v3 := unsafe.Pointer((uintptr(next(&buf[1])) + mask() - 1) &^ (mask() - 1))
	fmt.Println("variable", v1 == v2, num(v1)&31 == 0, num(v1)-num(p0) < 32, calls, num(v3)&15 == 0, num(v3)-num(p0) <= 16, *(*byte)(v1) == byte(num(v1)-num(p0)))

	// 3. typed results: one place, one key
	b1 := (*byte)(unsafe.Pointer((uintptr(p0) + 63) &^ 63))
	b2 := &buf[off]
	w := (*uint32)(unsafe.Pointer((uintptr(p0) + 63) &^ 63))
	fmt.Println("typed", b1 == b2, keys(b1, b2), map[*byte]string{b2: "one"}[b1], unsafe.Pointer(w) == unsafe.Pointer(b2), *w == uint32(off)|uint32(off+1)<<8|uint32(off+2)<<16|uint32(off+3)<<24)
	*b1 = 0xEE
	fmt.Println("typed write", buf[off] == 0xEE, *b2 == 0xEE, byte(*w) == 0xEE)
	buf[off] = byte(off)
	var sm sync.Map
	sm.Store(up, "stored")
	got, ok := sm.Load(unsafe.Pointer(b2))
	fmt.Println("sync.Map", got, ok)

	// 4. collections between: the buffer stays where it is, the pointer still names the same element
	before := num(up)
	fill(up, 64, 100)
	churn(400)
	fmt.Println("after gc", num(up) == before, up == unsafe.Pointer(&buf[off]), check(up, 64, 100), buf[off] == 100, buf[off+63] == 163, num(unsafe.Pointer(&buf[0])) == num(p0))

	// 5. only the rounded pointer keeps the buffer
	only := aligned(3)
	first := *(*byte)(only)
	churn(400)
	okRun := 0
	for i := 0; i < 64; i++ {
		if *(*byte)(unsafe.Add(only, i)) == first+byte(i) {
			okRun++
		}
	}
	fmt.Println("only pointer", num(only)&63 == 0, okRun, first >= 3 && first < 3+64)

	// 6. kept in a struct, a map, a channel, a closure, a global, a slice of pointers
	h := holder{at: unsafe.Pointer((uintptr(p0) + 63) &^ 63), b: (*byte)(unsafe.Pointer((uintptr(p0) + 63) &^ 63))}
	mp := map[string]unsafe.Pointer{"k": unsafe.Pointer((uintptr(p0) + 63) &^ 63)}
	ch := make(chan unsafe.Pointer, 1)
	ch <- unsafe.Pointer((uintptr(p0) + 63) &^ 63)
	fn := func() unsafe.Pointer { return unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63) }
	ps := []unsafe.Pointer{unsafe.Pointer((uintptr(p0) + 63) &^ 63)}
	churn(200)
	fromCh := <-ch
	fmt.Println("kept", h.at == up, unsafe.Pointer(h.b) == up, mp["k"] == up, fromCh == up, fn() == up, ps[0] == up, keys(h.at, mp["k"], fromCh, fn(), ps[0], up), *(*byte)(fromCh) == 100)

	// 7. a struct: round a field's address down to the struct, and an array inside it
	hd := &Hdr{tag: 7, n: 9, tail: 11}
	for i := range hd.data {
		hd.data[i] = byte(i)
	}
	start := (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3))
	np := (*int32)(unsafe.Pointer((uintptr(unsafe.Pointer(&hd.pad[0])) + 3) &^ 3))
	inner := unsafe.Pointer((uintptr(unsafe.Pointer(&hd.data[1])) + 15) &^ 15)
	innerOff := int(num(inner) - num(unsafe.Pointer(&hd.data[0])))
	churn(200)
	fmt.Println("struct", start == hd, keys(start, hd), start.tag, np == &hd.n, *np, innerOff > 0 && innerOff <= 16, *(*byte)(inner) == byte(innerOff), inner == unsafe.Pointer(&hd.data[innerOff]))
	*np = 77
	*(*byte)(inner) = 0xAA
	fmt.Println("struct writes", hd.n, hd.data[innerOff] == 0xAA, hd.tail)

	// 8. an array variable and a string's bytes
	var arr [128]byte
	arr[64] = 1
	ap := unsafe.Pointer((uintptr(unsafe.Pointer(&arr)) + 31) &^ 31)
	apOff := int(num(ap) - num(unsafe.Pointer(&arr[0])))
	*(*byte)(ap) = 0x5A
	str := "0123456789abcdefghijklmnopqrstuvwxyz"
	sp := unsafe.Pointer((uintptr(unsafe.Pointer(unsafe.StringData(str))) + 7) &^ 7)
	spOff := int(num(sp) - num(unsafe.Pointer(unsafe.StringData(str))))
	churn(100)
	fmt.Println("array and string", arr[apOff] == 0x5A, ap == unsafe.Pointer(&arr[apOff]), *(*byte)(sp) == str[spOff], unsafe.String((*byte)(sp), 4) == str[spOff:spOff+4])

	// 9. several goroutines, each with its own buffers and collections between
	var wg sync.WaitGroup
	bad := make([]int, 8)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for round := 0; round < 40; round++ {
				b := make([]byte, 300+g*17+round)
				at := unsafe.Pointer((uintptr(unsafe.Pointer(&b[0])) + 63) &^ 63)
				o := int(num(at) - num(unsafe.Pointer(&b[0])))
				n0 := num(at)
				fill(at, 128, byte(g*31+round))
				junk := make([][]byte, 0, 16)
				for k := 0; k < 16; k++ {
					junk = append(junk, make([]byte, 2048))
				}
				if round%8 == 0 {
					runtime.GC()
				}
				bad[g] += check(at, 128, byte(g*31+round))
				if num(at) != n0 || at != unsafe.Pointer(&b[o]) || b[o] != byte(g*31+round) || b[o+127] != byte(g*31+round+127) || len(junk) != 16 {
					bad[g]++
				}
			}
		}(g)
	}
	wg.Wait()
	fmt.Println("goroutines", bad)

	// 10. nil, and numbers that are not in the buffer: the number is what the program computed
	var np0 *byte
	fmt.Println("nil", unsafe.Pointer(uintptr(unsafe.Pointer(np0))&^63) == nil, num(unsafe.Pointer((uintptr(unsafe.Pointer(np0))+100)&^63)))
	low := unsafe.Pointer(uintptr(p0) & 0xfff)
	far := unsafe.Pointer((uintptr(p0) + 1<<30) &^ 0xfffff)
	fmt.Println("far numbers", num(low) == num(p0)&0xfff, low == p0, num(far) == (num(p0)+1<<30)&^0xfffff, far == p0, far == up, keys(low, far, p0))
	end := unsafe.Pointer((uintptr(unsafe.Pointer(&buf[255])) + 8) &^ 7)
	fmt.Println("past the end", num(end) >= num(p0)+256, num(end) < num(p0)+256+8, end == unsafe.Add(p0, int(num(end)-num(p0))))
	if os.Getenv("RP_FAR") != "" {
		// not valid Go: reading a number that is not in the buffer. Run only on the C# side, to see that it is not the buffer.
		defer func() { fmt.Println("far read ended:", recover() != nil) }()
		fmt.Println("far read", *(*byte)(low), *(*byte)(far))
	}
}
