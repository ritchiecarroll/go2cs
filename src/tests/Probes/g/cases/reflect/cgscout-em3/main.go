package main

import (
	"fmt"
	"reflect"
)

type Any interface{}
type Rd interface{ String() string }
type Rd2 Rd
type S struct{ N int }

func (s S) String() string { return fmt.Sprint("S", s.N) }

type holder struct {
	A Any
	R Rd2
	L []Any
	M map[Any]Any
	P *Any
	C chan Any
	F func(Any) Any
	X any
}

func viaGeneric[T any]() reflect.Type { return reflect.TypeFor[T]() }
func viaPtr[T any]() reflect.Type     { return reflect.TypeOf((*T)(nil)).Elem() }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	ht := reflect.TypeFor[holder]()
	ft, _ := ht.FieldByName("F")
	field := func(n string) reflect.Type { f, _ := ht.FieldByName(n); return f.Type }
	named := []struct {
		n string
		t reflect.Type
	}{
		{"typefor", reflect.TypeFor[Any]()}, {"generic", viaGeneric[Any]()}, {"ptr", viaPtr[Any]()}, {"nilptr", reflect.TypeOf((*Any)(nil)).Elem()},
		{"field", field("A")}, {"elemL", field("L").Elem()}, {"keyM", field("M").Key()}, {"elemM", field("M").Elem()}, {"elemP", field("P").Elem()}, {"elemC", field("C").Elem()},
		{"in", ft.Type.In(0)}, {"out", ft.Type.Out(0)}, {"any", field("X")},
		{"rdtypefor", reflect.TypeFor[Rd2]()}, {"rdfield", field("R")}, {"rdgeneric", viaGeneric[Rd2]()},
	}
	v := reflect.ValueOf(S{7})
	for _, c := range named {
		t := c.t
		try(c.n+" name", func() any { return fmt.Sprint(t, " ", t.Name(), " ", t.Kind(), " ", t.NumMethod()) })
		try(c.n+" ask", func() any {
			return fmt.Sprint(v.Type().AssignableTo(t), v.Type().Implements(t), v.CanConvert(t), t.AssignableTo(reflect.TypeFor[any]()), reflect.TypeFor[any]().AssignableTo(t), t.Implements(t))
		})
		try(c.n+" convert", func() any { w := v.Convert(t); return fmt.Sprint(w.Kind(), " ", w.Elem().Kind(), " ", w) })
		try(c.n+" new", func() any { p := reflect.New(t).Elem(); p.Set(v); return fmt.Sprint(p, " ", p.Elem().Type()) })
		try(c.n+" set2", func() any {
			p, q := reflect.New(t).Elem(), reflect.New(t).Elem()
			p.Set(v)
			q.Set(p)
			p.Set(reflect.Zero(t))
			return fmt.Sprint(q, " ", p.IsNil())
		})
		try(c.n+" map", func() any {
			m := reflect.MakeMap(reflect.MapOf(t, t))
			m.SetMapIndex(v, v)
			return fmt.Sprint(m.Len(), " ", m.MapIndex(v), " ", m.MapKeys()[0])
		})
		try(c.n+" slice", func() any {
			s := reflect.MakeSlice(reflect.SliceOf(t), 1, 2)
			s = reflect.Append(s, v)
			s.Index(0).Set(v)
			return s
		})
		try(c.n+" chan", func() any {
			s := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
			s.Send(v)
			r, ok := s.Recv()
			return fmt.Sprint(r, ok)
		})
		try(c.n+" array", func() any { a := reflect.New(reflect.ArrayOf(2, t)).Elem(); a.Index(1).Set(v); return a.Index(1) })
		try(c.n+" func", func() any {
			f := reflect.MakeFunc(reflect.FuncOf([]reflect.Type{t}, []reflect.Type{t}, false), func(a []reflect.Value) []reflect.Value { return a })
			return f.Call([]reflect.Value{v})[0]
		})
		try(c.n+" typed", func() any {
			p := reflect.New(t)
			p.Elem().Set(v)
			if a, ok := p.Interface().(*Any); ok {
				return fmt.Sprint("*Any ", *a)
			}
			_, isRd := p.Interface().(*Rd2)
			return fmt.Sprint(p.Type(), " ", isRd)
		})
	}
	var h holder
	r := reflect.ValueOf(&h).Elem()
	try("holder", func() any {
		r.Field(0).Set(v)
		r.Field(0).Set(v.Convert(r.Field(0).Type()))
		r.Field(1).Set(v)
		r.Field(1).Set(v.Convert(r.Field(1).Type()))
		r.Field(2).Set(reflect.Append(r.Field(2), v))
		r.Field(3).Set(reflect.MakeMap(r.Field(3).Type()))
		r.Field(3).SetMapIndex(v, v)
		r.Field(4).Set(reflect.New(r.Field(4).Type().Elem()))
		r.Field(4).Elem().Set(v)
		return fmt.Sprint(h.A, h.R, h.L, h.M, *h.P)
	})
}
