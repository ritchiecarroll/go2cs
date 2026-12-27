package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type st struct {
	A int
	B string
	C *int
	d []byte
}
type flat struct {
	X int32
	Y [3]int16
}
type num int
type names []string
type fn func(int) int
type face interface{ Get() int }

func (n num) Get() int { return int(n) }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s PANIC %v\n", name, r)
		}
	}()
	fmt.Println(name, f())
}

// at reads one value back through the pointer that reflect gave.
func at[T any](p unsafe.Pointer) any { return *(*T)(p) }

func each[T any](name string, s []T) {
	v := reflect.ValueOf(s)
	try(name+" pointer", func() any {
		return []bool{v.Pointer() == uintptr(v.UnsafePointer()), v.UnsafePointer() == unsafe.Pointer(unsafe.SliceData(s)), v.Pointer() == 0, v.IsNil()}
	})
	if len(s) > 0 {
		try(name+" elem", func() any { return reflect.DeepEqual(at[T](v.UnsafePointer()), any(s[0])) })
		try(name+" number", func() any { return v.Pointer() == uintptr(unsafe.Pointer(&s[0])) })
		try(name+" newat number", func() any {
			e := reflect.NewAt(v.Type().Elem(), unsafe.Pointer(v.Pointer())).Elem()
			return reflect.DeepEqual(e.Interface(), any(s[0]))
		})
		try(name+" second", func() any {
			a, b := v.Index(len(s)-1).Addr(), v.Index(0).Addr()
			return a.Pointer()-b.Pointer() == uintptr(len(s)-1)*v.Type().Elem().Size()
		})
	}
	try(name+" newat", func() any {
		p := reflect.NewAt(v.Type().Elem(), v.UnsafePointer())
		if len(s) == 0 {
			return p.Type()
		}
		return fmt.Sprint(p.Type(), reflect.DeepEqual(p.Elem().Interface(), any(s[0])), p.UnsafePointer() == v.UnsafePointer())
	})
	try(name+" newat array", func() any {
		p := reflect.NewAt(reflect.ArrayOf(len(s), v.Type().Elem()), v.UnsafePointer())
		return fmt.Sprint(p.Type(), p.Elem().Len(), len(s) == 0 || reflect.DeepEqual(p.Elem().Index(len(s)-1).Interface(), any(s[len(s)-1])))
	})
	try(name+" sub", func() any {
		w := v.Slice(len(s)/2, len(s))
		return w.Pointer()-v.Pointer() == uintptr(len(s)/2)*v.Type().Elem().Size() || cap(s) == len(s)/2
	})
	runtime.KeepAlive(s)
}

func main() {
	x := 5
	each("int", []int{1, 2, 3})
	each("byte", []byte("abc"))
	each("string", []string{"a", "bb"})
	each("struct", []st{{A: 1, B: "b", C: &x}, {A: 2}})
	each("flat", []flat{{1, [3]int16{2, 3, 4}}, {5, [3]int16{6}}})
	each("pointer", []*int{&x, nil})
	each("any", []any{1, "s", nil})
	each("iface", []face{num(1), num(2)})
	each("slice", [][]int{{1}, nil, {2, 3}})
	each("map", []map[string]int{{"a": 1}, nil})
	each("array", [][2]string{{"p", "q"}, {"r"}})
	each("arrayflat", [][2]int32{{1, 2}, {3, 4}})
	each("bool", []bool{true, false})
	each("float", []float64{1.5, 2.5})
	each("named", names{"n"})
	each("empty int", []int{})
	each("empty string", []string{})
	each("empty struct type", []struct{}{{}, {}})
	each("empty cap", make([]st, 0, 4))
	each[int]("nil int", nil)
	each[*st]("nil pointers", nil)
	each("chan", []chan int{make(chan int, 1), nil})
	each("unsafe", []unsafe.Pointer{unsafe.Pointer(&x), nil})
}
