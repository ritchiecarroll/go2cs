package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type inner struct {
	S  string
	bs []byte
	m  map[string]int
}
type st struct {
	A  int
	B  string
	in inner
	C  *int
	f  func() int
	a  any
	ar [3]string
	ch chan int
}
type fn func(int) int

func add(n int) int { return n + 1 }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s PANIC %v\n", name, r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	x := 5
	s := &st{A: 1, B: "bee", in: inner{"s", []byte{1, 2}, map[string]int{"k": 3}}, C: &x, f: func() int { return 9 }, a: 7, ar: [3]string{"x", "y", "z"}, ch: make(chan int, 2)}
	v := reflect.ValueOf(s).Elem()
	// Every field, unexported ones too, by its address, by number and offset, and written through it.
	for i := range v.NumField() {
		f, t := v.Field(i), v.Type().Field(i)
		try("field "+t.Name, func() any {
			p := reflect.NewAt(t.Type, unsafe.Pointer(f.UnsafeAddr()))
			q := reflect.NewAt(t.Type, unsafe.Pointer(v.UnsafeAddr()+t.Offset))
			r := reflect.NewAt(t.Type, unsafe.Add(reflect.ValueOf(s).UnsafePointer(), t.Offset))
			return fmt.Sprint(p.Type(), p.Pointer() == q.Pointer(), q.Pointer() == r.Pointer(), f.UnsafeAddr()-v.UnsafeAddr() == t.Offset, p.Elem().IsZero())
		})
	}
	set := func(name string, val any) {
		try("set "+name, func() any {
			f := v.FieldByName(name)
			reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().Set(reflect.ValueOf(val))
			return "ok"
		})
	}
	set("in", inner{"new", nil, nil})
	set("a", "text")
	set("ar", [3]string{"1", "2", "3"})
	set("f", func() int { return 10 })
	fmt.Println(s.in, s.a, s.ar, s.f())
	try("nested", func() any {
		f := v.FieldByName("in").Field(1)
		*(*[]byte)(unsafe.Pointer(f.UnsafeAddr())) = []byte("deep")
		return string(s.in.bs)
	})

	m := map[string]int{"a": 1}
	vm := reflect.ValueOf(m)
	n := m
	try("map", func() any {
		return []bool{vm.Pointer() == reflect.ValueOf(n).Pointer(), vm.Pointer() == uintptr(vm.UnsafePointer()), vm.Pointer() != 0, reflect.ValueOf(map[string]int(nil)).Pointer() == 0, vm.Pointer() == reflect.ValueOf(map[string]int{}).Pointer()}
	})
	try("map newat", func() any {
		p := reflect.NewAt(vm.Type(), unsafe.Pointer(&m)).Elem()
		p.SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
		return len(m)
	})
	c := make(chan string, 1)
	vc := reflect.ValueOf(c)
	try("chan", func() any {
		return []bool{vc.Pointer() == uintptr(vc.UnsafePointer()), vc.Pointer() == reflect.ValueOf((<-chan string)(c)).Pointer(), reflect.ValueOf((chan int)(nil)).Pointer() == 0}
	})
	vf := reflect.ValueOf(add)
	try("func", func() any {
		return []bool{vf.Pointer() == uintptr(vf.UnsafePointer()), vf.Pointer() == reflect.ValueOf(fn(add)).Pointer(), reflect.ValueOf(fn(nil)).Pointer() == 0, runtime.FuncForPC(vf.Pointer()).Name() == "main.add"}
	})
	str := "a string"
	vs := reflect.ValueOf(str)
	try("string", func() any {
		return []bool{vs.Pointer() == uintptr(unsafe.Pointer(unsafe.StringData(str))), *(*byte)(vs.UnsafePointer()) == 'a', reflect.ValueOf("").Len() == 0}
	})
	try("string newat", func() any {
		p := reflect.NewAt(reflect.TypeFor[[8]byte](), vs.UnsafePointer())
		return string(p.Elem().Slice(2, 8).Bytes())
	})
	try("empty string", func() any { reflect.NewAt(reflect.TypeFor[byte](), reflect.ValueOf("").UnsafePointer()); return "ok" })

	vp := reflect.ValueOf(&x)
	try("pointer", func() any {
		p := reflect.NewAt(reflect.TypeFor[int](), vp.UnsafePointer())
		p.Elem().SetInt(6)
		return []any{x, p.Pointer() == vp.Pointer(), p.Interface() == any(&x)}
	})
	up := unsafe.Pointer(s)
	try("unsafe pointer", func() any {
		w := reflect.ValueOf(up)
		return []any{w.Pointer() == vpn(s), w.UnsafePointer() == up, reflect.NewAt(reflect.TypeFor[st](), w.UnsafePointer()).Interface() == any(s)}
	})
	try("nil pointers", func() any {
		return []any{reflect.ValueOf((*st)(nil)).Pointer(), reflect.NewAt(reflect.TypeFor[int](), nil).IsNil(), reflect.ValueOf(unsafe.Pointer(nil)).UnsafePointer() == nil}
	})
	// The slice header of a variable, by NewAt over it.
	ints := []int{1, 2, 3, 4}
	try("header", func() any {
		h := (*[3]uintptr)(unsafe.Pointer(&ints))
		return []any{h[1], h[2], h[0] == reflect.ValueOf(ints).Pointer()}
	})
	try("slice at", func() any {
		p := reflect.NewAt(reflect.TypeFor[[]int](), unsafe.Pointer(&ints)).Elem()
		p.Set(reflect.Append(p, reflect.ValueOf(5)))
		p.Index(0).SetInt(100)
		return ints
	})
	try("slice at", func() any {
		return reflect.SliceAt(reflect.TypeFor[int](), reflect.ValueOf(ints).UnsafePointer(), 3).Interface()
	})
	try("strings at", func() any {
		ss := []string{"q", "r", "s"}
		w := reflect.SliceAt(reflect.TypeFor[string](), reflect.ValueOf(ss).UnsafePointer(), 2)
		w.Index(1).SetString("R")
		return ss
	})
	try("walk", func() any {
		ss := []inner{{S: "0"}, {S: "1"}, {S: "2"}}
		b, r := reflect.ValueOf(ss).UnsafePointer(), ""
		for i := range ss {
			r += (*inner)(unsafe.Add(b, i*int(unsafe.Sizeof(ss[0])))).S
			r += reflect.NewAt(reflect.TypeFor[inner](), unsafe.Pointer(uintptr(b)+uintptr(i)*unsafe.Sizeof(ss[0]))).Elem().Field(0).String()
		}
		runtime.KeepAlive(ss)
		return r
	})
	runtime.KeepAlive(s)
}
func vpn(s *st) uintptr { return uintptr(unsafe.Pointer(s)) }
