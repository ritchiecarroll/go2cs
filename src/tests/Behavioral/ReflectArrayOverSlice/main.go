// ReflectArrayOverSlice guards the address reflect gives for a slice, used as Go allows: its number given back as a pointer
// in one expression (unsafe.Pointer(v.Pointer()), with an offset too), and the pointer read as an array over the slice's
// elements, through reflect.NewAt and through (*[N]E)(p). Every read and write is of the slice's own elements. With go2cs
// 1.26.12.2 or earlier the number read zero and lost the write, and the array panicked or, over an element's address, read
// zeros. rows and longer (1.26.12.3 or earlier) are a struct's arrays of arrays, and a pointer to an array made longer again.
// moved takes an array in a struct over a slice's memory by unsafe.Add. places names one place of a struct by every kind of
// pointer. crew does it in a struct that holds a map.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type S struct {
	A int32
	B string
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			fmt.Println("PANIC", s[:min(len(s), 200)])
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func number[T any](name string, s []T, w T) {
	try(name+" number", func() {
		t := reflect.TypeFor[T]()
		p := reflect.NewAt(t, unsafe.Pointer(reflect.ValueOf(s).Pointer()))
		fmt.Println(p.Elem().Interface())
		p.Elem().Set(reflect.ValueOf(w))
		fmt.Println(s[0], p.Interface() == any(&s[0]))
	})
	try(name+" number, direct", func() {
		p := (*T)(unsafe.Pointer(reflect.ValueOf(s).Pointer()))
		fmt.Println(*p, p == &s[0])
	})
	try(name+" next", func() {
		p := (*T)(unsafe.Pointer(reflect.ValueOf(s).Pointer() + unsafe.Sizeof(s[0])))
		fmt.Println(*p, p == &s[1])
	})
	try(name+" pointer's number", func() {
		p := reflect.NewAt(reflect.TypeFor[T](), unsafe.Pointer(reflect.ValueOf(&s[1]).Pointer()))
		fmt.Println(p.Elem().Interface())
	})
	try(name+" UnsafeAddr", func() {
		p := reflect.NewAt(reflect.TypeFor[T](), unsafe.Pointer(reflect.ValueOf(s).Index(1).UnsafeAddr()))
		fmt.Println(p.Elem().Interface())
	})
}

func views(name string, s any, t reflect.Type, w any) {
	v := reflect.ValueOf(s)
	try(name+" pointer", func() {
		a := reflect.NewAt(t, v.UnsafePointer()).Elem()
		fmt.Println(a.Interface(), a.Len())
		a.Index(1).Set(reflect.ValueOf(w))
		fmt.Println(s)
	})
	try(name+" element", func() {
		a := reflect.NewAt(t, v.Index(1).Addr().UnsafePointer()).Elem()
		fmt.Println(a.Interface(), a.Len())
		a.Index(1).Set(reflect.ValueOf(w))
		fmt.Println(s)
	})
	try(name+" convert", func() {
		a := v.Slice(0, 2).Convert(reflect.PointerTo(t)).Elem()
		a.Index(0).Set(reflect.ValueOf(w))
		fmt.Println(s, a.Interface())
	})
	try(name+" array of the slice", func() {
		a := v.Slice(1, 3).Convert(t)
		fmt.Println(a.Interface())
	})
}

