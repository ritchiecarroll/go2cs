package main

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"
)

type header struct {
	magic uint16
	kind  uint8
	flags uint8
	size  uint32
	off   uint64
}

type nums struct {
	a uint8
	b uint16
	c uint32
	d uint64
	e [4]uint8
}

type P struct{ a, b int32 }

type withRefs struct {
	name  string
	n     int64
	flag  uint32
	count uint32
	next  *withRefs
	tag   uint8
	arr   [4]int
	u     unsafe.Pointer
}

type words struct {
	name string
	pair [2]uint32
	b    [8]byte
}

type row struct {
	id   int32
	vals [3]int16
	end  int16
}

func show(name string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "| PANIC", strings.SplitN(fmt.Sprint(e), "(", 2)[0])
		}
	}()
	fmt.Println(name, "|", f())
}

func u16(b []byte, off int) uint16 { return *(*uint16)(unsafe.Pointer(&b[off])) }
func u32(b []byte, off int) uint32 { return *(*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), off)) }
func u64(b []byte, off int) uint64 {
	return *(*uint64)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.SliceData(b))) + uintptr(off)))
}

func main() {
	short := os.Getenv("NR_SHORT") != ""
	// 1. a walk over a whole array and back
	show("walk an array up and back", func() string {
		a := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
		t := 0
		p := unsafe.Pointer(&a[0])
		for i := 0; i < 7; i++ {
			t += *(*int)(p)
			p = unsafe.Add(p, 8)
		}
		t += *(*int)(p) * 100
		for i := 0; i < 7; i++ {
			p = unsafe.Add(p, -8)
			*(*int)(p) += 10
		}
		return fmt.Sprint(t, a, p == unsafe.Pointer(&a[0]))
	})
	show("walk a slice to its end pointer", func() string {
		s := []uint32{1, 2, 3, 4, 5}
		end := unsafe.Add(unsafe.Pointer(&s[0]), len(s)*4)
		t := uint32(0)
		n := 0
		for p := unsafe.Pointer(&s[0]); p != end; p = unsafe.Add(p, 4) {
			t += *(*uint32)(p)
			n++
		}
		back := unsafe.Add(end, -4)
		return fmt.Sprint(t, n, *(*uint32)(back), uintptr(end)-uintptr(unsafe.Pointer(&s[0])), uintptr(end) > uintptr(back))
	})
	show("walk bytes by arithmetic", func() string {
		b := []byte("hello, world")
		t := 0
		for i := uintptr(0); i < uintptr(len(b)); i++ {
			t += int(*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + i)))
		}
		*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(len(b)) - 1)) = '!'
		return fmt.Sprint(t, string(b))
	})
	show("walk a string's bytes", func() string {
		s := strings.Repeat("ab", 5) + "z"
		p := unsafe.Pointer(unsafe.StringData(s))
		last := *(*byte)(unsafe.Add(p, len(s)-1))
		sub := s[4:8]
		before := *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(sub)), -3))
		after := *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(sub)), 6))
		return fmt.Sprint(string(last), string(before), string(after), unsafe.String((*byte)(unsafe.Add(p, 8)), 3))
	})
	// 2. views that end exactly at the end
	show("views ending at the end", func() string {
		b := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		v4 := (*[4]byte)(unsafe.Pointer(&b[8]))
		w := *(*uint32)(unsafe.Pointer(&b[8]))
		q := *(*uint64)(unsafe.Add(unsafe.Pointer(&b[0]), 4))
		all := *(*[12]byte)(unsafe.Pointer(&b[0]))
		h := *(*uint16)(unsafe.Add(unsafe.Pointer(&b[11]), -1))
		return fmt.Sprint(v4[:], w, q, all, h, unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&b[0]), 9)), 3))
	})
	show("a variable seen as bytes", func() string {
		x := uint64(0x0807060504030201)
		v := (*[8]byte)(unsafe.Pointer(&x))
		last := *(*byte)(unsafe.Add(unsafe.Pointer(&x), 7))
		hi := *(*uint32)(unsafe.Add(unsafe.Pointer(&x), 4))
		*(*uint16)(unsafe.Add(unsafe.Pointer(&x), 6)) = 0xFFFF
		return fmt.Sprint(v[:], last, hi, x == 0xFFFF060504030201)
	})
	// 3. a header over a buffer, whole and short
	show("a header over a buffer", func() string {
		b := make([]byte, 24)
		for i := range b {
			b[i] = byte(i + 1)
		}
		h := (*header)(unsafe.Pointer(&b[0]))
		h2 := (*header)(unsafe.Pointer(&b[8]))
		h2.kind = 0xEE
		return fmt.Sprint(h.magic, h.kind, h.flags, h.size, h.off, h2.magic, h2.size, h2.off, b[10])
	})
	if short {
		show("a header over a short buffer", func() string {
			b := []byte{1, 2, 3, 4, 5, 6}
			h := (*header)(unsafe.Pointer(&b[0]))
			return fmt.Sprint(h.magic, h.kind, h.flags)
		})
	}
	// 4. memory that is not Go's, and a pointer made from a number
	show("memory that is not Go's", func() string {
		k32 := syscall.NewLazyDLL("kernel32.dll")
		heap, _, _ := k32.NewProc("GetProcessHeap").Call()
		raw, _, _ := k32.NewProc("HeapAlloc").Call(heap, 8, 4096)
		p := unsafe.Pointer(raw)
		for i := 0; i < 4096; i += 8 {
			*(*uint64)(unsafe.Add(p, i)) = uint64(i)
		}
		t := uint64(0)
		for q := unsafe.Add(p, 4088); uintptr(q) >= uintptr(p); q = unsafe.Add(q, -8) {
			t += *(*uint64)(q)
		}
		h := (*header)(unsafe.Add(p, 4080))
		s := unsafe.Slice((*uint32)(unsafe.Pointer(uintptr(p)+4000)), 24)
		r := fmt.Sprint(t, h.magic, h.off, len(s), s[23], *(*byte)(unsafe.Pointer(raw + 4095)))
		k32.NewProc("HeapFree").Call(heap, 0, raw)
		return r
	})
	// 5. reading numbers out of bytes
	show("numbers out of bytes", func() string {
		b := make([]byte, 32)
		for i := range b {
			b[i] = byte(i * 3)
		}
		n := (*nums)(unsafe.Pointer(&b[8]))
		ps := unsafe.Slice((*P)(unsafe.Pointer(&b[0])), 4)
		ps[3].b = -1
		return fmt.Sprint(u16(b, 30), u32(b, 28), u64(b, 24), u16(b, 0), n.a, n.b, n.c, n.d, n.e, ps[0], ps[3], b[28:])
	})
	// 6. a slice of a larger array: its capacity is the limit
	show("past the length, inside the capacity", func() string {
		big := make([]byte, 100)
		for i := range big {
			big[i] = byte(i)
		}
		s := big[10:20]
		p := unsafe.Pointer(&s[0])
		arr := [8]int{0, 1, 2, 3, 4, 5, 6, 7}
		as := arr[2:4]
		three := big[30:40:40]
		return fmt.Sprint(*(*byte)(unsafe.Add(p, 15)), *(*byte)(unsafe.Add(p, 89)), *(*uint32)(unsafe.Add(p, 86)), *(*int)(unsafe.Add(unsafe.Pointer(&as[0]), 40)),
			unsafe.Slice(&s[0], 30)[29], *(*byte)(unsafe.Add(unsafe.Pointer(&three[0]), 50)), *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(s[:0])), 3)))
	})
	// 7. back into the array a subslice shares
	show("back into the shared array", func() string {
		big := make([]uint16, 50)
		for i := range big {
			big[i] = uint16(i * 2)
		}
		s := big[10:20]
		arr := [8]int{0, 1, 2, 3, 4, 5, 6, 7}
		as := arr[5:]
		*(*uint16)(unsafe.Add(unsafe.Pointer(&s[3]), -20)) = 999
		return fmt.Sprint(*(*uint16)(unsafe.Add(unsafe.Pointer(&s[0]), -10)), *(*uint16)(unsafe.Add(unsafe.Pointer(&s[0]), -20)), *(*int)(unsafe.Add(unsafe.Pointer(&as[0]), -40)),
			*(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[9])) - 2*19)), big[3], unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&s[0]), -4)), 4))
	})
	// 8. atomics on fields
	show("atomics on fields", func() string {
		t := &withRefs{name: "t", n: 5, flag: 1, count: 2}
		atomic.AddInt64(&t.n, 10)
		atomic.AddUint32(&t.count, 3)
		ok := atomic.CompareAndSwapUint32(&t.flag, 1, 7)
		atomic.StorePointer(&t.u, unsafe.Pointer(t))
		atomic.AddUint32((*uint32)(unsafe.Pointer(&t.count)), 1)
		atomic.AddInt64((*int64)(unsafe.Pointer(&t.n)), 1)
		ws := &words{name: "w", pair: [2]uint32{1, 2}}
		atomic.AddUint32(&ws.pair[1], 5)
		wp := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws.pair[1])) &^ 3))
		atomic.AddUint32(wp, 1)
		bp := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws.b[5])) &^ 3))
		atomic.OrUint32(bp, 0x0100)
		return fmt.Sprint(t.n, t.count, t.flag, ok, (*withRefs)(atomic.LoadPointer(&t.u)) == t, atomic.LoadInt64(&t.n), ws.pair, ws.b)
	})
	// 9. inside a number field of a struct that holds references
	show("inside a number field", func() string {
		t := &withRefs{name: "t", n: 0x0102030405060708, flag: 0xAABBCCDD, tag: 9}
		lo := *(*byte)(unsafe.Pointer(&t.n))
		hi := *(*byte)(unsafe.Add(unsafe.Pointer(&t.n), 7))
		mid := *(*uint16)(unsafe.Add(unsafe.Pointer(&t.n), 2))
		fb := (*[4]byte)(unsafe.Pointer(&t.flag))
		*(*byte)(unsafe.Add(unsafe.Pointer(&t.flag), 3)) = 0x11
		tg := *(*uint8)(unsafe.Pointer(&t.tag))
		return fmt.Sprint(lo, hi, mid, fb[:], t.flag == 0x11BBCCDD, tg, t.name)
	})
	// 10. field to field in a struct of numbers, and by Offsetof from the struct
	show("field to field, numbers alone", func() string {
		n := &nums{a: 1, b: 2, c: 3, d: 4, e: [4]uint8{5, 6, 7, 8}}
		c := (*uint32)(unsafe.Add(unsafe.Pointer(&n.b), 2))
		d := (*uint64)(unsafe.Add(unsafe.Pointer(&n.c), 4))
		a := (*uint8)(unsafe.Add(unsafe.Pointer(&n.d), -8))
		p := &P{a: 7, b: 8}
		pb := (*int32)(unsafe.Add(unsafe.Pointer(&p.a), 4))
		pa := (*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&p.b)) - 4))
		*pb = 80
		return fmt.Sprint(*c, *d, *a, *pb, *pa, *p, pb == &p.b, c == &n.c)
	})
	show("by Offsetof from the struct", func() string {
		t := &withRefs{name: "t", n: 5, count: 6, tag: 7, arr: [4]int{1, 2, 3, 4}}
		n := (*int64)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n)))
		c := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(t)) + unsafe.Offsetof(t.count)))
		tg := (*uint8)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.tag)))
		nm := (*string)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.name)))
		*n, *c = 50, 60
		return fmt.Sprint(*n, *c, *tg, *nm, t.n, t.count, n == &t.n)
	})
	// 11. a slice of structs, walked by element and across elements from a field
	show("a slice of structs", func() string {
		ps := []P{{1, 2}, {3, 4}, {5, 6}}
		t := int32(0)
		for p := unsafe.Pointer(&ps[0]); p != unsafe.Add(unsafe.Pointer(&ps[0]), 24); p = unsafe.Add(p, unsafe.Sizeof(P{})) {
			t += (*P)(p).a + (*P)(p).b*10
		}
		nextA := (*int32)(unsafe.Add(unsafe.Pointer(&ps[1].b), 4))
		prevB := (*int32)(unsafe.Add(unsafe.Pointer(&ps[1].a), -4))
		*nextA = 50
		rows := []row{{1, [3]int16{2, 3, 4}, 5}, {6, [3]int16{7, 8, 9}, 10}}
		r1 := (*row)(unsafe.Add(unsafe.Pointer(&rows[0]), unsafe.Sizeof(row{})))
		return fmt.Sprint(t, *nextA, *prevB, ps, r1.id, r1.vals, r1.end, unsafe.Sizeof(row{}))
	})
	// 12. an array of arrays is one array
	show("an array of arrays", func() string {
		g := [3][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
		t := int32(0)
		for i := 0; i < 12; i++ {
			t += *(*int32)(unsafe.Add(unsafe.Pointer(&g[0][0]), i*4))
		}
		nextRow := *(*int32)(unsafe.Add(unsafe.Pointer(&g[0][3]), 4))
		flat := unsafe.Slice(&g[0][0], 12)
		return fmt.Sprint(t, nextRow, flat[11])
	})
	// 13. an old array after append, and a pointer kept while the slice grows
	show("after append", func() string {
		s := make([]int, 2, 2)
		s[0], s[1] = 1, 2
		p := unsafe.Pointer(&s[0])
		s2 := append(s, 3, 4, 5)
		s3 := append(s2[:1], 9)
		return fmt.Sprint(*(*int)(unsafe.Add(p, 8)), *(*int)(unsafe.Add(unsafe.Pointer(&s2[0]), 32)), *(*int)(unsafe.Add(unsafe.Pointer(&s3[0]), 16)), len(s3), s2)
	})
	// 14. the pointer itself outside: compared, subtracted, moved back in
	show("outside and back in", func() string {
		a := [4]int{1, 2, 3, 4}
		p := unsafe.Pointer(&a[3])
		end := unsafe.Add(p, 8)
		back := unsafe.Add(end, -16)
		return fmt.Sprint(end != p, uintptr(end)-uintptr(unsafe.Pointer(&a[0])), *(*int)(back), back == unsafe.Pointer(&a[2]), end == unsafe.Add(unsafe.Pointer(&a[0]), 32))
	})
	// 15. other element sizes over one buffer
	show("other element sizes", func() string {
		u := []uint64{0x0102030405060708, 0x1112131415161718}
		bs := unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), 16)
		w := unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&u[0]), 2)), 7)
		f := *(*float64)(unsafe.Pointer(&u[1]))
		bs[15] = 0xFF
		return fmt.Sprint(bs[0], bs[15], w[0], w[6], f != 0, u[1] == 0xFF12131415161718, *(*uint32)(unsafe.Add(unsafe.Pointer(&u[1]), 4)))
	})
}
