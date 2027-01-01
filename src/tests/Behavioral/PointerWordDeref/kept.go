// A pointer read out of the variable that holds its number, `*(**T)(unsafe.Pointer(&u))` with `u := uintptr(unsafe.Pointer(p))`,
// is the pointer again, and one stored so leaves its number there. wazero keeps its functions in tables of numbers and reads
// them back this way.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type parent struct{ index int }

type function struct {
	typeID uint32
	name   string
	parent *parent
}

type Reference uintptr
type fptr *function

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func kept(ptr uintptr) *function {
	var wrapped *uintptr = &ptr
	return *(**function)(unsafe.Pointer(wrapped))
}

type cell struct {
	n    int
	word uintptr
	name string
}

var global uintptr

func keptNumbers() {
	a := &function{typeID: 1, name: "a", parent: &parent{7}}
	b := &function{typeID: 2, name: "b", parent: &parent{8}}
	ua, ub := uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b))

	try("kept", func() { fmt.Println(kept(ua) == a, kept(ub).parent.index, kept(0) == nil) })
	try("uint64", func() {
		w := uint64(ua)
		p := &w
		q := *(**function)(unsafe.Pointer(p))
		q.name += "1"
		fmt.Println(a.name, q == a)
	})
	try("defined", func() {
		w := Reference(ub)
		p := &w
		fmt.Println((*(**function)(unsafe.Pointer(p))).name)
	})
	try("element", func() {
		refs := []uintptr{ua, ub, 0}
		for i := range refs {
			f := *(**function)(unsafe.Pointer(&refs[i]))
			fmt.Println(i, f == nil, f == a, f == b)
		}
		p := &refs[1]
		fmt.Println((*(**function)(unsafe.Pointer(p))).name)
	})
	try("field", func() {
		c := &cell{word: ub, name: "c"}
		fmt.Println((*(**function)(unsafe.Pointer(&c.word))).name)
		w := &c.word
		fmt.Println((*(**function)(unsafe.Pointer(w))).name)
	})
	try("global", func() {
		global = ua
		fmt.Println((*(**function)(unsafe.Pointer(&global))).typeID)
	})
	try("carried", func() {
		w := ub
		p := unsafe.Pointer(&w)
		fmt.Println((*(**function)(p)).typeID)
		pp := (**function)(p)
		fmt.Println((*pp).typeID, (**pp).name)
		w = ua
		fmt.Println((*pp).typeID, *pp == a)
	})
	try("store", func() {
		w := ub
		p := &w
		*(**function)(unsafe.Pointer(p)) = a
		fmt.Println(w == ua, kept(w).typeID)
		*(**function)(unsafe.Pointer(&w)) = b
		fmt.Println(w == ub)
		*(**function)(unsafe.Pointer(p)) = nil
		fmt.Println(w)
	})
	try("store kept", func() {
		w := ub
		p := &w
		pp := (**function)(unsafe.Pointer(p))
		*pp = a
		fmt.Println(w == ua, *pp == a)
		w = ub
		fmt.Println(*pp == b)
	})
	try("scalar", func() {
		x := 41
		w := uintptr(unsafe.Pointer(&x))
		p := &w
		**(**int)(unsafe.Pointer(p))++
		fmt.Println(x)
	})
	try("string", func() {
		s := "hello"
		w := uintptr(unsafe.Pointer(&s))
		p := &w
		fmt.Println(**(**string)(unsafe.Pointer(p)))
	})
	try("element pointer", func() {
		xs := []int32{1, 2, 3}
		w := uintptr(unsafe.Pointer(&xs[1]))
		p := &w
		q := *(**int32)(unsafe.Pointer(p))
		*q = 20
		fmt.Println(xs, q == &xs[1])
	})
	try("pointer to pointer", func() {
		w := uintptr(unsafe.Pointer(&a))
		p := &w
		pp := *(***function)(unsafe.Pointer(p))
		fmt.Println((*pp).typeID, *pp == a)
	})
	try("unsafe pointer", func() {
		w := ub
		p := &w
		q := *(*unsafe.Pointer)(unsafe.Pointer(p))
		fmt.Println((*function)(q).typeID, uintptr(q) == ub)
	})
	try("defined pointer", func() {
		w := ub
		p := &w
		q := *(*fptr)(unsafe.Pointer(p))
		fmt.Println(q.typeID)
	})
	try("back", func() {
		w := ub
		p := &w
		pp := (**function)(unsafe.Pointer(p))
		fmt.Println((*uintptr)(unsafe.Pointer(pp)) == p, *(*uintptr)(unsafe.Pointer(pp)) == ub, unsafe.Pointer(pp) == unsafe.Pointer(p))
	})
	try("atomic", func() {
		w := ub
		p := (*unsafe.Pointer)(unsafe.Pointer(&w))
		fmt.Println((*function)(atomic.LoadPointer(p)).typeID)
	})
	more(a, b, ua, ub)
	buffers(a, b, ua, ub)
	slices(a, b, ua, ub)
}

