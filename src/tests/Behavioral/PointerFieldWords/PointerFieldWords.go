package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) IsNil() bool { return p.p == nil }
func (p pointer) Apply(f uintptr) pointer {
	return pointer{p: unsafe.Pointer(uintptr(p.p) + f)}
}
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }
func (p pointer) SetPointer(v pointer)    { *(*unsafe.Pointer)(p.p) = v.p }
func (p pointer) Int32Ptr() **int32       { return (**int32)(p.p) }
func (p pointer) Uint8Ptr() **uint8       { return (**uint8)(p.p) }
func (p pointer) StringPtr() **string     { return (**string)(p.p) }
func (p pointer) Int32Slice() *[]int32    { return (*[]int32)(p.p) }
func (p pointer) Bytes() *[]byte          { return (*[]byte)(p.p) }
func (p pointer) PointerSlice() []pointer { return *(*[]pointer)(p.p) }
func (p pointer) AppendPointerSlice(v pointer) {
	*(*[]pointer)(p.p) = append(*(*[]pointer)(p.p), v)
}

type Enum int32
type Small uint8
type Name string
type Blob []byte

type msgs []*msg

type inner struct {
	s []int64
	e *Enum
}

type msg struct {
	n    int64
	ints []int32
	b    []byte
	blob Blob
	str  string
	name Name
	msgs []*msg
	e    *Enum
	pi   *int32
	sm   *Small
	pn   *Name
	es   []Enum
	in   inner
	arr  [2][]int32
	ae   [2]*Enum
	m    map[string]int
	i    any
	nm   msgs
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func off(name string) uintptr {
	f, _ := reflect.TypeOf(msg{}).FieldByName(name)
	return f.Offset
}

func set(vp **int32, v int32) { *vp = &v }

func (p pointer) merge(src pointer) {
	if v := *src.Int32Ptr(); v != nil {
		c := *v
		*p.Int32Ptr() = &c
	}
}

func forms() {
	x := &msg{}
	p := pointer{unsafe.Pointer(x)}
	set(p.Apply(off("e")).Int32Ptr(), 41)
	fmt.Println("through a parameter", *x.e)
	y := &msg{}
	pointer{unsafe.Pointer(y)}.Apply(off("e")).merge(p.Apply(off("e")))
	fmt.Println("the last store", *y.e, y.e == x.e)
	vp, wp, n := p.Apply(off("e")).Int32Ptr(), p.Apply(off("pi")).Int32Ptr(), 0
	*vp, n = new(int32), 3
	fmt.Println("in a tuple", *x.e, n)
	*wp, *vp = *vp, nil
	fmt.Println("in a tuple", *x.pi, x.e == nil)
	*vp = *wp
	**vp++
	fmt.Println("from another", *x.e, *x.pi, unsafe.Pointer(x.e) == unsafe.Pointer(x.pi), vp == p.Apply(off("e")).Int32Ptr())
	if q := vp; *q != nil {
		*q = nil
	}
	fmt.Println("nil again", x.e == nil, *vp == nil)
}

func messages() {
	x := &msg{}
	f := pointer{unsafe.Pointer(x)}.Apply(off("msgs"))
	for i := 0; i < 3000; i++ {
		f.AppendPointerSlice(pointer{unsafe.Pointer(&msg{n: int64(i)})})
	}
	sum := int64(0)
	for _, m := range f.PointerSlice() {
		sum += (*msg)(m.p).n
	}
	fmt.Println("messages", len(x.msgs), sum, x.msgs[2999].n)
	x.msgs = x.msgs[1:3]
	x.msgs[0] = &msg{n: 100}
	x.msgs = append(x.msgs, nil)
	s := f.PointerSlice()
	fmt.Println("messages", len(s), (*msg)(s[0].p).n, (*msg)(s[1].p) == x.msgs[1], s[2].IsNil())
	f.AppendPointerSlice(pointer{})
	f.AppendPointerSlice(s[1])
	fmt.Println("messages", len(x.msgs), x.msgs[3] == nil, x.msgs[4] == x.msgs[1])
	*(*[]pointer)(f.p) = nil
	fmt.Println("messages", x.msgs == nil, f.PointerSlice() == nil)
	*(*[]pointer)(f.p) = []pointer{{unsafe.Pointer(&msg{n: 8})}}
	fmt.Println("messages", len(x.msgs), x.msgs[0].n)
	sp := (*[]pointer)(pointer{unsafe.Pointer(x)}.Apply(off("nm")).p)
	*sp = append(*sp, pointer{unsafe.Pointer(&msg{n: 4})}, pointer{})
	more := append(*sp, (*sp)[0])
	*sp = more
	fmt.Println("a defined slice", len(x.nm), x.nm[1] == nil, x.nm[2] == x.nm[0], len(*sp), cap(x.nm) >= 3)
}

type part interface{ mark() }
type oneof struct{ n int }
type other int

func (*oneof) mark() {}
func (other) mark()  {}

type holder struct {
	pre string
	i   part
	e   any
	m   *holder
}

func word(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }
func words(v *holder) (i, e unsafe.Pointer) {
	p := unsafe.Pointer(v)
	return word(unsafe.Add(p, unsafe.Offsetof(v.i))), word(unsafe.Add(p, unsafe.Offsetof(v.e)))
}

func interfaces() {
	x := &oneof{1}
	all := []*holder{{}, {i: x, e: x}, {i: (*oneof)(nil), e: (*oneof)(nil)}, {i: other(0), e: 0}, {i: other(3), e: "x"}, {i: &oneof{2}, e: []int(nil)}}
	for _, v := range all {
		i, e := words(v)
		fmt.Println(i == nil, e == nil)
	}
	i1, e1 := words(all[1])
	i2, e2 := words(all[2])
	i3, e3 := words(all[3])
	i5, _ := words(all[5])
	fmt.Println("one type, one word", i1 == i2, i1 == i5, e1 == e2, i1 == i3, e1 == e3, i1 == e1)
	v := all[1]
	v.i, v.e = nil, nil
	i, e := words(v)
	fmt.Println(i == nil, e == nil)
	var l part = x
	var k any = 5
	var z part
	fmt.Println("variables", *(*unsafe.Pointer)(unsafe.Pointer(&l)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&k)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&z)) == nil)
	fmt.Println("elements", word(unsafe.Pointer(&[]any{nil, 1}[1])) == nil, word(unsafe.Pointer(&[]part{nil, x}[0])) == nil)
}

