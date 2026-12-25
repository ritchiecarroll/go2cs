// The first word of a string, a []byte and an interface variable read and written as an unsafe.Pointer, and what a json
// library does with a value handed on as one word.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type hold struct {
	s string
	b []byte
	i any
	e error
}

type named []byte

type text string

var gs = "global"

var gb = []byte("gbytes")

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%02d %s\n", n, f())
}

func word(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

func load(q *unsafe.Pointer) unsafe.Pointer { return atomic.LoadPointer(q) }

func asString(p unsafe.Pointer) string { return *(*string)(p) }

func asBytes(p unsafe.Pointer) []byte { return *(*[]byte)(p) }

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

type errT struct{ m string }

func (e *errT) Error() string { return e.m }

func main() {
	s, b := "hello", []byte("bytes")
	h := &hold{s: "field", b: []byte("fb")}
	ss := []string{"e0", "e1"}
	bs := [][]byte{[]byte("x0"), []byte("x1")}
	// 1. the word of a string is its data pointer: local, field, element, global; inline, variable, parameter, atomic.
	show(1, func() string {
		q := (*unsafe.Pointer)(unsafe.Pointer(&s))
		return fmt.Sprint(*(*unsafe.Pointer)(unsafe.Pointer(&s)) == unsafe.Pointer(unsafe.StringData(s)), *q == unsafe.Pointer(unsafe.StringData(s)), word(unsafe.Pointer(&s)) == unsafe.Pointer(unsafe.StringData(s)), load(q) == unsafe.Pointer(unsafe.StringData(s)), atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&h.s))) == unsafe.Pointer(unsafe.StringData(h.s)), word(unsafe.Pointer(&ss[1])) == unsafe.Pointer(unsafe.StringData(ss[1])), word(unsafe.Pointer(&gs)) == unsafe.Pointer(unsafe.StringData(gs)), *(*byte)(word(unsafe.Pointer(&s))), *(*byte)(unsafe.Add(word(unsafe.Pointer(&h.s)), 2)))
	})
	// 2. the same for a []byte.
	show(2, func() string {
		q := (*unsafe.Pointer)(unsafe.Pointer(&b))
		return fmt.Sprint(*(*unsafe.Pointer)(unsafe.Pointer(&b)) == unsafe.Pointer(unsafe.SliceData(b)), *q == unsafe.Pointer(&b[0]), word(unsafe.Pointer(&b)) == unsafe.Pointer(&b[0]), load(q) == unsafe.Pointer(&b[0]), word(unsafe.Pointer(&h.b)) == unsafe.Pointer(&h.b[0]), word(unsafe.Pointer(&bs[1])) == unsafe.Pointer(&bs[1][0]), word(unsafe.Pointer(&gb)) == unsafe.Pointer(&gb[0]), *(*byte)(word(unsafe.Pointer(&b))), *(*byte)(unsafe.Add(word(unsafe.Pointer(&bs[0])), 1)))
	})
	// 3. a write through the word of a []byte lands in the bytes.
	show(3, func() string {
		*(*byte)(word(unsafe.Pointer(&b))) = 'B'
		*(*byte)(unsafe.Add(word(unsafe.Pointer(&h.b)), 1)) = 'Z'
		return fmt.Sprint(string(b), string(h.b))
	})
	// 4. the data word of an interface that holds a pointer.
	show(4, func() string {
		v := int64(7)
		var i any = &v
		h.i = &v
		d := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&i), unsafe.Sizeof(uintptr(0))))
		hd := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&h.i), unsafe.Sizeof(uintptr(0))))
		type eface struct{ typ, data unsafe.Pointer }
		e := (*eface)(unsafe.Pointer(&i))
		var j any = &v
		return fmt.Sprint(d == unsafe.Pointer(&v), hd == unsafe.Pointer(&v), e.data == unsafe.Pointer(&v), *(*int64)(e.data), e.typ == (*eface)(unsafe.Pointer(&j)).typ, e.typ != nil, *(*unsafe.Pointer)(unsafe.Pointer(&i)) == e.typ)
	})
	// 5. a []byte read as a string, and back: inline, kept, through a parameter, through noescape, in a field, an element.
	show(5, func() string {
		p := unsafe.Pointer(&b)
		n := named("named")
		return fmt.Sprint(*(*string)(unsafe.Pointer(&b)), " ", *(*string)(p), " ", asString(p), " ", asString(unsafe.Pointer(&h.b)), " ", asString(unsafe.Pointer(&bs[1])), " ", *(*string)(noescape(unsafe.Pointer(&b))), " ", asString(unsafe.Pointer(&n)), " ", asString(unsafe.Pointer(&gb)), " ", len(asString(p)))
	})
	// 6. the string sees a later write to the bytes, and its length is the slice's.
	show(6, func() string {
		buf := []byte("abcdef")
		p := unsafe.Pointer(&buf)
		str := *(*string)(p)
		buf[0] = 'X'
		buf = buf[:3]
		return fmt.Sprint(str, " ", *(*string)(p), " ", asString(unsafe.Pointer(&buf)))
	})
	// 7. a string read as its header, and as bytes with the string's length.
	show(7, func() string {
		type sh struct {
			data unsafe.Pointer
			n    int
		}
		x := (*sh)(unsafe.Pointer(&s))
		t := text("typed")
		y := (*sh)(unsafe.Pointer(&t))
		return fmt.Sprint(x.n, x.data == unsafe.Pointer(unsafe.StringData(s)), y.n, *(*byte)(y.data), string(unsafe.Slice((*byte)(x.data), x.n)), asString(unsafe.Pointer(&t)), *(*text)(unsafe.Pointer(&s)))
	})
	// 8. a store into the word of a string: Go makes it name the other string's bytes.
	show(8, func() string {
		a, c := "abc", "xyz"
		q := (*unsafe.Pointer)(unsafe.Pointer(&a))
		atomic.StorePointer(q, unsafe.Pointer(unsafe.StringData(c)))
		return a
	})
	// 9. and into the word of a []byte.
	show(9, func() string {
		a, c := []byte("abc"), []byte("xyz")
		q := (*unsafe.Pointer)(unsafe.Pointer(&a))
		*q = unsafe.Pointer(&c[0])
		return string(a)
	})
	// 10. swap and compare-and-swap on the word of a string.
	show(10, func() string {
		a, c := "abc", "xyz"
		q := (*unsafe.Pointer)(unsafe.Pointer(&a))
		old := atomic.SwapPointer(q, unsafe.Pointer(unsafe.StringData(c)))
		ok := atomic.CompareAndSwapPointer(q, unsafe.Pointer(unsafe.StringData(c)), old)
		return fmt.Sprint(a, ok, old == unsafe.Pointer(unsafe.StringData(a)))
	})
	// 11. the data word of an interface stored: Go makes the interface name the other value.
	show(11, func() string {
		v, w := int64(7), int64(9)
		var i any = &v
		q := (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&i), unsafe.Sizeof(uintptr(0))))
		atomic.StorePointer(q, unsafe.Pointer(&w))
		return fmt.Sprint(*i.(*int64))
	})
	// 12. what a json encoder does: a value handed on as one word, read back through the address of the word.
	show(12, func() string {
		m := map[string]int{"a": 1, "b": 2}
		c := make(chan int, 3)
		v := &hold{s: "ptr"}
		var e error = &errT{"err"}
		pm, pc, pv := *(*unsafe.Pointer)(unsafe.Pointer(&m)), *(*unsafe.Pointer)(unsafe.Pointer(&c)), unsafe.Pointer(v)
		rm := *(*map[string]int)(unsafe.Pointer(&pm))
		rc := *(*chan int)(unsafe.Pointer(&pc))
		rv := *(**hold)(unsafe.Pointer(&pv))
		pe := unsafe.Pointer(&e)
		re := *(*error)(pe)
		rm["c"] = 3
		rc <- 5
		rv.s = "changed"
		return fmt.Sprint(len(m), m["c"], len(c), cap(rc), v.s, rv == v, re.Error(), re == e)
	})
	// 13. the same with the word in a struct field and a slice element, kept across a call.
	show(13, func() string {
		type cell struct {
			typ uintptr
			ptr unsafe.Pointer
		}
		m := map[string]int{"a": 1}
		v := &hold{s: "ptr"}
		cells := []cell{{1, *(*unsafe.Pointer)(unsafe.Pointer(&m))}, {2, unsafe.Pointer(v)}}
		readMap := func(p unsafe.Pointer) map[string]int { return *(*map[string]int)(p) }
		readPtr := func(p unsafe.Pointer) *hold { return *(**hold)(p) }
		rm := readMap(unsafe.Pointer(&cells[0].ptr))
		rv := readPtr(noescape(unsafe.Pointer(&cells[1].ptr)))
		rm["z"] = 26
		return fmt.Sprint(len(m), rv.s, rv == v, len(readMap(noescape(unsafe.Pointer(&cells[0].ptr)))))
	})
}
