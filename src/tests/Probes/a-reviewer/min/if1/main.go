// An interface's header: read and never stored, then stored a word at a time, in both orders, with a panic between.
package main

import (
	"fmt"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}
type iface struct {
	itab unsafe.Pointer
	data unsafe.Pointer
}
type valuer interface{ Val() int }
type named int

func (n named) Val() int { return int(n) * 2 }

type pt struct{ x, y int }

func (p *pt) Val() int { return p.x + p.y }

type myint int
type holder struct {
	n int
	v any
}

func typeWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).rtype }
func dataWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).data }
func set(e *eface, t, d unsafe.Pointer) {
	e.rtype = t
	e.data = d
}
func pack(t, p unsafe.Pointer) any { return *(*any)(unsafe.Pointer(&eface{t, p})) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func kind(i any) string {
	switch typeWord(i) {
	case intType:
		return "int"
	case strType:
		return "string"
	case ptType:
		return "*pt"
	case nil:
		return "nil"
	}
	return "other"
}

var (
	intType = typeWord(0)
	strType = typeWord("")
	ptType  = typeWord((*pt)(nil))
)

func main() {
	try("01", func() {
		p := &pt{1, 2}
		var i any = p
		var none any
		fmt.Println("01 read only", typeWord(1) == typeWord(2), typeWord(1) == typeWord("a"), typeWord(none) == nil, dataWord(none) == nil,
			dataWord(i) == unsafe.Pointer(p), (*pt)(dataWord(i)).y, *(*int)(dataWord(any(4242))), *(*string)(dataWord(any("hi"))), typeWord(i) == ptType)
		fmt.Println("01 still whole", i.(*pt) == p, i != nil, none == nil)
	})
	try("02", func() {
		fmt.Println("02 switch by type word", kind(1), kind("s"), kind(&pt{}), kind(nil), kind(1.5), kind(myint(1)), kind([]int{1}))
	})
	try("03", func() {
		b := []byte("hello")
		s := unsafe.String(&b[0], len(b))
		back := unsafe.Slice(unsafe.StringData(s), len(s))
		h := *(*string)(unsafe.Pointer(&b))
		fmt.Println("03 zero copy", s, len(back), cap(back) >= 5, string(back[1:3]), h, &back[0] == &b[0])
	})
	try("04", func() {
		var v any = "kept"
		var out any
		vp := (*eface)(unsafe.Pointer(&v))
		op := (*eface)(unsafe.Pointer(&out))
		typ, data := vp.rtype, vp.data
		fmt.Println("04 before", out == nil)
		op.rtype = typ
		op.data = data
		fmt.Println("04 a load and a store of both words", out, out == v, out.(string))
	})
	try("05", func() {
		var i any = &pt{1, 2}
		e := (*eface)(unsafe.Pointer(&i))
		q := &pt{3, 4}
		e.data = unsafe.Pointer(q)
		fmt.Println("05 data alone", i.(*pt) == q, i.(*pt).x, i.(valuer).Val())
		e.data = nil
		p, ok := i.(*pt)
		fmt.Println("05 data nil", i == nil, ok, p == nil)
	})
	try("06", func() {
		var i any = 7
		e := (*eface)(unsafe.Pointer(&i))
		e.rtype = typeWord(myint(0))
		m, ok := i.(myint)
		_, isInt := i.(int)
		fmt.Printf("06 type alone %T %v %v %v %v\n", i, i, m, ok, isInt)
	})
	try("07", func() {
		q := &pt{5, 6}
		var a, b any
		ea, eb := (*eface)(unsafe.Pointer(&a)), (*eface)(unsafe.Pointer(&b))
		ea.rtype = ptType
		p, ok := a.(*pt)
		fmt.Println("07 type first, between", a == nil, ok, p == nil)
		ea.data = unsafe.Pointer(q)
		eb.data = unsafe.Pointer(q)
		fmt.Println("07 data first, between", b == nil)
		eb.rtype = ptType
		fmt.Println("07 both orders", a.(*pt) == q, b.(*pt) == q, a == b, a.(valuer).Val())
	})
	try("08", func() {
		q := &pt{7, 8}
		var a, b any
		var m map[string]int
		func() {
			defer func() { recover() }()
			e := (*eface)(unsafe.Pointer(&a))
			e.rtype = ptType
			m["x"] = 1
			e.data = unsafe.Pointer(q)
		}()
		func() {
			defer func() { recover() }()
			e := (*eface)(unsafe.Pointer(&b))
			e.data = unsafe.Pointer(q)
			m["x"] = 1
			e.rtype = ptType
		}()
		p, ok := a.(*pt)
		fmt.Println("08 a panic between the two stores", a == nil, ok, p == nil, b == nil)
	})
	try("09", func() {
		var s valuer = named(3)
		var s2, s3 valuer
		f, f2, f3 := (*iface)(unsafe.Pointer(&s)), (*iface)(unsafe.Pointer(&s2)), (*iface)(unsafe.Pointer(&s3))
		f2.itab = f.itab
		f2.data = f.data
		*f3 = *f
		fmt.Println("09 a non-empty interface", s2.Val(), s3.Val(), s2 == s, s3.(named), f.itab != nil, f2.itab == f.itab)
		var p valuer = &pt{1, 2}
		fp := (*iface)(unsafe.Pointer(&p))
		q := &pt{10, 20}
		fp.data = unsafe.Pointer(q)
		fmt.Println("09 its data alone", p.Val(), p.(*pt) == q)
	})
	try("10", func() {
		q := &pt{5, 6}
		p := unsafe.Pointer(q)
		i := pack(ptType, p)
		n := 99
		j := pack(intType, unsafe.Pointer(&n))
		fmt.Println("10 a header built whole", i.(*pt) == q, i.(*pt).y, j, j == any(99))
	})
	try("11", func() {
		q := &pt{1, 1}
		h := &holder{n: 1}
		set((*eface)(unsafe.Pointer(&h.v)), ptType, unsafe.Pointer(q))
		arr := make([]any, 3)
		e := (*eface)(unsafe.Pointer(&arr[1]))
		e.rtype = ptType
		e.data = unsafe.Pointer(q)
		var dst any
		var src any = "copied"
		*(*eface)(unsafe.Pointer(&dst)) = *(*eface)(unsafe.Pointer(&src))
		fmt.Println("11 a field, an element, a whole copy", h.v.(*pt) == q, h.n, arr[0] == nil, arr[1].(*pt) == q, arr[2] == nil, dst)
	})
	try("12", func() {
		var i any = "first"
		e := (*eface)(unsafe.Pointer(&i))
		t := e.rtype
		i = 12
		fmt.Println("12 the view after the variable is assigned", e.rtype == intType, e.rtype == t, *(*int)(e.data))
		e.rtype, e.data = strType, dataWord("second")
		fmt.Println("12 both words in one statement", i)
	})
}
