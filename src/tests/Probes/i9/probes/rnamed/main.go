package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type namedMap map[string]int
type namedChan chan int
type namedSlice []int
type namedFunc func() int

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	m := map[string]int{"a": 1}
	c := make(chan int, 3)
	c <- 1
	try("set map", func() any { var v namedMap; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf(m)); v["s"] = 2; return m["s"] })
	try("set chan", func() any { var v namedChan; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf(c)); return len(v) })
	try("set slice", func() any { var v namedSlice; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf([]int{4})); return v[0] })
	try("set int into map", func() any { var v namedMap; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf(5)); return len(v) })
	try("set int into chan", func() any { var v namedChan; reflect.ValueOf(&v).Elem().Set(reflect.ValueOf(5)); return cap(v) })
	try("convert map", func() any { return reflect.ValueOf(m).Convert(reflect.TypeOf(namedMap{})).Interface().(namedMap)["a"] })
	try("convert chan", func() any { return len(reflect.ValueOf(c).Convert(reflect.TypeOf(namedChan(nil))).Interface().(namedChan)) })
	try("convert back", func() any { return reflect.ValueOf(namedMap(m)).Convert(reflect.TypeOf(m)).Interface().(map[string]int)["a"] })
	try("int to map", func() any { return reflect.TypeOf(5).ConvertibleTo(reflect.TypeOf(namedMap{})) })
	try("assignable", func() any {
		n, i := reflect.TypeOf(namedMap{}), reflect.TypeOf(5)
		return fmt.Sprint(reflect.TypeOf(m).AssignableTo(n), i.AssignableTo(n), n.AssignableTo(i), n.ConvertibleTo(i))
	})
	try("map value", func() any {
		o := map[string]namedMap{}
		reflect.ValueOf(o).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(m))
		return o["k"]["a"]
	})
	try("make", func() any { v := reflect.MakeMap(reflect.TypeOf(namedMap{})); v.SetMapIndex(reflect.ValueOf("z"), reflect.ValueOf(3)); return v.Interface().(namedMap)["z"] })
	try("make chan", func() any { return reflect.MakeChan(reflect.TypeOf(namedChan(nil)), 2).Interface().(namedChan) != nil })
	try("call", func() any { return reflect.ValueOf(func(v namedMap) int { return v["a"] }).Call([]reflect.Value{reflect.ValueOf(m)})[0].Int() })
	try("newat", func() any { return (*reflect.NewAt(reflect.TypeOf(namedMap{}), unsafe.Pointer(&m)).Interface().(*namedMap))["a"] })
	try("zero", func() any { return reflect.Zero(reflect.TypeOf(namedMap{})).IsNil() })
	try("sizes", func() any { return fmt.Sprint(reflect.TypeOf(namedMap{}).Size(), reflect.TypeOf(namedChan(nil)).Size(), reflect.TypeOf(struct{ M namedMap; N int8 }{}).Size()) })
	try("equal", func() any { return reflect.DeepEqual(namedMap{"a": 1}, namedMap{"a": 1}) })
}
