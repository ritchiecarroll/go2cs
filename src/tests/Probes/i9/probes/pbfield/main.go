package main

import (
	"fmt"
	"reflect"
	"sync"
	"unsafe"
)

type NoUnkeyed struct{}
type DoNotCompare [0]func()
type DoNotCopy [0]sync.Mutex
type Info struct{ n int }

type stateFull struct {
	NoUnkeyed
	DoNotCompare
	DoNotCopy
	info *Info
}
type stateCompare struct {
	DoNotCompare
	info *Info
}
type stateCopy struct {
	DoNotCopy
	info *Info
}
type stateUnkeyed struct {
	NoUnkeyed
	info *Info
}
type statePlain struct{ info *Info }
type stateFour struct {
	arr  [4]int32
	info *Info
}
type stateRefs struct {
	arr  [2]*int
	info *Info
}

type child struct{ N string }
type body struct {
	Name  *string
	Deps  []string
	Kids  []*child
	Opt   *child
	Num   *int32
	unk   []byte
	cache int32
}

type mFull struct {
	state stateFull
	body
}
type mCompare struct {
	state stateCompare
	body
}
type mCopy struct {
	state stateCopy
	body
}
type mUnkeyed struct {
	state stateUnkeyed
	body
}
type mPlain struct {
	state statePlain
	body
}
type mFour struct {
	state stateFour
	body
}
type mRefs struct {
	state stateRefs
	body
}
type mNone struct{ body }

// protobuf's pointer: Apply, then Elem.
type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Add(p.p, f)} }
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func run[M any](tag string, m *M, b *body) {
	name, num := "n", int32(7)
	base := pointer{unsafe.Pointer(m)}
	bf, _ := reflect.TypeOf(m).Elem().FieldByName("body")
	off := func(f string) uintptr { s, _ := reflect.TypeFor[body]().FieldByName(f); return bf.Offset + s.Offset }
	fmt.Println(tag, "offset", bf.Offset)
	for _, round := range []string{"nil", "set"} {
		try(tag+" "+round+" *string", func() any { e := base.Apply(off("Name")).Elem(); return e.p == nil || *(*string)(e.p) == "n" })
		try(tag+" "+round+" *struct", func() any { e := base.Apply(off("Opt")).Elem(); return e.p == nil || (*child)(e.p).N == "c" })
		try(tag+" "+round+" *int32", func() any { e := base.Apply(off("Num")).Elem(); return e.p == nil || *(*int32)(e.p) == 7 })
		try(tag+" "+round+" []string", func() any { return len(*(*[]string)(base.Apply(off("Deps")).p)) })
		try(tag+" "+round+" []byte", func() any { return len(*(*[]byte)(base.Apply(off("unk")).p)) })
		try(tag+" "+round+" int32", func() any { p := (*int32)(base.Apply(off("cache")).p); *p++; return b.cache })
		b.Name, b.Opt, b.Num, b.Deps, b.unk = &name, &child{"c"}, &num, []string{"d"}, []byte{1}
	}
}

func main() {
	a := new(mNone)
	run("none", a, &a.body)
	b := new(mPlain)
	run("plain", b, &b.body)
	c := new(mUnkeyed)
	run("unkeyed", c, &c.body)
	d := new(mCompare)
	run("compare", d, &d.body)
	e := new(mCopy)
	run("copy", e, &e.body)
	f := new(mFull)
	run("full", f, &f.body)
	g := new(mFour)
	run("four", g, &g.body)
	h := new(mRefs)
	run("refs", h, &h.body)
}
