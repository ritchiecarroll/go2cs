// A oneof (an interface field), a map field and a pointer field reached by offset and reflect.NewAt, as protobuf does.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer                { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) AsValueOf(t reflect.Type) reflect.Value { return reflect.NewAt(t, p.p) }
func (p pointer) AsIfaceOf(t reflect.Type) any           { return p.AsValueOf(t).Interface() }
func (p pointer) Int32Ptr() **int32                      { return (**int32)(p.p) }

type Enum int32
type isOne interface{ isOne() }
type oneA struct{ v int32 }
type oneB struct{ s string }

func (*oneA) isOne() {}
func (*oneB) isOne() {}

type sub struct{ id int64 }
type msg struct {
	n    int64
	one  isOne
	any  any
	m    map[string]*sub
	e    *Enum
	s    *sub
	tail int32
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	x := &msg{}
	p := pointer{unsafe.Pointer(x)}
	t := reflect.TypeOf(msg{})
	field := func(name string) (pointer, reflect.Type) {
		f, _ := t.FieldByName(name)
		return p.Apply(f.Offset), f.Type
	}
	try("01 past the interface fields", func() {
		q, _ := field("tail")
		*(*int32)(q.p) = 9
		e, _ := field("e")
		v := int32(3)
		*e.Int32Ptr() = &v
		fmt.Println("01", x.tail, *x.e)
	})
	try("02 a oneof by reflect", func() {
		q, ft := field("one")
		rv := q.AsValueOf(ft).Elem()
		fmt.Println("02", rv.IsNil(), rv.Kind(), rv.Type())
		rv.Set(reflect.ValueOf(&oneA{5}))
		fmt.Println("02", x.one.(*oneA).v, rv.IsNil(), rv.Elem().Type(), rv.Elem().Elem().Field(0).Int())
		x.one = &oneB{"b"}
		fmt.Println("02", rv.Elem().Type(), rv.Elem().Elem().Field(0).String())
		rv.Set(reflect.Zero(ft))
		fmt.Println("02", x.one == nil)
	})
	try("03 an empty interface by reflect", func() {
		q, ft := field("any")
		rv := q.AsValueOf(ft).Elem()
		rv.Set(reflect.ValueOf(42))
		fmt.Println("03", x.any, rv.Elem().Kind())
		ip := q.AsIfaceOf(ft).(*any)
		*ip = "s"
		fmt.Println("03", x.any)
	})
	try("04 a map by reflect", func() {
		q, ft := field("m")
		rv := q.AsValueOf(ft).Elem()
		fmt.Println("04", rv.IsNil(), rv.Len())
		rv.Set(reflect.MakeMap(ft))
		rv.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(&sub{7}))
		x.m["j"] = &sub{8}
		fmt.Println("04", len(x.m), x.m["k"].id, rv.Len(), rv.MapIndex(reflect.ValueOf("j")).Elem().Field(0).Int())
		mp := (*map[string]*sub)(q.p)
		(*mp)["l"] = &sub{9}
		delete(*mp, "k")
		fmt.Println("04", len(x.m), x.m["l"].id)
	})
	try("05 pointers by reflect", func() {
		q, ft := field("e")
		rv := q.AsValueOf(ft).Elem()
		fmt.Println("05", rv.Elem().Int(), rv.Type())
		rv.Set(reflect.New(ft.Elem()))
		rv.Elem().SetInt(6)
		fmt.Println("05", *x.e, **q.Int32Ptr())
		s, st := field("s")
		sv := s.AsValueOf(st).Elem()
		sv.Set(reflect.ValueOf(&sub{11}))
		fmt.Println("05", x.s.id, sv.Elem().Field(0).Int())
		got := s.AsIfaceOf(st).(**sub)
		*got = &sub{12}
		fmt.Println("05", x.s.id)
	})
}
