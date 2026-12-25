package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type C chan int
type C2 chan int
type RC <-chan int
type RC2 <-chan int
type SC chan<- int
type M map[string]int
type M2 map[string]int
type M3 M
type C3 C
type F func() int
type F2 func() int
type holdRecv struct{ R <-chan int }
type G[T any] struct{ p unsafe.Pointer }
type U1 struct {
	_ [0]int
	U unsafe.Pointer
}
type U2 struct{ U unsafe.Pointer }
type UP unsafe.Pointer

type eface struct{ typ, data unsafe.Pointer }

func words(v any) eface { return *(*eface)(unsafe.Pointer(&v)) }
func put(t, d unsafe.Pointer) any {
	var v any
	*(*eface)(unsafe.Pointer(&v)) = eface{typ: t, data: d}
	return v
}
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }
func store(p, w unsafe.Pointer)            { *(*unsafe.Pointer)(p) = w }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func narrow(c chan int) <-chan int { return c }
func narrowS(c chan int) chan<- int { return c }

func main() {
	ch := make(chan int, 4)
	var ro <-chan int = ch
	var so chan<- int = ch
	srcs := []struct {
		name string
		v    reflect.Value
	}{
		{"chan int", reflect.ValueOf(ch)}, {"C", reflect.ValueOf(C(ch))}, {"RC", reflect.ValueOf(RC(ch))}, {"SC", reflect.ValueOf(SC(ch))},
		{"recv var", reflect.ValueOf(ro)}, {"recv conv", reflect.ValueOf((<-chan int)(ch))}, {"recv func", reflect.ValueOf(narrow(ch))},
		{"recv field", reflect.ValueOf(holdRecv{ch}).Field(0)},
		{"send var", reflect.ValueOf(so)}, {"send conv", reflect.ValueOf((chan<- int)(ch))}, {"send func", reflect.ValueOf(narrowS(ch))},
		{"nil recv", reflect.ValueOf((<-chan int)(nil))}, {"nil C", reflect.ValueOf(C(nil))}, {"nil RC", reflect.ValueOf(RC(nil))},
		{"named recv", reflect.ValueOf(RC(ro))}, {"named send", reflect.ValueOf(SC(so))},
	}
	dsts := []reflect.Type{reflect.TypeOf(ch), reflect.TypeOf(C(nil)), reflect.TypeOf(C2(nil)), reflect.TypeOf(RC(nil)), reflect.TypeOf(RC2(nil)), reflect.TypeOf(SC(nil)), reflect.TypeOf(ro), reflect.TypeOf(so)}
	for _, s := range srcs {
		for _, d := range dsts {
			id := s.name + " to " + d.String()
			try(id+" can", func() any {
				return fmt.Sprint(s.v.Type(), s.v.Type().AssignableTo(d), s.v.Type().ConvertibleTo(d), s.v.CanConvert(d))
			})
			try(id+" set", func() any {
				p := reflect.New(d).Elem()
				p.Set(s.v)
				return fmt.Sprint(p.Type(), p.Cap(), p.IsNil(), p.Interface() == s.v.Interface())
			})
			try(id+" convert", func() any {
				r := s.v.Convert(d)
				return fmt.Sprint(r.Type(), r.Cap(), r.IsNil(), reflect.TypeOf(r.Interface()))
			})
			try(id+" map", func() any {
				m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), d))
				m.SetMapIndex(reflect.ValueOf("k"), s.v)
				return fmt.Sprint(m.Type(), m.Len(), m.MapIndex(reflect.ValueOf("k")).Cap())
			})
			try(id+" append", func() any {
				r := reflect.Append(reflect.MakeSlice(reflect.SliceOf(d), 0, 1), s.v)
				return fmt.Sprint(r.Type(), r.Len(), r.Index(0).Cap())
			})
		}
	}
	callee := func(c C) int { return cap(c) }
	calleeR := func(c RC) int { return cap(c) }
	calleeB := func(c chan int) int { return cap(c) }
	for _, s := range srcs {
		try(s.name+" call C", func() any { return reflect.ValueOf(callee).Call([]reflect.Value{s.v})[0].Int() })
		try(s.name+" call RC", func() any { return reflect.ValueOf(calleeR).Call([]reflect.Value{s.v})[0].Int() })
		try(s.name+" call chan", func() any { return reflect.ValueOf(calleeB).Call([]reflect.Value{s.v})[0].Int() })
	}

	// One map, channel or func under two named types.
	m := map[string]int{"a": 1}
	nm := M{"b": 2}
	nc := C(ch)
	nr := RC(ch)
	f := func() int { return 7 }
	nf := F(f)
	try("M as M2", func() any { return put(words(M2(nil)).typ, load(unsafe.Pointer(&nm))).(M2)["b"] })
	try("M as map", func() any { return put(words(m).typ, load(unsafe.Pointer(&nm))).(map[string]int)["b"] })
	try("map as M", func() any { return put(words(nm).typ, load(unsafe.Pointer(&m))).(M)["a"] })
	try("M data as M2", func() any { return put(words(M2(nil)).typ, words(nm).data).(M2)["b"] })
	try("M as M3", func() any { return put(words(M3(nil)).typ, load(unsafe.Pointer(&nm))).(M3)["b"] })
	try("M3 as M", func() any {
		v := M3(nm)
		return put(words(nm).typ, load(unsafe.Pointer(&v))).(M)["b"]
	})
	try("C as C3", func() any { return put(words(C3(nil)).typ, load(unsafe.Pointer(&nc))).(C3) != nil })
	try("RC as C describes", func() any {
		v := put(words(C(nil)).typ, load(unsafe.Pointer(&nr)))
		return fmt.Sprintf("%T %T %v", v, reflect.ValueOf(v).Convert(reflect.TypeOf(ch)).Interface(), reflect.TypeOf(v).ChanDir())
	})
	try("other map", func() any { return put(words(map[string]string(nil)).typ, load(unsafe.Pointer(&nm))) != nil })
	try("C as C2", func() any { return cap(put(words(C2(nil)).typ, load(unsafe.Pointer(&nc))).(C2)) })
	try("C as chan", func() any { return cap(put(words(ch).typ, load(unsafe.Pointer(&nc))).(chan int)) })
	try("RC as RC2", func() any { return cap(put(words(RC2(nil)).typ, load(unsafe.Pointer(&nr))).(RC2)) })
	try("RC as C", func() any { return cap(put(words(C(nil)).typ, load(unsafe.Pointer(&nr))).(C)) })
	try("C as RC", func() any { return cap(put(words(RC(nil)).typ, load(unsafe.Pointer(&nc))).(RC)) })
	try("F as F2", func() any { return put(words(F2(nil)).typ, load(unsafe.Pointer(&nf))).(F2)() })
	try("store M to M2", func() any {
		var z M2
		store(unsafe.Pointer(&z), load(unsafe.Pointer(&nm)))
		z["n"] = 9
		return fmt.Sprint(z["b"], nm["n"], len(nm))
	})
	try("store M to map", func() any {
		var z map[string]int
		store(unsafe.Pointer(&z), load(unsafe.Pointer(&nm)))
		return z["b"]
	})
	try("store C to C2", func() any {
		var z C2
		store(unsafe.Pointer(&z), load(unsafe.Pointer(&nc)))
		return fmt.Sprint(cap(z), chan int(z) == ch)
	})
	try("store RC to RC2", func() any {
		var z RC2
		store(unsafe.Pointer(&z), load(unsafe.Pointer(&nr)))
		return fmt.Sprint(cap(z), (<-chan int)(z) == (<-chan int)(ch))
	})
	try("store F to F2", func() any {
		var z F2
		store(unsafe.Pointer(&z), load(unsafe.Pointer(&nf)))
		return z()
	})

	// A struct that holds one unsafe.Pointer, in A's other spellings.
	n := 5
	p := unsafe.Pointer(&n)
	round := func(v any) any { return put(words(v).typ, words(v).data) }
	try("generic", func() any { return fmt.Sprint(words(G[int]{p}).data == nil, round(G[int]{p}).(G[int]).p == p) })
	try("padded", func() any { return fmt.Sprint(words(U1{U: p}).data == nil, round(U1{U: p}).(U1).U == p) })
	try("exported", func() any { return fmt.Sprint(words(U2{p}).data == nil, round(U2{p}).(U2).U == p) })
	try("anonymous", func() any {
		v := struct{ U unsafe.Pointer }{p}
		return fmt.Sprint(words(v).data == nil, round(v).(struct{ U unsafe.Pointer }).U == p)
	})
	try("defined", func() any { return fmt.Sprint(words(UP(p)).data == p, round(UP(p)).(UP) == UP(p)) })
}
