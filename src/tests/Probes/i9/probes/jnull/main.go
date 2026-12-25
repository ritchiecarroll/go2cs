package main

import (
	"fmt"

	jsoniter "github.com/json-iterator/go"
)

type named map[string]int
type P1 struct{ P *int }
type holder struct {
	M map[string]int
	N named
	P *int
	S []int
	I any
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	null := []byte("null")
	one := 1
	try("map", func() any { m := map[string]int{"a": 1}; err := jsoniter.Unmarshal(null, &m); return fmt.Sprint(m == nil, err) })
	try("nil map", func() any { var m map[string]int; err := jsoniter.Unmarshal(null, &m); return fmt.Sprint(m == nil, err) })
	try("named map", func() any { m := named{"a": 1}; err := jsoniter.Unmarshal(null, &m); return fmt.Sprint(m == nil, err) })
	try("map of any", func() any { m := map[string]any{"a": 1}; err := jsoniter.Unmarshal(null, &m); return fmt.Sprint(m == nil, err) })
	try("pointer", func() any { p := &one; err := jsoniter.Unmarshal(null, &p); return fmt.Sprint(p == nil, err) })
	try("slice", func() any { s := []int{1}; err := jsoniter.Unmarshal(null, &s); return fmt.Sprint(s == nil, err) })
	try("any", func() any { var v any = 1; err := jsoniter.Unmarshal(null, &v); return fmt.Sprint(v == nil, err) })
	try("fields", func() any {
		h := holder{map[string]int{"a": 1}, named{"a": 1}, &one, []int{1}, 1}
		err := jsoniter.Unmarshal([]byte(`{"M":null,"N":null,"P":null,"S":null,"I":null}`), &h)
		return fmt.Sprint(h.M == nil, h.N == nil, h.P == nil, h.S == nil, h.I == nil, err)
	})
	try("elements", func() any {
		v := []map[string]int{{"a": 1}, {"b": 2}}
		err := jsoniter.Unmarshal([]byte(`[null,{"c":3}]`), &v)
		return fmt.Sprint(len(v), v[0] == nil, v[1]["c"], err)
	})
	try("map values", func() any {
		v := map[string]map[string]int{"x": {"a": 1}}
		err := jsoniter.Unmarshal([]byte(`{"x":null,"y":{"c":3}}`), &v)
		return fmt.Sprint(v["x"] == nil, v["y"]["c"], err)
	})
	try("into a nil map", func() any { var m map[string]int; err := jsoniter.Unmarshal([]byte(`{"a":5}`), &m); return fmt.Sprint(m["a"], err) })
	marshal := func(v any) any { b, err := jsoniter.Marshal(v); return fmt.Sprint(string(b), err) }
	try("marshal []P1 one", func() any { return marshal([]P1{{&one}}) })
	try("marshal []P1 two", func() any { return marshal([]P1{{&one}, {}}) })
	try("marshal []map one nil", func() any { return marshal([]map[string]int{nil}) })
	try("marshal []map two nil", func() any { return marshal([]map[string]int{nil, nil}) })
	try("marshal []map two live", func() any { return marshal([]map[string]int{{"a": 1}, {"b": 2}}) })
}