func set(pp **function, f *function)   { *pp = f }
func setDefined(pp *fptr, f *function) { *pp = f }
func swap(a, b **function)             { *a, *b = *b, *a }
func (f *function) twice() uint32      { return 2 * f.typeID }

func more(a, b *function, ua, ub uintptr) {
	try("defined store", func() {
		w := ub
		p := &w
		*(*fptr)(unsafe.Pointer(p)) = a
		fmt.Println(w == ua)
		*(*fptr)(unsafe.Pointer(&w)) = fptr(b)
		fmt.Println(w == ub)
		*(*fptr)(unsafe.Pointer(p)) = nil
		fmt.Println(w)
		q := (*fptr)(unsafe.Pointer(p))
		fmt.Println(*q == nil)
		*q = a
		fmt.Println(w == ua, (*q).typeID, (*function)(*q).twice())
		setDefined(q, b)
		fmt.Println(w == ub, (*q).typeID)
	})
	try("given", func() {
		w, x := ub, ua
		set((**function)(unsafe.Pointer(&w)), a)
		fmt.Println(w == ua)
		set((**function)(unsafe.Pointer(&x)), b)
		pw, px := (**function)(unsafe.Pointer(&w)), (**function)(unsafe.Pointer(&x))
		swap(pw, px)
		fmt.Println(w == ub, x == ua, (*pw).twice())
		*pw, *px = *px, *pw
		fmt.Println(w == ua, x == ub)
	})
	try("word", func() {
		w := unsafe.Pointer(b)
		q := *(*fptr)(unsafe.Pointer(&w))
		fmt.Println(q.typeID)
		*(*fptr)(unsafe.Pointer(&w)) = a
		fmt.Println(w == unsafe.Pointer(a))
	})
	try("integers", func() {
		i, j, k := int(ua), int64(ub), uint(ua)
		pi, pj, pk := &i, &j, &k
		fmt.Println((*(**function)(unsafe.Pointer(pi))).name, (*(**function)(unsafe.Pointer(pj))).name, (*(**function)(unsafe.Pointer(pk))).name)
		*(**function)(unsafe.Pointer(pj)) = a
		fmt.Println(j == int64(ua))
	})
	try("table", func() {
		type table struct {
			refs []uintptr
			name string
		}
		t := &table{refs: make([]uintptr, 4), name: "t"}
		for i := range t.refs {
			p := &t.refs[i]
			if i%2 == 0 {
				*(**function)(unsafe.Pointer(p)) = a
			} else {
				*(**function)(unsafe.Pointer(p)) = b
			}
		}
		n := uint32(0)
		for i := range t.refs {
			p := &t.refs[i]
			n = n*10 + (*(**function)(unsafe.Pointer(p))).typeID
		}
		fmt.Println(n, t.refs[0] == ua, t.refs[3] == ub)
	})
	try("first field", func() {
		type rec struct {
			word uintptr
			n    int
		}
		r := &rec{word: ub, n: 5}
		p := (**function)(unsafe.Pointer(r))
		fmt.Println((*p).typeID, r.n)
		*p = a
		fmt.Println(r.word == ua, r.n)
		type named struct {
			word uintptr
			s    string
		}
		m := &named{word: ub, s: "s"}
		q := (**function)(unsafe.Pointer(m))
		fmt.Println((*q).typeID)
		*q = a
		fmt.Println(m.word == ua, m.s)
	})
	try("array", func() {
		w := [3]uintptr{ua, ub, 0}
		p := (**function)(unsafe.Pointer(&w))
		fmt.Println((*p).typeID)
		q := (**function)(unsafe.Pointer(&w[1]))
		fmt.Println((*q).typeID)
		r := (**function)(unsafe.Add(unsafe.Pointer(&w[0]), 8))
		fmt.Println((*r).typeID)
	})
	try("fields of the pointer", func() {
		w := ub
		p := &w
		(*(**function)(unsafe.Pointer(p))).name = "bb"
		(*(**function)(unsafe.Pointer(p))).parent.index++
		n := &(*(**function)(unsafe.Pointer(p))).typeID
		*n += 10
		fmt.Println(b.name, b.parent.index, b.typeID)
	})
}

