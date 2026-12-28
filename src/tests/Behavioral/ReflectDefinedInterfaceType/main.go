// ReflectDefinedInterfaceType guards reflect's use of the TYPE of a defined type over an interface: `type Any interface{}`,
// `type Rd2 Rd`, a chain of two, one over error, and the same from another package. The converter writes such a type as an
// alias of the interface and describes it by a carrier that no value is ever of. reflect.New, Zero, MakeSlice, MakeMap,
// MakeChan, MakeFunc, ArrayOf and Convert took the carrier for the type of the storage, so reflect.New(field.Type) refused
// every value, and the type's method set was empty. Each value also keeps the type's own name. Generic code
// that reads reflect.TypeFor[T]() gets back the pointer it made, `p.Interface().(*T)`. A field `P *Any` does not take one (Known
// issues), so that is not here.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"go2cs/ReflectDefinedInterfaceType/lib"
)

type Any interface{}

type Any2 any

type Any3 Any2

type Rd interface{ Read() string }

type Rd2 Rd

type Rd3 Rd2

type Err error

type file struct{ s string }

func (f file) Read() string { return "file " + f.s }

type ptrFile struct{ n int }

func (p *ptrFile) Read() string { p.n++; return fmt.Sprint("ptr ", p.n) }

type rec struct {
	A   Any
	B   Any2
	C   Any3
	R   Rd2
	R3  Rd3
	E   Err
	L   lib.Any
	LR  lib.Rd2
	M   map[string]Any
	S   []Any
	P   *Any
	Arr [2]Any
	F   func(Any) Rd2
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

// fields makes a value of each interface field's type and stores in it.
func fields() {
	t := reflect.TypeFor[rec]()
	for i := range 8 {
		ft := t.Field(i).Type
		fmt.Println(ft, ft.Name(), ft.Kind(), ft.NumMethod(), ft == t.Field(i).Type)
		for _, v := range []any{7, "s", file{"f"}, &ptrFile{}, errors.New("e"), []int{1}} {
			vt := reflect.TypeOf(v)
			fmt.Print(" ", vt, " ", vt.AssignableTo(ft), vt.Implements(ft), vt.ConvertibleTo(ft))
			try(" set", func() {
				p := reflect.New(ft)
				p.Elem().Set(reflect.ValueOf(v))
				e := p.Elem()
				fmt.Print(" ", e.Kind(), " ", e.Type() == ft, " ", e.IsNil(), " ", e.Elem().Type(), " ", e.NumMethod())
				e.SetZero()
				fmt.Print(" ", e.IsNil())
			})
			try(" convert", func() {
				c := reflect.ValueOf(v).Convert(ft)
				fmt.Print(" ", c.Type() == ft, " ", c.Elem().Type())
			})
			fmt.Println()
		}
	}
}

func composites() {
	t := reflect.TypeFor[rec]()
	at, rt := t.Field(0).Type, t.Field(3).Type
	try("map", func() {
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeFor[string](), at))
		m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(5))
		fmt.Println(m.Len(), m.MapIndex(reflect.ValueOf("k")), m.Interface().(map[string]Any)["k"])
	})
	try("mapkey", func() {
		m := reflect.MakeMap(reflect.MapOf(at, reflect.TypeFor[int]()))
		m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(5))
		m.SetMapIndex(reflect.ValueOf(2), reflect.ValueOf(6))
		fmt.Println(m.Len(), m.Interface().(map[Any]int)[2])
	})
	try("slice", func() {
		s := reflect.MakeSlice(reflect.SliceOf(at), 1, 4)
		s.Index(0).Set(reflect.ValueOf("x"))
		s = reflect.Append(s, reflect.ValueOf(3))
		fmt.Println(s.Len(), s, s.Interface().([]Any)[1], s.Index(0).Kind())
		rs := reflect.MakeSlice(reflect.SliceOf(rt), 0, 1)
		rs = reflect.Append(rs, reflect.ValueOf(file{"in slice"}))
		fmt.Println(rs.Interface().([]Rd2)[0].Read())
	})
	try("array", func() {
		a := reflect.New(reflect.ArrayOf(2, at)).Elem()
		a.Index(1).Set(reflect.ValueOf(1.5))
		fmt.Println(a.Len(), a, a.Interface().([2]Any)[1])
	})
	try("chan", func() {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, at), 1)
		c.Send(reflect.ValueOf(9))
		v, ok := c.Recv()
		fmt.Println(v, ok)
	})
	try("func", func() {
		ft := reflect.FuncOf([]reflect.Type{at}, []reflect.Type{rt}, false)
		f := reflect.MakeFunc(ft, func(in []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(file{fmt.Sprint(in[0])}).Convert(rt)}
		})
		fmt.Println(f.Call([]reflect.Value{reflect.ValueOf(8)})[0].Interface().(Rd).Read())
		fmt.Println(f.Interface().(func(Any) Rd2)(1).Read())
	})
	try("funcfield", func() {
		f := reflect.MakeFunc(t.Field(12).Type, func(in []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(file{"made"}).Convert(rt)}
		})
		r := rec{}
		reflect.ValueOf(&r).Elem().Field(12).Set(f)
		fmt.Println(r.F(nil).Read())
	})
	try("ptr", func() {
		p := reflect.New(at)
		p.Elem().Set(reflect.ValueOf(4))
		q := p.Interface().(*Any)
		fmt.Println(*q)
		*q = "through"
		fmt.Println(p.Elem())
	})
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func set[T any](v any) {
	try("set", func() {
		p := reflect.New(reflect.TypeFor[T]())
		p.Elem().Set(reflect.ValueOf(v))
		fmt.Println(*p.Interface().(*T))
	})
}

