package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"P3ZF/al"
	"P3ZF/lib"
)

// Package main has a type of each name, and one named Main.
type System struct {
	id   int
	next *System
}

func (s *System) Len() (n int) {
	for ; s != nil; s = s.next {
		n++
	}
	return
}

type Microsoft interface{ Name() string }
type Main interface{ Hello() string }
type hello string

func (h hello) Hello() string { return "hello " + string(h) }
func (h hello) Name() string  { return "name " + string(h) }

type embedsMain struct {
	n int32
	Main
}
type embedsMS struct {
	Microsoft
	sys System
}
type deep struct{ embedsMS }
type offs struct {
	n         int32
	Main      int64
	System    int16
	Microsoft [3]byte
}
type SysList []System
type SysMap map[string]*System
type SysFn func(System) Microsoft
type SysChan chan System
type Gen[T any] struct{ v T }

func (g Gen[T]) Get() T { return g.v }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func variadic(ss ...System) int { return len(ss) }

func main() {
	s := &System{1, &System{2, nil}}
	line(1, s.Len(), (*System)(nil).Len(), variadic(*s, *s.next), variadic())
	var m Microsoft = hello("m")
	e := embedsMain{1, hello("e")}
	p := &e
	line(2, m.Name(), e.Hello(), p.Hello(), p.Main.Hello(), e.Main.Hello())
	ms := embedsMS{hello("x"), System{id: 5}}
	d := deep{ms}
	pd := &d
	line(3, ms.Name(), d.Name(), pd.Name(), pd.Microsoft.Name(), d.embedsMS.Microsoft.Name(), d.sys.id)
	o := offs{1, 2, 3, [3]byte{4, 5, 6}}
	line(4, unsafe.Offsetof(o.Main), unsafe.Offsetof(o.System), unsafe.Offsetof(o.Microsoft), unsafe.Sizeof(o),
		*(*int64)(unsafe.Add(unsafe.Pointer(&o), unsafe.Offsetof(o.Main))), *(*int16)(unsafe.Add(unsafe.Pointer(&o), unsafe.Offsetof(o.System))))
	var u struct {
		n         int32
		Main      int64
		System    int16
		Microsoft string
	}
	u.Main, u.System, u.Microsoft = 7, 8, "u"
	line(5, unsafe.Offsetof(u.Main), unsafe.Offsetof(u.System), unsafe.Offsetof(u.Microsoft), u.Main, u.System, u.Microsoft)
	line(6, unsafe.Offsetof(e.Main), unsafe.Offsetof(ms.sys), unsafe.Offsetof(d.sys))
	sl := SysList{*s, {id: 9}}
	sm := SysMap{"a": s}
	var fn SysFn = func(s System) Microsoft { return hello(fmt.Sprint(s.id)) }
	ch := make(SysChan, 1)
	ch <- sl[1]
	line(7, len(sl), sm["a"].Len(), fn(sl[1]).Name(), (<-ch).id)
	g := Gen[System]{*s}
	gm := Gen[Microsoft]{m}
	gp := Gen[*System]{s}
	line(8, g.Get().id, gm.Get().Name(), gp.Get().Len(), reflect.TypeOf(g), reflect.TypeOf(gm).Field(0).Type)
	ls := al.New("lib")
	var as al.System = *ls
	line(9, ls.Tick(), ls.Tick(), as, ls, as.Do(func(n int) int { return n + 1 }, 1, 2), al.Names(as, *al.New("lit")))
	w := al.Wrap(3)
	var am al.Microsoft = w
	var lm lib.Microsoft[int] = am
	var count al.Count = 4
	line(10, w.Get(), am.V, lm.Get(), count, reflect.TypeOf(am), reflect.TypeOf(as) == reflect.TypeOf(lib.System{}))
	h := al.Holder{System: as, M: w, Fn: func(s al.System) al.Microsoft { return al.Wrap(len(s.Name)) }, Sys: map[string]*al.System{"k": ls}}
	b1, b2 := h.Both()
	line(11, h.Name, h.System.Name, h.Tick(), h.Fn(as).V, h.Sys["k"].Tick(), b1, b2.V, h)
	err := lib.Try(func() { panic(fmt.Sprint("boom ", s.Len())) })
	err2 := lib.Try(func() { var z *System; _ = z.id })
	line(12, err, err2 != nil, lib.Try(func() {}))
	for i, v := range []any{s, *s, m, e, o, sl, sm, fn, g, as, ls, w, lib.Impl(1), h} {
		_, isMS := v.(Microsoft)
		_, isNamer := v.(lib.Namer)
		_, isStr := v.(fmt.Stringer)
		t := reflect.TypeOf(v)
		line(13+i, t, t.Kind(), t.NumMethod(), isMS, isNamer, isStr)
	}
	var any1 any = *s
	switch x := any1.(type) {
	case Microsoft:
		line(30, "ms", x.Name())
	case *System:
		line(30, "ptr", x.id)
	case System:
		line(30, "sys", x.id)
	}
	fmt.Printf("31 %v %v %v %v %+v %T %v\n", o.n, o.Main, o.System, o.Microsoft, *s.next, fn, as)
}
