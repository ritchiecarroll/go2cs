package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct{ typ, data unsafe.Pointer }

type UP unsafe.Pointer
type SU struct{ U unsafe.Pointer }
type pointer struct{ p unsafe.Pointer } // protobuf's internal/impl
type SUP struct{ U UP }
type Nest struct{ S SU }
type Two struct {
	U unsafe.Pointer
	N int
}
type SI struct{ N int }
type Named SU

func words(v any) eface { return *(*eface)(unsafe.Pointer(&v)) }
func put(h eface) any {
	var v any
	*(*eface)(unsafe.Pointer(&v)) = h
	return v
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

var one = 1

func shape[T any](name string, live, zero T, get func(T) unsafe.Pointer) {
	p := unsafe.Pointer(&one)
	try(name+" live word is nil", func() any { return words(live).data == nil })
	try(name+" zero word is nil", func() any { return words(zero).data == nil })
	try(name+" live round trip", func() any { return get(put(words(live)).(T)) == p })
	try(name+" zero round trip", func() any { return get(put(words(zero)).(T)) == nil })
	try(name+" live read as the type", func() any { w := words(live).data; return w != nil })
	try(name+" nil store over a live value", func() any {
		var v any = live
		*(*eface)(unsafe.Pointer(&v)) = words(zero)
		return get(v.(T)) == nil
	})
	try(name+" type kept", func() any { return fmt.Sprintf("%T", put(words(live))) })
}

func main() {
	p := unsafe.Pointer(&one)
	shape("unsafe.Pointer", p, nil, func(v unsafe.Pointer) unsafe.Pointer { return v })
	shape("UP", UP(p), nil, func(v UP) unsafe.Pointer { return unsafe.Pointer(v) })
	shape("SU", SU{p}, SU{}, func(v SU) unsafe.Pointer { return v.U })
	shape("pointer", pointer{p}, pointer{}, func(v pointer) unsafe.Pointer { return v.p })
	shape("SUP", SUP{UP(p)}, SUP{}, func(v SUP) unsafe.Pointer { return unsafe.Pointer(v.U) })
	shape("Nest", Nest{SU{p}}, Nest{}, func(v Nest) unsafe.Pointer { return v.S.U })
	shape("Named", Named{p}, Named{}, func(v Named) unsafe.Pointer { return v.U })
	shape("array", [1]unsafe.Pointer{p}, [1]unsafe.Pointer{}, func(v [1]unsafe.Pointer) unsafe.Pointer { return v[0] })
	try("Two live word is nil", func() any { return words(Two{p, 2}).data == nil })
	try("Two zero word is nil", func() any { return words(Two{}).data == nil })
	try("Two round trip", func() any { v := put(words(Two{p, 2})).(Two); return v.U == p && v.N == 2 })
	// The same constructor signature in reflect's conversions.
	up, su, si := reflect.TypeOf(p), reflect.TypeOf(SU{}), reflect.TypeOf(SI{})
	try("reflect kinds", func() any { return fmt.Sprint(su.Kind(), si.Kind(), reflect.TypeOf(UP(p)).Kind()) })
	try("reflect pointer to SU", func() any { return fmt.Sprint(up.AssignableTo(su), up.ConvertibleTo(su), su.ConvertibleTo(up)) })
	try("reflect int to SI", func() any { i := reflect.TypeOf(1); return fmt.Sprint(i.AssignableTo(si), i.ConvertibleTo(si), si.ConvertibleTo(i)) })
	try("reflect set SI from int", func() any { var s SI; reflect.ValueOf(&s).Elem().Set(reflect.ValueOf(5)); return s })
}
