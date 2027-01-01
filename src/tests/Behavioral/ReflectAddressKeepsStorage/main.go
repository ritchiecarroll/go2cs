// The pointers that reflect.Value gives, by Pointer, UnsafePointer and UnsafeAddr, name the storage of the value: they are equal
// to the program's own pointer and to one made from its number, and a write through them is seen in the variable. That the pointer
// alone does not keep the variable is an entry in docs/KnownIssues.md; the program keeps each variable in use.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type pair struct{ A, B int }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("the numbers", func() any {
		x := pair{1, 2}
		v := reflect.ValueOf(&x).Elem()
		f := v.Field(1)
		same := []bool{
			uintptr(unsafe.Pointer(f.UnsafeAddr())) == f.UnsafeAddr(),
			unsafe.Pointer(f.UnsafeAddr()) == unsafe.Pointer(&x.B),
			uintptr(unsafe.Pointer(v.Addr().Pointer())) == v.Addr().Pointer(),
			unsafe.Pointer(v.Addr().Pointer()) == unsafe.Pointer(&x),
			f.UnsafeAddr()-v.UnsafeAddr() == unsafe.Offsetof(x.B),
		}
		*(*int)(unsafe.Pointer(f.UnsafeAddr())) = 20
		reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().SetInt(21)
		return fmt.Sprint(same, x)
	})
	try("unexported through its offset", func() any {
		x := struct {
			a int
			b string
		}{1, "b"}
		v := reflect.ValueOf(&x).Elem()
		sf := v.Type().Field(1)
		p := unsafe.Pointer(uintptr(unsafe.Pointer(v.UnsafeAddr())) + sf.Offset)
		reflect.NewAt(sf.Type, p).Elem().SetString("c")
		return fmt.Sprint(x)
	})
	try("a slice and a map", func() any {
		s := []int{4, 5}
		m := map[int]int{1: 1}
		first := (*int)(unsafe.Pointer(reflect.ValueOf(s).Pointer()))
		*first = 6
		return fmt.Sprint(s, first == &s[0], uintptr(unsafe.Pointer(reflect.ValueOf(m).Pointer())) == reflect.ValueOf(m).Pointer())
	})
	try("moved by unsafe.Add, against the variable's number", func() any {
		var x [4]int32
		number := uintptr(unsafe.Pointer(&x))
		q := (*int32)(unsafe.Pointer(number + 4))
		v := reflect.ValueOf(&x).Elem()
		same := []bool{}
		for _, p := range []*int32{
			(*int32)(unsafe.Add(v.Index(3).Addr().UnsafePointer(), -8)),
			(*int32)(unsafe.Add(unsafe.Pointer(v.Index(3).Addr().Pointer()), -8)),
			(*int32)(unsafe.Add(v.Addr().UnsafePointer(), 4)),
		} {
			same = append(same, p == q, map[*int32]bool{p: true}[q], unsafe.Pointer(p) == unsafe.Pointer(q),
				map[unsafe.Pointer]bool{unsafe.Pointer(p): true}[unsafe.Pointer(q)])
		}
		return fmt.Sprint(same)
	})
	try("nil", func() any {
		var p *pair
		return unsafe.Pointer(reflect.ValueOf(p).Pointer()) == nil
	})
	try("not addressable", func() any {
		return unsafe.Pointer(reflect.ValueOf(1).UnsafeAddr())
	})
	refusals()
}

type named string

// refusals asks a value of every kind for its pointer, by each of the three ways. The kinds that have none are refused under
// the name of the method that the source calls.
func refusals() {
	x := pair{1, 2}
	var held any = 1
	values := []reflect.Value{
		{}, reflect.ValueOf(true), reflect.ValueOf(7), reflect.ValueOf(int8(7)), reflect.ValueOf(int16(7)), reflect.ValueOf(int32(7)),
		reflect.ValueOf(int64(7)), reflect.ValueOf(uint(7)), reflect.ValueOf(uint8(7)), reflect.ValueOf(uint16(7)), reflect.ValueOf(uint32(7)),
		reflect.ValueOf(uint64(7)), reflect.ValueOf(uintptr(7)), reflect.ValueOf(float32(7)), reflect.ValueOf(7.5), reflect.ValueOf(complex64(7)),
		reflect.ValueOf(7i), reflect.ValueOf([2]int{1, 2}), reflect.ValueOf(make(chan int)), reflect.ValueOf(main), reflect.ValueOf(&held).Elem(),
		reflect.ValueOf(map[int]int{1: 1}), reflect.ValueOf(&x), reflect.ValueOf([]int{1}), reflect.ValueOf("s"), reflect.ValueOf(x),
		reflect.ValueOf(unsafe.Pointer(&x)), reflect.ValueOf(named("n")), reflect.ValueOf(&x).Elem().Field(0),
		reflect.ValueOf((chan int)(nil)), reflect.ValueOf((func())(nil)), reflect.ValueOf(map[int]int(nil)), reflect.ValueOf([]int(nil)),
		reflect.ValueOf(unsafe.Pointer(nil)),
	}
	for _, v := range values {
		kind := v.Kind().String()
		try(kind+" Pointer", func() any { return v.Pointer() != 0 })
		try(kind+" UnsafePointer", func() any { return v.UnsafePointer() != nil })
		try(kind+" unsafe.Pointer(Pointer)", func() any { return unsafe.Pointer(v.Pointer()) != nil })
	}
}