// kind says which type over T a value is of.
func kind[T any](v any) string {
	_ = reflect.TypeFor[T]()
	if _, ok := v.(map[string]T); ok {
		return "map"
	}
	switch v := v.(type) {
	case *T:
		return fmt.Sprint("pointer ", *v)
	case []T:
		return fmt.Sprint("slice ", len(v))
	case func(T) T:
		return fmt.Sprint("func ", v == nil)
	}
	return "other"
}

func kinds() {
	at := reflect.TypeFor[rec]().Field(0).Type
	fmt.Println(kind[Any](reflect.New(at).Interface()), kind[Any](reflect.MakeSlice(reflect.SliceOf(at), 2, 2).Interface()),
		kind[Any](reflect.MakeMap(reflect.MapOf(reflect.TypeFor[string](), at)).Interface()),
		kind[Any](reflect.Zero(reflect.FuncOf([]reflect.Type{at}, []reflect.Type{at}, false)).Interface()),
		kind[int](reflect.New(at).Interface()), kind[int](new(int)), kind[Rd2]([]Rd2{nil}))
}

// fill stores in every field of a struct the way a decoder does.
func fill() {
	r := rec{}
	rv := reflect.ValueOf(&r).Elem()
	for i := range 3 {
		n := reflect.New(rv.Field(i).Type()).Elem()
		n.Set(reflect.ValueOf(i))
		rv.Field(i).Set(n)
	}
	n := reflect.New(rv.Field(3).Type()).Elem()
	n.Set(reflect.ValueOf(&ptrFile{}))
	rv.Field(3).Set(n)
	fmt.Println(r.A, r.B, r.C, r.R.Read(), r.R.Read())
	fmt.Println(reflect.Zero(rv.Field(0).Type()).IsNil(), reflect.Zero(rv.Field(3).Type()).IsNil())
	m, ok := rv.Field(3).Type().MethodByName("Read")
	fmt.Println(m.Name, m.Type, ok, rv.Field(4).Type().Method(0).Name)
	fmt.Println(n.Method(0).Call(nil)[0], n.MethodByName("Read").Call(nil)[0])
	fmt.Println(rv.Field(0).Type().AssignableTo(rv.Field(1).Type()), rv.Field(3).Type().AssignableTo(rv.Field(0).Type()),
		rv.Field(0).Type().AssignableTo(rv.Field(3).Type()), rv.Field(3).Type().Implements(reflect.TypeFor[Rd]()),
		reflect.TypeFor[Rd]().AssignableTo(rv.Field(3).Type()), rv.Field(3).Type().ConvertibleTo(rv.Field(4).Type()),
		rv.Field(0).Type() == rv.Field(1).Type(), rv.Field(3).Type() == rv.Field(4).Type())
}

func main() {
	fields()
	composites()
	fill()
	fmt.Println(typeOf[Any](), typeOf[Rd2](), typeOf[lib.Any]())
	set[Any](1)
	set[Rd2](file{"generic"})
	set[Rd2](1)
	set[lib.Any]("lib")
	kinds()
}
