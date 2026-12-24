package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type E [3]int
type L [][2]E
type M map[string][2]E
type P *[2]E
type C chan [2]E
type LL [][2]L
type S struct {
	L L
	M M
	U [][2]E
}

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	f()
}

func main() {
	try("L empty", func() { fmt.Println(reflect.TypeOf(L{}), reflect.TypeOf(L(nil))) })
	try("L one", func() { fmt.Println(reflect.TypeOf(L{{}}).Elem().Elem().Len()) })
	try("L print", func() { fmt.Printf("%v %+v %#v %T\n", L{{{1}}}, L{{{1}}}, L{{{1}}}, L{{}}) })
	try("L map", func() { fmt.Printf("%#v\n", map[int]L{1: {{{1}}}}) })
	try("M", func() { fmt.Printf("%#v\n", M{"a": {{1}}}) })
	try("C", func() { fmt.Printf("%T\n", make(C)) })
	try("P", func() { fmt.Printf("%T\n", P(&[2]E{})) })
	try("LL", func() { fmt.Printf("%#v\n", LL{{L{{}}, nil}}) })
	try("S", func() { fmt.Printf("%#v\n", S{L: L{{}}, M: M{"x": {}}, U: [][2]E{{}}}) })
	try("S0", func() { fmt.Printf("%#v\n", S{}) })
	try("ptr", func() { l := L{{{5}}}; fmt.Println(reflect.ValueOf(&l).Elem().Index(0).Index(0).Index(0)) })
	try("eq", func() {
		fmt.Println(reflect.DeepEqual(L{{{1}}}, L{{{1}}}), reflect.DeepEqual(map[int]L{1: {{}}}, map[int]L{1: {{}}}))
	})
	try("json", func() {
		var l L
		var m map[string]L
		fmt.Println(json.Unmarshal([]byte("[[[1,2,3],[4]]]"), &l), l, json.Unmarshal([]byte(`{"a":[[[1,2,3],[4]]]}`), &m), m)
		b, e := json.Marshal(map[string]L{"q": {{{1}}}})
		fmt.Println(string(b), e)
	})
	try("append", func() { fmt.Printf("%#v\n", append(L{}, [2]E{})) })
	try("make", func() { fmt.Printf("%#v\n", make(L, 1)) })
	try("chan", func() { c := make(chan L, 1); c <- L{{}}; fmt.Printf("%#v\n", <-c) })
	try("any", func() { fmt.Printf("%#v %v\n", []any{L{{}}}, []L{{{}}}) })
	try("key", func() { fmt.Printf("%#v\n", map[complex128]L{1i: L{[2]E{E{1}, E{0, 7}}}}) })
}
