package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
)

type J struct{ N int }

type Rec struct {
	Rows [][2]int
	M    map[string][2]int
}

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
		var s [][2]J
		err := json.Unmarshal([]byte(`[["a","b"]]`), &s)
		return fmt.Sprint(s, len(s[0]), err)
	})
	show(2, func() string {
		var s [][2]int
		err := json.Unmarshal([]byte(`[[]]`), &s)
		return fmt.Sprint(s, len(s[0]), err)
	})
	show(3, func() string {
		var s [][2]int
		err := json.Unmarshal([]byte(`[null]`), &s)
		return fmt.Sprint(s, len(s[0]), err)
	})
	show(4, func() string {
		var m map[string][2]int
		err := json.Unmarshal([]byte(`{"k":[]}`), &m)
		return fmt.Sprint(m, len(m["k"]), err)
	})
	show(5, func() string {
		var m map[string][2]int
		err := json.Unmarshal([]byte(`{"k":null}`), &m)
		return fmt.Sprint(m, len(m["k"]), err)
	})
	show(6, func() string {
		var s [][2]int
		err := json.Unmarshal([]byte(`[[],[1]]`), &s)
		return fmt.Sprint(s, err)
	})
	show(7, func() string {
		var r Rec
		err := json.Unmarshal([]byte(`{"Rows":[[]],"M":{"k":[]}}`), &r)
		return fmt.Sprint(r, err)
	})
	show(8, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode([][2]int{{0, 0}, {0, 0}})
		var s [][2]int
		derr := gob.NewDecoder(&buf).Decode(&s)
		return fmt.Sprint(s, err, derr)
	})
	show(9, func() string {
		var s [][2]J
		err := json.Unmarshal([]byte(`[[{"N":1}],[]]`), &s)
		return fmt.Sprint(s, err)
	})
	show(10, func() string {
		var p *[2]int
		err := json.Unmarshal([]byte(`[]`), &p)
		return fmt.Sprint(*p, err)
	})
	show(11, func() string {
		var s []*[2]int
		err := json.Unmarshal([]byte(`[[]]`), &s)
		return fmt.Sprint(*s[0], err)
	})
	show(12, func() string {
		var s [][2]int
		v := reflect.ValueOf(&s).Elem()
		v.Grow(2)
		v.SetLen(2)
		return fmt.Sprint(s, v.Index(1).Len())
	})
	show(13, func() string {
		s := [][2]int{{1, 2}}
		v := reflect.ValueOf(&s).Elem()
		v.Set(reflect.AppendSlice(v, reflect.MakeSlice(v.Type(), 1, 1)))
		return fmt.Sprint(s)
	})
	show(14, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(map[int][][2]J{1: {{}}})
		var m map[int][][2]J
		derr := gob.NewDecoder(&buf).Decode(&m)
		return fmt.Sprint(m, err, derr, reflect.DeepEqual(m, map[int][][2]J{1: {{}}}))
	})
}
