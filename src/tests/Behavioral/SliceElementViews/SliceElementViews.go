package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"unsafe"
)

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s STOPPED %.200v\n", n, r)
		}
	}()
	fmt.Print(n, ": ")
	f()
}

type Runes []rune
type Raw []byte
type pt struct{ X, Y int32 }

type holder struct {
	name string
	b    []byte
	n    int
}

func set(p *[]rune, r []rune)  { *p = r }
func add(p *[]rune, r ...rune) { *p = append(*p, r...) }
func two() ([]rune, int)       { return []rune("two"), 2 }

//go:noinline
func (h *holder) runes() []rune { return *(*[]rune)(unsafe.Pointer(&h.b)) }

func garbage() {
	for i := 0; i < 50; i++ {
		_ = make([]byte, 1<<16)
	}
	runtime.GC()
}

func main() {
	try("offset", func() {
		r := []rune("héllo wörld")
		w := r[2:7]
		b := *(*[]byte)(unsafe.Pointer(&w))
		fmt.Println(len(b), cap(b), b)
		b[0] = 'Q'
		back := *(*[]rune)(unsafe.Pointer(&b))
		fmt.Println(string(back), string(r), len(back), cap(back))
		back[1] = 'Z'
		garbage()
		fmt.Println(string(r), &back[0] == &r[2])
		c := b[1:3]
		fmt.Println(c, len(c), cap(c))
	})
	try("wide", func() {
		b := []byte{1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0}
		u := *(*[]uint32)(unsafe.Pointer(&b))
		u = u[: len(b)/4 : len(b)/4]
		fmt.Println(u, len(u), cap(u))
		u[1] = 0x01020304
		fmt.Println(b)
		garbage()
		b[8] = 77
		fmt.Println(u)
		u = append(u, 9)
		u[0] = 5
		fmt.Println(u, b[0])
	})
	try("wide16", func() {
		s := []uint16{1, 2, 3, 4}
		q := (*(*[]uint64)(unsafe.Pointer(&s)))[:1]
		fmt.Printf("%x\n", q)
		p := (*(*[]pt)(unsafe.Pointer(&s)))[:1]
		fmt.Println(p)
		bs := *(*[]bool)(unsafe.Pointer(&[]uint16{1, 1}))
		fmt.Println(bs)
	})
	try("store local", func() {
		var b []byte
		p := (*[]rune)(unsafe.Pointer(&b))
		*p = []rune("abc")
		fmt.Println(len(b), b, string(*p))
		*p = append(*p, 'd', 'e')
		fmt.Println(len(b), string(*p))
		(*p)[0] = 'X'
		fmt.Println(b[0], string(*p))
		*p = (*p)[1:3]
		fmt.Println(len(b), string(*p))
		*p = nil
		fmt.Println(b == nil, len(*p))
		b = make([]byte, 0, 40)
		fmt.Println(len(*p), cap(*p), *p == nil)
	})
	try("store param", func() {
		h := holder{name: "h", n: 4}
		set((*[]rune)(unsafe.Pointer(&h.b)), []rune("xyz"))
		add((*[]rune)(unsafe.Pointer(&h.b)), 'w', 'ü')
		fmt.Println(h.name, len(h.b), string(h.runes()), h.n)
		for i := range 3 {
			add((*[]rune)(unsafe.Pointer(&h.b)), rune('0'+i))
		}
		fmt.Println(len(h.b), string(h.runes()))
	})
	try("parallel", func() {
		var a, b []byte
		p, q := (*[]rune)(unsafe.Pointer(&a)), (*[]rune)(unsafe.Pointer(&b))
		*p, *q = []rune("pp"), []rune("qqq")
		fmt.Println(string(*p), string(*q), len(a), len(b))
		*p, *q = *q, *p
		fmt.Println(string(*p), string(*q), len(a), len(b))
		var n int
		*p, n = two()
		fmt.Println(string(*p), n, len(a))
		*p, *q = nil, *p
		fmt.Println(a == nil, string(*q))
	})
	try("defined", func() {
		r := Runes("déf")
		b := *(*Raw)(unsafe.Pointer(&r))
		fmt.Println(len(b), b)
		p := (*Runes)(unsafe.Pointer(&b))
		fmt.Println(string(*p))
		*p = Runes("other")
		fmt.Println(len(b), b, string(*p))
		x := *(*[]byte)(unsafe.Pointer(&r))
		fmt.Println(x)
	})
	try("uses", func() {
		r := []uint16{0x4142, 0x4344, 0x4546, 0x4748}
		b := *(*[]byte)(unsafe.Pointer(&r))
		fmt.Println(string(b), bytes.Equal(b, []byte("BADC")), bytes.IndexByte(b, 'D'), slices.Contains(b, 'C'))
		os.Stdout.Write(b)
		fmt.Println()
		c := make([]byte, 4)
		fmt.Println(copy(c, b), c, copy(b, []byte("zy")), r)
		fmt.Println(bytes.ToLower(b), bytes.Clone(b), append([]byte("+"), b...))
		b = append(b[:2], 'Q')
		fmt.Printf("%x %d %q\n", r, len(b), b)
		slices.Sort(b)
		slices.Reverse(b)
		fmt.Printf("%x %q\n", r, b)
		clear(b)
		fmt.Printf("%x\n", r)
		a := [2]byte(b)
		pa := (*[4]byte)(b[:4])
		pa[3] = 1
		fmt.Printf("%v %x\n", a, r)
		v := reflect.ValueOf(b)
		v.Index(0).SetUint(200)
		fmt.Println(v.Len(), v.Cap(), v.Type(), r[0], reflect.DeepEqual(b, []byte{200, 0, 0}))
		v2 := reflect.Append(v, reflect.ValueOf(byte(3)))
		fmt.Println(v2.Len(), v2.Bytes())
		s := unsafe.String(&b[0], 3)
		fmt.Println(len(s), s[0])
		all := unsafe.Slice(&b[0], 8)
		fmt.Println(all)
		p1 := unsafe.Pointer(&b[1])
		fmt.Println(uintptr(p1)-uintptr(unsafe.Pointer(&r[0])), unsafe.Pointer(&b[0]) == unsafe.Pointer(&r[0]), *(*byte)(unsafe.Add(p1, 1)))
	})
	try("floats", func() {
		f := []float64{1.5, -2}
		u := *(*[]uint64)(unsafe.Pointer(&f))
		fmt.Printf("%x\n", u)
		h := *(*[]float32)(unsafe.Pointer(&f))
		h[1] = 0
		fmt.Println(len(h), f[0])
		cp := make([]float64, 2)
		copy(cp, *(*[]float64)(unsafe.Pointer(&u)))
		fmt.Println(cp)
	})
	try("empty", func() {
		r := []rune{}
		b := *(*[]byte)(unsafe.Pointer(&r))
		fmt.Println(b == nil, len(b), cap(b))
		r = make([]rune, 0, 5)
		b = *(*[]byte)(unsafe.Pointer(&r))
		b = append(b, 1, 2, 3, 4)
		fmt.Println(r[:1], len(b), cap(b))
	})
	try("captured", func() {
		r := []rune("cap")
		p := (*[]byte)(unsafe.Pointer(&r))
		f := func() int { return len(*p) }
		r = append(r, 'x', 'y')
		fmt.Println(f(), (*p)[4])
		for i, c := range *p {
			fmt.Print(i, c, " ")
		}
		fmt.Println()
	})
	try("elements", func() {
		all := [][]rune{[]rune("one"), []rune("three")}
		for i := range all {
			b := *(*[]byte)(unsafe.Pointer(&all[i]))
			fmt.Print(len(b), b[0], " ")
		}
		m := *(*[]byte)(unsafe.Pointer(&all[1]))
		all[1][0] = 'T'
		fmt.Println(m[0])
	})
}
