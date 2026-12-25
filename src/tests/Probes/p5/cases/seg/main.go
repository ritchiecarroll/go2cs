package main

import (
	"fmt"

	"github.com/segmentio/encoding/json"
)

type point struct {
	X int               `json:"x"`
	S string            `json:"s"`
	M map[string]int    `json:"m"`
	P *point            `json:"p,omitempty"`
	R json.RawMessage   `json:"r,omitempty"`
	T map[string]string `json:"t,omitempty"`
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 160 {
				s = s[:160]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	f()
}

func enc(name string, v any) {
	try(name, func() {
		b, err := json.Marshal(v)
		fmt.Println(name, string(b), err)
	})
}

func main() {
	pt := point{X: 1, S: "a", M: map[string]int{"k": 2}}
	enc("int", 5)
	enc("string", "s")
	enc("slice", []int{1, 2})
	enc("strings", []string{"a", "b"})
	enc("struct plain", struct{ A, B int }{1, 2})
	enc("map string int", map[string]int{"b": 1, "a": 2})
	enc("map any", map[string]any{"a": 1, "b": "x", "c": []any{1.5, nil, true}})
	enc("map string string", map[string]string{"a": "b"})
	enc("map int", map[int]string{3: "c", 1: "a"})
	enc("map raw", map[string]json.RawMessage{"a": json.RawMessage("[1]")})
	enc("struct map", pt)
	enc("ptr struct", &pt)
	enc("ptr struct one map", &struct{ M map[string]int }{map[string]int{"q": 1}})
	enc("struct one ptr", struct{ P *point }{&pt})
	enc("nested", point{X: 2, P: &pt, R: json.RawMessage(`{"z":1}`), T: map[string]string{"u": "v"}})
	enc("slice ptr", []*point{&pt, nil})
	try("dec struct", func() {
		var q point
		err := json.Unmarshal([]byte(`{"x":3,"s":"t","m":{"a":1},"p":{"x":4},"t":{"g":"h"}}`), &q)
		fmt.Println("dec struct", q.X, q.S, q.M, q.P != nil && q.P.X == 4, q.T, err)
	})
	try("dec map", func() {
		var m map[string]any
		err := json.Unmarshal([]byte(`{"a":1,"b":[1,"2"],"c":{"d":null}}`), &m)
		fmt.Println("dec map", m, err)
	})
	try("dec ptr map", func() {
		m := map[string]*point{}
		err := json.Unmarshal([]byte(`{"a":{"x":7}}`), &m)
		fmt.Println("dec ptr map", len(m), m["a"] != nil && m["a"].X == 7, err)
	})
}
