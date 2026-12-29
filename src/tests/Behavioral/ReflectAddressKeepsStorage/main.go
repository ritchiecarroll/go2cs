// The pointer that reflect.Value.UnsafePointer gives keeps what it points at, also after the reflect.Value is gone. As a number
// alone it held nothing: after a collection a write was lost and nothing said so. (unsafe.Pointer(v.Pointer()) and
// unsafe.Pointer(v.UnsafeAddr()) are such numbers still: an entry in docs/KnownIssues.md.)
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type pair struct{ A, B int }

type rec struct {
	N    int
	Name string
}

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

var sink any

// churn collects, with allocations around it, so that memory nothing holds is taken again.
func churn() {
	for i := 0; i < 2000; i++ {
		x := new([8]int)
		x[0] = -1
		sink = x
	}
	sink = nil
	runtime.GC()
	runtime.GC()
}

// held puts x into a new variable made by reflect and keeps only the pointer.
func held[T any](x T) unsafe.Pointer {
	v := reflect.New(reflect.TypeOf(x))
	v.Elem().Set(reflect.ValueOf(x))
	return v.UnsafePointer()
}

func heldField[T any](x T, i int) unsafe.Pointer {
	v := reflect.New(reflect.TypeOf(x))
	v.Elem().Set(reflect.ValueOf(x))
	return v.Elem().Field(i).Addr().UnsafePointer()
}

// array is the header of a new array of n strings, as a JSON decoder grows a slice.
func array(n int) sliceHeader {
	a := reflect.New(reflect.ArrayOf(n, reflect.TypeOf("")))
	return sliceHeader{data: a.UnsafePointer(), len: 0, cap: n}
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("write through", func() any {
		p := held(pair{})
		churn()
		(*pair)(p).A = 13
		var keep [64]*pair
		for i := range keep {
			keep[i] = &pair{i, i}
		}
		(*pair)(p).B = 14
		changed := 0
		for i := range keep {
			if keep[i].A != i || keep[i].B != i {
				changed++
			}
		}
		return fmt.Sprint(*(*pair)(p), " changed=", changed)
	})
	try("read a struct with a string", func() any {
		p := held(rec{9, "nine"})
		churn()
		return *(*rec)(p)
	})
	try("read a field by its address", func() any {
		p := heldField(pair{0, 10}, 1)
		churn()
		return *(*int)(p)
	})
	try("read a string field by its address", func() any {
		p := heldField(rec{0, "eleven"}, 1)
		churn()
		return *(*string)(p)
	})
	try("grow a slice by its header", func() any {
		var s []string
		h := array(3)
		churn()
		*(*sliceHeader)(unsafe.Pointer(&s)) = h
		s = append(s, "a", "b")
		return fmt.Sprint(s, len(s), cap(s))
	})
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
