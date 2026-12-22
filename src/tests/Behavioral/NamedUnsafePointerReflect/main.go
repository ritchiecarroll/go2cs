package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

// A type defined as unsafe.Pointer reflects as Kind UnsafePointer, and fmt prints it as the pointer.
type UP unsafe.Pointer
type UQ unsafe.Pointer

type holder struct {
	N  int
	P  UP
	Up unsafe.Pointer
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n := 7
	u := unsafe.Pointer(&n)
	upT := reflect.TypeOf(UP(nil))
	try("typeof kind", func() string { return fmt.Sprint(upT.Kind(), " ", upT, " ", upT.Name(), " ", upT.Size()) })
	try("comparable", func() string { return fmt.Sprint(upT.Comparable(), upT.Align(), upT.PkgPath()) })
	try("valueof kind", func() string { return fmt.Sprint(reflect.ValueOf(UP(u)).Kind()) })
	try("convertible", func() string {
		return fmt.Sprint(reflect.TypeOf(u).ConvertibleTo(upT), upT.ConvertibleTo(reflect.TypeOf(u)), upT.ConvertibleTo(reflect.TypeOf(UQ(nil))), reflect.TypeOf(u).AssignableTo(upT), upT.AssignableTo(reflect.TypeOf(UQ(nil))))
	})
	try("convert kind", func() string { return fmt.Sprint(reflect.ValueOf(u).Convert(upT).Kind()) })
	try("convert value", func() string { return fmt.Sprint(reflect.ValueOf(u).Convert(upT).Interface().(UP) == UP(u)) })
	try("convert back", func() string {
		return fmt.Sprint(reflect.ValueOf(UP(u)).Convert(reflect.TypeOf(u)).Interface().(unsafe.Pointer) == u)
	})
	try("convert sibling", func() string {
		return fmt.Sprint(reflect.ValueOf(UP(u)).Convert(reflect.TypeOf(UQ(nil))).Interface().(UQ) == UQ(u))
	})
	try("convert nil", func() string {
		v := reflect.ValueOf(unsafe.Pointer(nil)).Convert(upT)
		return fmt.Sprint(v.Kind(), v.IsNil(), v.IsZero(), v.Type())
	})
	try("unsafepointer", func() string { return fmt.Sprint(reflect.ValueOf(UP(u)).UnsafePointer() == u) })
	try("pointer", func() string { return fmt.Sprint(reflect.ValueOf(UP(u)).Pointer() == uintptr(u)) })
	try("isnil", func() string {
		return fmt.Sprint(reflect.ValueOf(UP(u)).IsNil(), reflect.ValueOf(UP(nil)).IsNil(), reflect.ValueOf(UP(u)).IsZero(), reflect.ValueOf(UP(nil)).IsZero())
	})
	try("zero", func() string {
		z := reflect.Zero(upT)
		return fmt.Sprint(z.Kind(), z.IsNil(), z.Interface().(UP) == nil)
	})
	try("new", func() string {
		p := reflect.New(upT)
		p.Elem().Set(reflect.ValueOf(UP(u)))
		return fmt.Sprint(p.Elem().Kind(), *p.Interface().(*UP) == UP(u))
	})
	try("new set raw", func() string {
		p := reflect.New(upT)
		p.Elem().Set(reflect.ValueOf(u))
		return fmt.Sprint(*p.Interface().(*UP) == UP(u))
	})
	try("new setpointer", func() string {
		p := reflect.New(upT)
		p.Elem().SetPointer(u)
		return fmt.Sprint(*p.Interface().(*UP) == UP(u))
	})
	try("new raw setpointer", func() string {
		p := reflect.New(reflect.TypeOf(u)).Elem()
		p.SetPointer(u)
		return fmt.Sprint(p.UnsafePointer() == u)
	})
	try("new raw set", func() string {
		p := reflect.New(reflect.TypeOf(u)).Elem()
		p.Set(reflect.ValueOf(u))
		return fmt.Sprint(p.UnsafePointer() == u, p.Interface().(unsafe.Pointer) == u)
	})
	try("field", func() string {
		h := holder{1, UP(u), u}
		v := reflect.ValueOf(&h).Elem()
		s := fmt.Sprint(v.Field(1).Kind(), v.Field(1).UnsafePointer() == u, v.Field(2).UnsafePointer() == u, v.Field(1).IsNil())
		v.Field(1).SetZero()
		return s + fmt.Sprint(h.P == nil, v.Field(1).IsNil())
	})
	try("field setpointer", func() string {
		h := holder{}
		v := reflect.ValueOf(&h).Elem()
		v.Field(2).SetPointer(u)
		return fmt.Sprint(h.Up == u)
	})
	try("field named setpointer", func() string {
		h := holder{}
		v := reflect.ValueOf(&h).Elem()
		v.Field(1).SetPointer(u)
		return fmt.Sprint(h.P == UP(u))
	})
	try("deepequal", func() string {
		m := 7
		return fmt.Sprint(reflect.DeepEqual(UP(u), UP(u)), reflect.DeepEqual(UP(u), UP(&m)), reflect.DeepEqual(holder{1, UP(u), u}, holder{1, UP(u), u}), reflect.DeepEqual(holder{1, UP(u), u}, holder{1, UP(&m), u}))
	})
	try("value equal", func() string {
		m := 7
		return fmt.Sprint(reflect.ValueOf(UP(u)).Equal(reflect.ValueOf(UP(u))), reflect.ValueOf(UP(u)).Equal(reflect.ValueOf(UP(&m))))
	})
	try("printf v", func() string {
		return fmt.Sprint(fmt.Sprintf("%v", UP(u)) == fmt.Sprintf("%v", u), fmt.Sprintf("%p", UP(u)) == fmt.Sprintf("%p", u), fmt.Sprintf("%x", UP(u)) == fmt.Sprintf("%x", uintptr(u)))
	})
	try("printf nil", func() string { return fmt.Sprintf("%v %p %+v", UP(nil), UP(nil), holder{}) })
	try("printf plus sharp", func() string {
		return fmt.Sprint(fmt.Sprintf("%#v", UP(u)) == fmt.Sprintf("(main.UP)(%#x)", uintptr(u)))
	})
	try("map key", func() string {
		m := map[UP]int{UP(u): 5}
		return fmt.Sprint(m[UP(u)], reflect.ValueOf(m).MapIndex(reflect.ValueOf(UP(u))), reflect.ValueOf(m).MapKeys()[0].Kind())
	})
	try("slice of", func() string {
		s := reflect.MakeSlice(reflect.SliceOf(upT), 2, 2)
		return fmt.Sprint(s.Index(0).Kind(), s.Index(0).IsNil(), s.Type())
	})
	try("make func", func() string {
		f := func(p UP) UP { return p }
		r := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(UP(u))})
		return fmt.Sprint(r[0].Kind(), r[0].Interface().(UP) == UP(u))
	})
	try("set through fields", func() string {
		h := holder{}
		v := reflect.ValueOf(&h).Elem()
		v.Field(1).Set(reflect.ValueOf(UP(u)))
		v.Field(2).Set(reflect.ValueOf(u))
		return fmt.Sprint(h.P == UP(u), h.Up == u)
	})
	try("set nil", func() string {
		h := holder{P: UP(u), Up: u}
		v := reflect.ValueOf(&h).Elem()
		v.Field(1).SetPointer(nil)
		v.Field(2).SetPointer(nil)
		return fmt.Sprint(h.P == nil, h.Up == nil)
	})
	try("setpointer on an int", func() string {
		x := 1
		reflect.ValueOf(&x).Elem().SetPointer(u)
		return "set"
	})
	try("setpointer unaddressable", func() string {
		reflect.ValueOf(UP(u)).SetPointer(u)
		return "set"
	})
	try("type switch", func() string {
		var a any = UP(u)
		switch v := a.(type) {
		case unsafe.Pointer:
			return "unsafe.Pointer"
		case UP:
			return fmt.Sprint("UP ", *(*int)(v))
		}
		return "neither"
	})
	try("a struct of one unsafe.Pointer stays a struct", func() string {
		type one struct{ U unsafe.Pointer }
		return fmt.Sprint(reflect.TypeOf(one{}).Kind(), reflect.TypeOf(one{}).NumField())
	})
	try("array and map of", func() string {
		t := reflect.ArrayOf(2, upT)
		m := reflect.MakeMap(reflect.MapOf(upT, reflect.TypeOf(0)))
		m.SetMapIndex(reflect.ValueOf(UP(u)), reflect.ValueOf(9))
		return fmt.Sprint(t, t.Size(), " ", m.Type(), m.Interface().(map[UP]int)[UP(u)])
	})
	try("a pointer variable's address, read back", func() string {
		pk := &n
		g := reflect.ValueOf(unsafe.Pointer(&pk)).UnsafePointer()
		h := reflect.ValueOf(UP(&pk)).UnsafePointer()
		return fmt.Sprint(**(**int)(g), **(**int)(h), g == h)
	})
	try("the pointer inside, by address", func() string {
		m := 11
		p := UP(u)
		in := (*unsafe.Pointer)(unsafe.Pointer(&p))
		before := *(*int)(*in)
		*in = unsafe.Pointer(&m)
		h := holder{N: 1, P: UP(u)}
		at := (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.P)))
		held := *(*int)(*at)
		*at = unsafe.Pointer(&m)
		q := u
		out := (*UP)(unsafe.Pointer(&q))
		*out = UP(&m)
		return fmt.Sprint(before, *(*int)(p), held, *(*int)(h.P), *(*int)(q))
	})
	try("a cleanup whose argument holds the pointer", func() string {
		big := new([64]int)
		runtime.AddCleanup(big, func(UP) {}, UP(big))
		return "added"
	})
	try("a cleanup whose struct argument holds the pointer", func() string {
		big := new([64]int)
		runtime.AddCleanup(big, func(holder) {}, holder{P: UP(big)})
		return "added"
	})

	runTimePairs()
}