func buffers(a, b *function, ua, ub uintptr) {
	try("bytes", func() {
		buf := make([]byte, 24)
		*(*uintptr)(unsafe.Pointer(&buf[8])) = ub
		fmt.Println((*(**function)(unsafe.Pointer(&buf[8]))).name)
		*(**function)(unsafe.Pointer(&buf[16])) = a
		fmt.Println(*(*uintptr)(unsafe.Pointer(&buf[16])) == ua, buf[0])
		var arr [16]byte
		*(**function)(unsafe.Pointer(&arr[8])) = b
		p := unsafe.Pointer(&arr)
		fmt.Println(*(**function)(unsafe.Add(p, 8)) == b, *(**function)(p) == nil)
	})
	try("words", func() {
		w := []uint32{0, 0, 0, 0}
		*(**function)(unsafe.Pointer(&w[2])) = b
		fmt.Println((*(**function)(unsafe.Pointer(&w[2]))).typeID, w[0], w[1], uintptr(w[2])|uintptr(w[3])<<32 == ub)
	})
}

// unsafe.Slice over numbers is a slice of the pointers that they name.
func slices(a, b *function, ua, ub uintptr) {
	show := func(s []*function) { fmt.Println(len(s), cap(s), s[0] == a, s[1] == b, s[1].name) }
	try("slice of uintptrs", func() {
		w := []uintptr{0, ua, ub}
		show(unsafe.Slice((**function)(unsafe.Pointer(&w[1])), 2))
		p := &w[0]
		s := unsafe.Slice((**function)(unsafe.Pointer(p)), 3)
		fmt.Println(s[0] == nil, s[2] == b)
	})
	try("slice of uint64s", func() {
		w := []uint64{uint64(ua), uint64(ub)}
		show(unsafe.Slice((**function)(unsafe.Pointer(&w[0])), 2))
	})
	try("slice of an array's elements", func() {
		w := [2]uintptr{ua, ub}
		show(unsafe.Slice((**function)(unsafe.Pointer(&w[0])), 2))
	})
	try("slice of bytes", func() {
		buf := make([]byte, 24)
		*(*uintptr)(unsafe.Pointer(&buf[8])) = ua
		*(*uintptr)(unsafe.Pointer(&buf[16])) = ub
		show(unsafe.Slice((**function)(unsafe.Pointer(&buf[8])), 2))
		show(unsafe.Slice((**function)(unsafe.Add(unsafe.Pointer(&buf[0]), 8)), 2))
	})
}
