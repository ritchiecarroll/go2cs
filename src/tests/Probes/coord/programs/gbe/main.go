package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

type E struct{}

func trip[T any](n string, v T) {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(v); err != nil {
		fmt.Println(n, err)
		return
	}
	var w T
	err := gob.NewDecoder(&buf).Decode(&w)
	fmt.Printf("%s %v %v %#v %#v\n", n, err, reflect.DeepEqual(v, w), v, w)
}

func setLen[T any](n string) {
	var s []T
	v := reflect.ValueOf(&s).Elem()
	fmt.Println(n, v.IsNil(), v.Len(), v.Cap())
	v.SetLen(0)
	fmt.Println(n, v.IsNil(), s == nil)
	v.Set(reflect.MakeSlice(v.Type(), 0, 0))
	fmt.Println(n, v.IsNil(), s == nil)
	v.Set(reflect.MakeSlice(v.Type(), 2, 2))
	t := make([]T, 2)
	fmt.Println(n, v.IsNil(), len(s), reflect.DeepEqual(s, t), reflect.DeepEqual(v.Interface(), any(t)))
	e := reflect.New(v.Type()).Elem()
	fmt.Println(n, e.IsNil(), e.Interface().([]T) == nil, reflect.DeepEqual(e.Interface(), []T(nil)))
	v.SetZero()
	fmt.Println(n, v.IsNil(), s == nil)
}

func main() {
	setLen[struct{}]("struct{}")
	setLen[E]("E")
	setLen[int]("int")
	setLen[[0]int]("[0]int")
	trip("m", map[int][]struct{}{9: nil})
	trip("m3", map[int][]struct{}{9: {{}, {}}})
	trip("me", map[int][]struct{}{9: {}})
	trip("mi", map[int][]int{9: nil, 8: {}, 7: {1}})
	trip("s", [][]struct{}{nil, {{}}})
	trip("s1", [][]struct{}{{{}}})
	trip("s2", [][]struct{}{nil})
	trip("s3", [][]struct{}{{}})
	trip("f", struct{ A, B []struct{} }{nil, []struct{}{{}}})
	trip("p", []struct{}{{}, {}})
}