func main() {
	interfaces()
	forms()
	messages()
	x := &msg{}
	p := pointer{unsafe.Pointer(x)}
	y := &msg{ints: []int32{7, 8}, b: []byte{}, blob: Blob{5}, str: "hey", name: "nm", msgs: []*msg{{n: 3}}}
	y.arr[1] = []int32{4}
	y.in.s = []int64{6}
	q := pointer{unsafe.Pointer(y)}
	for _, n := range []string{"ints", "b", "blob", "str", "name", "msgs", "es", "in", "arr", "m", "e"} {
		try("nil? "+n, func() { fmt.Println("nil?", n, p.Apply(off(n)).Elem().IsNil(), q.Apply(off(n)).Elem().IsNil()) })
	}
	try("arr1", func() {
		o := off("arr") + unsafe.Sizeof([]int32{})
		fmt.Println("arr1", p.Apply(o).Elem().IsNil(), *(*int32)(q.Apply(o).Elem().p))
	})
	try("data", func() {
		d := q.Apply(off("ints")).Elem()
		fmt.Println("data", *(*int32)(d.p), d.p == unsafe.Pointer(&y.ints[0]), *(*int32)(unsafe.Add(d.p, 4)))
		*(*int32)(d.p) = 70
		fmt.Println("data", y.ints, *(*byte)(q.Apply(off("str")).Elem().p))
	})
	try("slice var", func() {
		s := []int{1, 2}
		var z []int
		fmt.Println("slice var", *(*int)(*(*unsafe.Pointer)(unsafe.Pointer(&s))), *(*unsafe.Pointer)(unsafe.Pointer(&z)) == nil)
		h := pointer{unsafe.Pointer(&s)}
		hz := pointer{unsafe.Pointer(&z)}
		fmt.Println("slice var", *(*int)(h.Elem().p), hz.Elem().IsNil())
		e := s[:0]
		he := pointer{unsafe.Pointer(&e)}
		fmt.Println("slice var", he.Elem().p == unsafe.Pointer(&s[0]))
	})

	try("enum", func() {
		vp := p.Apply(off("e")).Int32Ptr()
		fmt.Println("enum", *vp == nil)
		*vp = new(int32)
		**vp = 5
		fmt.Println("enum", *x.e)
		*x.e = 6
		fmt.Println("enum", **vp, *vp == (*int32)(x.e))
		e := Enum(9)
		x.e = &e
		fmt.Println("enum", **p.Apply(off("e")).Int32Ptr())
		**vp = 10
		fmt.Println("enum", e)
		*vp = nil
		fmt.Println("enum", x.e == nil)
	})
	try("int32", func() {
		vp := p.Apply(off("pi")).Int32Ptr()
		*vp = new(int32)
		**vp = 5
		fmt.Println("int32", *x.pi)
	})
	try("small", func() {
		vp := p.Apply(off("sm")).Uint8Ptr()
		*vp = new(uint8)
		**vp = 200
		fmt.Println("small", *x.sm)
	})
	try("name", func() {
		vp := p.Apply(off("pn")).StringPtr()
		*vp = new(string)
		**vp = "abc"
		fmt.Println("name", *x.pn)
	})
	try("nested enum", func() {
		vp := p.Apply(off("in") + unsafe.Offsetof(x.in.e)).Int32Ptr()
		*vp = new(int32)
		**vp = 3
		fmt.Println("nested enum", *x.in.e)
	})
	try("array enum", func() {
		vp := p.Apply(off("ae") + 8).Int32Ptr()
		*vp = new(int32)
		**vp = 4
		fmt.Println("array enum", *x.ae[1], x.ae[0] == nil)
	})
	try("enum var", func() {
		var e *Enum
		vp := pointer{unsafe.Pointer(&e)}.Int32Ptr()
		*vp = new(int32)
		**vp = 11
		fmt.Println("enum var", *e)
		dp := (**int32)(unsafe.Pointer(&e))
		**dp = 12
		fmt.Println("enum var", *e)
	})
	try("enum slice", func() {
		sp := p.Apply(off("es")).Int32Slice()
		*sp = append(*sp, 1, 2)
		fmt.Println("enum slice", x.es)
	})
	try("blob", func() {
		bp := p.Apply(off("blob")).Bytes()
		*bp = append(*bp, 1, 2)
		fmt.Println("blob", x.blob)
	})
	try("messages", func() {
		s := q.Apply(off("msgs")).PointerSlice()
		fmt.Println("messages", len(s), (*msg)(s[0].p).n)
		p.Apply(off("msgs")).AppendPointerSlice(pointer{unsafe.Pointer(&msg{n: 21})})
		fmt.Println("messages", len(x.msgs), x.msgs[0].n)
	})
	try("set pointer", func() {
		e := Enum(33)
		p.Apply(off("e")).SetPointer(pointer{unsafe.Pointer(&e)})
		fmt.Println("set pointer", *x.e)
		p.Apply(off("e")).SetPointer(pointer{})
		fmt.Println("set pointer", x.e == nil)
	})
}
