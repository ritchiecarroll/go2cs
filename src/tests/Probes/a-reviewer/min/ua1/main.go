package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"
)

type Rec struct {
	Rows  [][2]int
	ByKey map[string][2]int
	Grid  [2][2]int
	Ptrs  []*[2]int
}

type Row [2]int

func show(id int, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%02d PANIC %v\n", id, e)
		}
	}()
	fmt.Printf("%02d %s\n", id, f())
}

func main() {
	show(1, func() string {
		var s [][2]int
		err := json.Unmarshal([]byte(`[[1,2],[3,4]]`), &s)
		return fmt.Sprint(s, err, len(s[0]))
	})
	show(2, func() string {
		var m map[string][2]int
		err := json.Unmarshal([]byte(`{"a":[1,2]}`), &m)
		return fmt.Sprint(m, err, len(m["a"]))
	})
	show(3, func() string {
		var m map[int][][2]int
		err := json.Unmarshal([]byte(`{"1":[[1,2],[3,4]]}`), &m)
		return fmt.Sprint(m, err)
	})
	show(4, func() string {
		m := map[int][][2]int{1: {{9, 9}}}
		err := json.Unmarshal([]byte(`{"1":[[1,2],[3,4]],"2":[[5,6]]}`), &m)
		return fmt.Sprint(m, err)
	})
	show(5, func() string {
		var r Rec
		err := json.Unmarshal([]byte(`{"Rows":[[1,2]],"ByKey":{"k":[3,4]},"Grid":[[5,6],[7,8]],"Ptrs":[[9,10],null]}`), &r)
		return fmt.Sprint(r.Rows, r.ByKey, r.Grid, *r.Ptrs[0], r.Ptrs[1], err)
	})
	show(6, func() string {
		var s []Row
		err := json.Unmarshal([]byte(`[[1,2],[3]]`), &s)
		return fmt.Sprint(s, err)
	})
	show(7, func() string {
		var s [][2]int
		err := json.Unmarshal([]byte(`[[1,2,3],[4]]`), &s)
		return fmt.Sprint(s, err)
	})
	show(8, func() string {
		var p *[][2]string
		err := json.Unmarshal([]byte(`[["a","b"]]`), &p)
		return fmt.Sprint(*p, err)
	})
	show(9, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(map[int][][2]int{1: {{1, 2}}})
		var m map[int][][2]int
		derr := gob.NewDecoder(&buf).Decode(&m)
		return fmt.Sprint(m, err, derr)
	})
	show(10, func() string {
		var x struct{ Rows [][2]int }
		err := xml.Unmarshal([]byte(`<x><Rows>1</Rows><Rows>2</Rows></x>`), &x)
		return fmt.Sprint(x.Rows, err)
	})
	show(11, func() string {
		s := reflect.MakeSlice(reflect.TypeFor[[][2]int](), 2, 2)
		return fmt.Sprint(s.Interface(), s.Index(0).Len())
	})
	show(12, func() string {
		v := reflect.New(reflect.TypeFor[[][2]int]()).Elem()
		v = reflect.Append(v, reflect.Zero(v.Type().Elem()))
		return fmt.Sprint(v.Interface(), v.Type().Elem())
	})
	show(13, func() string {
		m := reflect.MakeMap(reflect.TypeFor[map[string][2]int]())
		m.SetMapIndex(reflect.ValueOf("k"), reflect.New(m.Type().Elem()).Elem())
		return fmt.Sprint(m.Interface(), fmt.Sprintf("%T", m.Interface()))
	})
	show(14, func() string {
		return fmt.Sprintf("%T|%T|%T", []map[int][][2]int{}, func(map[int][][2]int) {}, map[string]map[int][][2]int{})
	})
}
