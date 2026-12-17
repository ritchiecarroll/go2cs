package main

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"
)

// Equality compares the pointers, a PT is a map key, and comparing or looking one up allocates nothing.
var (
	sinkBool bool
	sinkStr  string
)

func equalityArm() {
	a, b := 1, 1
	p, q, r := PT(&a), PT(&a), PT(&b)
	m := map[PT]string{p: "a"}
	m[r] = "b"
	var none PT
	arm("equality", func() string { return fmt.Sprint(p == q, p == r, m[q], m[r], len(m), m[none] == "") })
	arm("equality allocs", func() string {
		return fmt.Sprint(testing.AllocsPerRun(100, func() { sinkBool = p == q; sinkStr = m[q] }))
	})
}

// Boxing a PT keeps its type: it asserts back to PT and not to *int, and the interface's data word is the pointer.
func assertArm() {
	x := 6
	var i any = PT(&x)
	arm("assert", func() string {
		q, ok := i.(PT)
		_, isPtr := i.(*int)
		kind := "other"
		switch i.(type) {
		case *int:
			kind = "*int"
		case PT:
			kind = "PT"
		}
		return fmt.Sprint(*q, ok, isPtr, kind)
	})
	arm("header", func() string {
		words := (*[2]unsafe.Pointer)(unsafe.Pointer(&i))
		return fmt.Sprint(words[1] == unsafe.Pointer(&x))
	})
}

// reflect over a PT: its kind and element, its address, a set through reflect, and every constructor that builds a
// type or a value over it at run time (P3's AOT list, run here under the JIT).
func reflectArm() {
	x, y := 3, 11
	p := PT(&x)
	v := reflect.ValueOf(p)
	t := v.Type()
	arm("reflect value", func() string {
		return fmt.Sprint(t, t.Kind(), t.Elem().Kind(), v.Pointer() == uintptr(unsafe.Pointer(&x)), v.Elem().Int(), v.IsNil())
	})
	// Go declares no method on a defined pointer type, so neither PT nor *PT has one: the deref alias go2cs-gen writes
	// for PT is not a Go method.
	arm("reflect methods", func() string {
		_, found := t.MethodByName("DerefOrNull")
		return fmt.Sprint(t.NumMethod(), reflect.PointerTo(t).NumMethod(), found)
	})
	arm("reflect set", func() string {
		var hold PT
		reflect.ValueOf(&hold).Elem().Set(reflect.ValueOf(PT(&y)))
		return fmt.Sprint(*hold)
	})
	arm("reflect New", func() string {
		n := reflect.New(t)
		n.Elem().Set(v)
		return fmt.Sprint(*n.Elem().Interface().(PT), reflect.Zero(t).IsNil())
	})
	arm("reflect ArrayOf", func() string {
		a := reflect.New(reflect.ArrayOf(2, t)).Elem()
		a.Index(1).Set(v)
		return fmt.Sprint(a.Type(), *a.Index(1).Interface().(PT), a.Index(0).IsNil())
	})
	arm("reflect SliceOf", func() string {
		s := reflect.MakeSlice(reflect.SliceOf(t), 2, 2)
		s.Index(0).Set(v)
		return fmt.Sprint(s.Type(), *s.Index(0).Interface().(PT), s.Index(1).IsNil())
	})
	arm("reflect MapOf", func() string {
		m := reflect.MakeMap(reflect.MapOf(t, reflect.TypeOf(0)))
		m.SetMapIndex(v, reflect.ValueOf(5))
		return fmt.Sprint(m.Type(), m.Len(), m.MapIndex(reflect.ValueOf(PT(&x))).Int())
	})
	arm("reflect ChanOf", func() string {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
		c.Send(v)
		got, ok := c.Recv()
		return fmt.Sprint(c.Type(), *got.Interface().(PT), ok)
	})
	arm("reflect StructOf", func() string {
		s := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "P", Type: t}})).Elem()
		s.Field(0).Set(v)
		return fmt.Sprint(s.Type(), *s.Field(0).Interface().(PT))
	})
}

// The mirror arm of golib's aliasing rule (a struct read as the one reference it wraps): a one-field holder of a PT and a
// holder of that holder, each read as **int, and reflect.NewAt over a PT and over a holder. The direct arms in main read
// PT itself and are answered by an earlier aliasing arm, so these are the arms that pin the mirror.
type holder2 struct{ h holder }

func holderArm() {
	n, m := 7, 8
	arm("holder read", func() string {
		h := holder{&n}
		q := (**int)(unsafe.Pointer(&h))
		return fmt.Sprint(**q)
	})
	arm("holder write", func() string {
		h := holder{&n}
		q := (**int)(unsafe.Pointer(&h))
		*q = &m
		return fmt.Sprint(*h.p)
	})
	arm("nested holder", func() string {
		hh := holder2{holder{&n}}
		q := (**int)(unsafe.Pointer(&hh))
		r := **q
		*q = &m
		return fmt.Sprint(r, *hh.h.p)
	})
	// The pointer slot read as a machine word, and that word's storage read back as **int: Go's `&pt` again. The word
	// view is a box over the slot's order token here (a reference-bearing pointee has no address), and its reinterpret
	// resolves the token to that box.
	arm("word view", func() string {
		pt := PT(&n)
		w := (*uintptr)(unsafe.Pointer(&pt))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *pt)
	})
	arm("word view *int", func() string {
		ip := &n
		w := (*uintptr)(unsafe.Pointer(&ip))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *ip)
	})
	arm("word view holder", func() string {
		h := holder{&n}
		w := (*uintptr)(unsafe.Pointer(&h))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *h.p)
	})
	arm("reflect NewAt", func() string {
		pt := PT(&n)
		v := reflect.NewAt(reflect.TypeOf((*int)(nil)), unsafe.Pointer(&pt))
		r := v.Elem().Elem().Int()
		v.Elem().Set(reflect.ValueOf(&m))
		return fmt.Sprint(r, *pt)
	})
	arm("reflect NewAt holder", func() string {
		h := holder{&n}
		v := reflect.NewAt(reflect.TypeOf((*int)(nil)), unsafe.Pointer(&h))
		r := v.Elem().Elem().Int()
		v.Elem().Set(reflect.ValueOf(&m))
		return fmt.Sprint(r, *h.p)
	})
}
