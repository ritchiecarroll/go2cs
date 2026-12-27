package main

import (
	"crypto"
	"fmt"
	"reflect"
)

// reflect makes and fills values of a defined interface type that it reads from a program's own types: `type Any interface{}`
// as a struct field, `type Named Namer` over an interface with methods, one of another package, and a type parameter's.
// Every value that the type holds in Go goes in and comes out, and the type's method set is the interface's.

type Any interface{}

type Namer interface{ Name() string }

type Named Namer

type user struct{ N int }

func (u user) Name() string { return fmt.Sprint("user", u.N) }

type record struct {
	A Any
	R Named
	K crypto.PublicKey
	P interface{}
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func try(what string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(" ", what, "PANIC", r)
		}
	}()
	fmt.Println(" ", what, f())
}

func uses(t reflect.Type, x any) {
	v := reflect.ValueOf(x)
	try("asks", func() any {
		empty := reflect.TypeFor[any]()
		return fmt.Sprint(t.Kind(), t.NumMethod(), v.Type().AssignableTo(t), v.Type().Implements(t), v.CanConvert(t), t.Implements(t), t.AssignableTo(empty), empty.AssignableTo(t))
	})
	try("new", func() any {
		p, q := reflect.New(t).Elem(), reflect.New(t).Elem()
		p.Set(v)
		q.Set(p)
		p.Set(reflect.Zero(t))
		return fmt.Sprint(q, " ", q.Elem().Type(), " ", p.IsNil(), " ", p.Type() == t)
	})
	try("convert", func() any { w := v.Convert(t); return fmt.Sprint(w.Kind(), " ", w.Elem().Kind(), " ", w) })
	try("map", func() any {
		m := reflect.MakeMap(reflect.MapOf(t, t))
		m.SetMapIndex(v, v)
		return fmt.Sprint(m.Len(), " ", m.MapIndex(v), " ", m.MapKeys()[0])
	})
	try("slice", func() any {
		s := reflect.Append(reflect.MakeSlice(reflect.SliceOf(t), 1, 2), v)
		s.Index(0).Set(v)
		return s
	})
	try("array", func() any { a := reflect.New(reflect.ArrayOf(2, t)).Elem(); a.Index(1).Set(v); return a.Index(1) })
	try("chan", func() any {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
		c.Send(v)
		r, ok := c.Recv()
		return fmt.Sprint(r, " ", ok)
	})
	try("func", func() any {
		f := reflect.MakeFunc(reflect.FuncOf([]reflect.Type{t}, []reflect.Type{t}, false), func(a []reflect.Value) []reflect.Value { return a })
		return f.Call([]reflect.Value{v})[0]
	})
	try("struct", func() any {
		s := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "F", Type: t, Tag: `k:"v"`}})).Elem()
		s.Field(0).Set(v)
		return fmt.Sprint(s, " ", s.Type().Field(0).Tag.Get("k"))
	})
}

func main() {
	rt := reflect.TypeFor[record]()
	for i := 0; i < rt.NumField(); i++ {
		fmt.Println(rt.Field(i).Name, rt.Field(i).Type, rt.Field(i).Type.Name())
		uses(rt.Field(i).Type, user{i})
	}
	fmt.Println("type parameter")
	uses(typeOf[Any](), 7)
	uses(typeOf[Named](), user{7})

	// What does not implement the interface stays refused.
	named := rt.Field(1).Type
	fmt.Println(reflect.TypeFor[int]().AssignableTo(named), reflect.TypeFor[int]().Implements(named), reflect.ValueOf(5).CanConvert(named), named.Method(0).Name)
	try("refused", func() any { reflect.New(named).Elem().Set(reflect.ValueOf(5)); return "stored" })

	// A type made from the field's type is the program's own, and keeps the field's name in a struct.
	s := reflect.MakeSlice(reflect.SliceOf(rt.Field(0).Type), 2, 2).Interface()
	_, own := s.([]Any)
	fmt.Println(own)
	st := reflect.StructOf([]reflect.StructField{{Name: "A", Type: rt.Field(0).Type}})
	plain := reflect.StructOf([]reflect.StructField{{Name: "A", Type: rt.Field(3).Type}})
	fmt.Println(st, st == reflect.TypeOf(struct{ A Any }{}), plain, plain == reflect.TypeOf(struct{ A interface{} }{}), st == plain)

	// The decoder's step: a new value of each field's type, filled and stored.
	var r record
	dst := reflect.ValueOf(&r).Elem()
	for i := 0; i < dst.NumField(); i++ {
		n := reflect.New(rt.Field(i).Type).Elem()
		n.Set(reflect.ValueOf(user{10 + i}))
		dst.Field(i).Set(n)
	}
	fmt.Println(r.A, r.R.Name(), r.K, r.P)
}