func main() {
	number("int", []int{1, 2, 3}, 9)
	number("byte", []byte{1, 2, 3}, 9)
	number("float", []float64{1, 2, 3}, 9)
	number("string", []string{"a", "b", "c"}, "z")
	number("struct", []S{{1, "a"}, {2, "b"}, {3, "c"}}, S{9, "z"})
	try("string's bytes", func() {
		s := "hello"
		p := reflect.NewAt(reflect.TypeFor[byte](), unsafe.Pointer(reflect.ValueOf(s).Pointer()))
		fmt.Println(p.Elem().Interface())
	})
	views("int", []int{1, 2, 3}, reflect.TypeOf([2]int{}), 9)
	views("byte", []byte{1, 2, 3}, reflect.TypeOf([2]byte{}), byte(9))
	views("string", []string{"a", "b", "c"}, reflect.TypeOf([2]string{}), "z")
	views("struct", []S{{1, "a"}, {2, "b"}, {3, "c"}}, reflect.TypeOf([2]S{}), S{9, "z"})
	x, y := 1, 2
	try("pointers", func() {
		s := []*int{&x, &y}
		a := reflect.NewAt(reflect.TypeOf([2]*int{}), reflect.ValueOf(s).UnsafePointer()).Elem()
		*a.Index(1).Interface().(*int) = 5
		fmt.Println(x, y)
	})
	try("TypeFor", func() {
		s := []int{1, 2, 3}
		t := reflect.TypeFor[[3]int]()
		fmt.Println(t, t.Len())
		fmt.Println(reflect.NewAt(t, reflect.ValueOf(s).UnsafePointer()).Elem().Interface())
	})
	try("ArrayOf", func() {
		s := []int{1, 2, 3}
		t := reflect.ArrayOf(3, reflect.TypeFor[int]())
		fmt.Println(reflect.NewAt(t, unsafe.Pointer(&s[0])).Elem().Interface())
	})
	try("direct", func() {
		s := []string{"a", "b"}
		p := (*[2]string)(unsafe.Pointer(&s[0]))
		p[1] = "q"
		q := (*[2]string)(reflect.ValueOf(s).UnsafePointer())
		q[0] = "r"
		fmt.Println(s, *p)
	})
	try("other length", func() {
		a := [4]int{1, 2, 3, 4}
		v := reflect.NewAt(reflect.TypeOf([2]int{}), unsafe.Pointer(&a)).Elem()
		fmt.Println(v.Interface(), v.Len())
		b := [4]string{"a", "b", "c", "d"}
		w := reflect.NewAt(reflect.TypeOf([2]string{}), unsafe.Pointer(&b)).Elem()
		fmt.Println(w.Interface(), w.Len())
		w.Set(reflect.ValueOf([2]string{"y", "z"}))
		fmt.Println(b)
	})
	try("named", func() {
		s := []string{"a", "b", "c"}
		v := reflect.NewAt(reflect.TypeOf(pair{}), reflect.ValueOf(s).Index(1).Addr().UnsafePointer())
		p := v.Interface().(*pair)
		p[1] = "q"
		fmt.Println(s, v.Type(), *p)
		n := []int{1, 2, 3}
		m := reflect.NewAt(reflect.TypeOf(ints{}), reflect.ValueOf(n).UnsafePointer()).Interface().(*ints)
		m[1] = 7
		fmt.Println(n, *m)
	})
	try("nested", func() {
		s := [][2]string{{"a", "b"}, {"c", "d"}, {"e", "f"}}
		v := reflect.NewAt(reflect.TypeOf([2][2]string{}), reflect.ValueOf(s).UnsafePointer()).Elem()
		v.Index(1).Index(0).SetString("q")
		fmt.Println(s, v.Interface())
		w := reflect.NewAt(reflect.TypeOf([2]string{}), reflect.ValueOf(s).UnsafePointer()).Elem()
		w.Index(1).SetString("r")
		fmt.Println(s, w.Interface())
		x := (*[2][2]string)(reflect.ValueOf(s).UnsafePointer())
		x[0][0] = "t"
		fmt.Println(s)
	})
	try("stepped", func() {
		s := []string{"a", "b", "c", "d"}
		p := unsafe.Add(reflect.ValueOf(s).UnsafePointer(), unsafe.Sizeof(s[0]))
		a := (*[2]string)(p)
		a[1] = "q"
		v := reflect.NewAt(reflect.TypeOf([2]string{}), p).Elem()
		v.Index(0).SetString("r")
		fmt.Println(s, *a, v.Interface())
		n := []int32{1, 2, 3, 4}
		p = unsafe.Add(reflect.ValueOf(n).UnsafePointer(), 4)
		b := (*[2]int32)(p)
		b[1] = 9
		v = reflect.NewAt(reflect.TypeOf([2]int32{}), p).Elem()
		v.Index(0).SetInt(8)
		fmt.Println(n, *b, v.Interface())
	})
	try("number", func() {
		s := []string{"a", "b", "c", "d"}
		a := (*[2]string)(unsafe.Pointer(reflect.ValueOf(s).Pointer()))
		a[1] = "q"
		v := reflect.NewAt(reflect.TypeOf([2]string{}), unsafe.Pointer(reflect.ValueOf(s).Pointer()+2*unsafe.Sizeof(s[0]))).Elem()
		v.Index(1).SetString("r")
		fmt.Println(s, *a, v.Interface())
		n := []int32{1, 2, 3, 4}
		b := (*[2]int32)(unsafe.Pointer(reflect.ValueOf(n).Pointer() + 4))
		b[1] = 9
		v = reflect.NewAt(reflect.TypeOf([2]int32{}), unsafe.Pointer(reflect.ValueOf(n).Pointer())).Elem()
		v.Index(0).SetInt(8)
		fmt.Println(n, *b, v.Interface())
		c := (*[1 << 20]int32)(unsafe.Pointer(reflect.ValueOf(n).Pointer()))[:4:4]
		c[3] = 5
		fmt.Println(n, c)
	})
	try("empty", func() {
		s := []string{}
		fmt.Println(reflect.NewAt(reflect.TypeOf([0]string{}), reflect.ValueOf(s).UnsafePointer()).Elem().Len())
		fmt.Println(reflect.NewAt(reflect.TypeOf([2]string{}), nil).IsNil())
	})
	try("field", func() {
		h := struct {
			N int
			A [3]string
		}{1, [3]string{"a", "b", "c"}}
		p := reflect.ValueOf(&h).Elem().Field(1).Index(1).Addr().UnsafePointer()
		v := reflect.NewAt(reflect.TypeOf([2]string{}), p).Elem()
		v.Index(1).SetString("z")
		fmt.Println(h, v.Interface())
	})
	try("laid", laid)
	try("rows", rows)
	try("longer", longer)
	try("moved", moved)
	try("places", places)
	try("crew", crew)
	try("named", named)
}

type pair [2]string
type ints [2]int
