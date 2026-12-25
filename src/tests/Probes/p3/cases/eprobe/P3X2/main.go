package main

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
)

type S struct {
	A [3]int
	P *[3]int
	L [][3]int
	M map[string][3]int
}

type key struct{}

func is3(label string, v any) {
	_, a := v.([3]int)
	_, b := v.([4]int)
	fmt.Println("arr", label, a, b)
}

func isS3(label string, v any) {
	_, a := v.([][3]int)
	_, b := v.([][4]int)
	fmt.Println("slice", label, a, b)
}

func isP3(label string, v any) {
	_, a := v.(*[3]int)
	_, b := v.(*[4]int)
	fmt.Println("ptr", label, a, b)
}

func isM3(label string, v any) {
	_, a := v.(map[string][3]int)
	_, b := v.(map[string][4]int)
	fmt.Println("map", label, a, b)
}

func isC3(label string, v any) {
	_, a := v.(chan [3]int)
	_, b := v.(chan [4]int)
	fmt.Println("chan", label, a, b)
}

func main() {
	t3 := reflect.TypeOf([3]int{})
	is3("Zero", reflect.Zero(t3).Interface())
	is3("New.Elem", reflect.New(t3).Elem().Interface())
	is3("ValueOf", reflect.ValueOf([3]int{1}).Interface())
	is3("Index", reflect.ValueOf([][3]int{{1}}).Index(0).Interface())
	is3("Field", reflect.ValueOf(S{}).Field(0).Interface())
	is3("FieldByName", reflect.ValueOf(S{}).FieldByName("A").Interface())
	is3("ArrayOf", reflect.New(reflect.ArrayOf(3, reflect.TypeOf(0))).Elem().Interface())
	is3("MapIndex", reflect.ValueOf(map[string][3]int{"a": {}}).MapIndex(reflect.ValueOf("a")).Interface())
	is3("Elem ptr", reflect.ValueOf(new([3]int)).Elem().Interface())
	v := reflect.New(t3).Elem()
	v.Index(0).SetInt(5)
	is3("Set", v.Interface())
	is3("Convert", reflect.ValueOf([]int{1, 2, 3}).Convert(t3).Interface())
	ch := make(chan [3]int, 1)
	ch <- [3]int{}
	rv, _ := reflect.ValueOf(ch).Recv()
	is3("Recv", rv.Interface())
	is3("arr Index", reflect.ValueOf([2][3]int{}).Index(1).Interface())

	ts := reflect.TypeOf([][3]int{})
	isS3("MakeSlice0", reflect.MakeSlice(ts, 0, 0).Interface())
	isS3("MakeSlice2", reflect.MakeSlice(ts, 2, 2).Interface())
	isS3("Zero", reflect.Zero(ts).Interface())
	isS3("SliceOf", reflect.MakeSlice(reflect.SliceOf(t3), 0, 0).Interface())
	isS3("Slice", reflect.ValueOf([][3]int{{1}, {2}}).Slice(0, 1).Interface())
	isS3("Slice empty", reflect.ValueOf([][3]int{{1}, {2}}).Slice(1, 1).Interface())
	isS3("Append", reflect.Append(reflect.Zero(ts), reflect.ValueOf([3]int{})).Interface())
	isS3("Field nil", reflect.ValueOf(S{}).Field(2).Interface())
	isS3("arr slice", reflect.ValueOf(&[4][3]int{}).Elem().Slice(0, 2).Interface())
	isS3("New.Elem", reflect.New(ts).Elem().Interface())

	tp := reflect.TypeOf((*[3]int)(nil))
	isP3("New", reflect.New(t3).Interface())
	isP3("Zero", reflect.Zero(tp).Interface())
	isP3("Addr", reflect.ValueOf(&S{}).Elem().Field(0).Addr().Interface())
	isP3("PointerTo", reflect.Zero(reflect.PointerTo(t3)).Interface())
	isP3("Field nil", reflect.ValueOf(S{}).Field(1).Interface())
	isP3("ValueOf", reflect.ValueOf(new([3]int)).Interface())

	tm := reflect.TypeOf(map[string][3]int{})
	isM3("MakeMap", reflect.MakeMap(tm).Interface())
	isM3("Zero", reflect.Zero(tm).Interface())
	isM3("MapOf", reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), t3)).Interface())
	isM3("Field nil", reflect.ValueOf(S{}).Field(3).Interface())

	tc := reflect.TypeOf(make(chan [3]int))
	isC3("MakeChan", reflect.MakeChan(tc, 1).Interface())
	isC3("Zero", reflect.Zero(tc).Interface())
	isC3("ChanOf", reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t3), 0).Interface())

	var x any = [3]int{}
	v4, ok := x.([4]int)
	fmt.Println(reflect.TypeOf(v4), reflect.ValueOf(v4).Len(), ok)

	var a [3]int
	fmt.Println(json.Unmarshal([]byte("[1,2,3]"), &a))
	is3("json", a)
	var sl [][3]int
	fmt.Println(json.Unmarshal([]byte("[[1,2,3]]"), &sl))
	isS3("json", sl)
	var sl0 [][3]int
	fmt.Println(json.Unmarshal([]byte("[]"), &sl0))
	isS3("json empty", sl0)
	var st S
	fmt.Println(json.Unmarshal([]byte(`{"L":[],"M":{}}`), &st))
	is3("json field", st.A)
	isS3("json field", st.L)
	isM3("json field", st.M)
	isP3("json field", st.P)
	fmt.Println(json.Unmarshal([]byte(`{"P":[1,2,3],"M":{"a":[4,5,6]}}`), &st))
	isP3("json field set", st.P)
	isM3("json field set", st.M)

	pool := sync.Pool{New: func() any { return new([1024]byte) }}
	b := pool.Get().(*[1024]byte)
	fmt.Println("pool", len(b))
	pool.Put(b)
	b = pool.Get().(*[1024]byte)
	fmt.Println("pool again", len(b))
	buf := make([]byte, 2048)
	pool.Put((*[1024]byte)(buf))
	pool.Put((*[1024]byte)(buf[1024:]))
	for i := 0; i < 3; i++ {
		got, ok := pool.Get().(*[1024]byte)
		fmt.Println("pool conv", ok, len(got))
	}

	var av atomic.Value
	av.Store([3]int{})
	is3("atomic", av.Load())
	var sm sync.Map
	sm.Store("k", [3]int{})
	got, _ := sm.Load("k")
	is3("sync.Map", got)
	ctx := context.WithValue(context.Background(), key{}, [3]int{})
	is3("context", ctx.Value(key{}))
}
