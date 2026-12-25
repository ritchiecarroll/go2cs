package main

import (
	"fmt"

	"github.com/goccy/go-json"
)

type In struct {
	A int      `json:"a"`
	B []string `json:"b"`
	C *In      `json:"c,omitempty"`
	M map[string]float64
}

func main() {
	b, err := json.Marshal(In{A: 1, B: []string{"x", "y"}, C: &In{A: 2}, M: map[string]float64{"k": 1.5}})
	fmt.Println(string(b), err)
	var v In
	err = json.Unmarshal([]byte(`{"a":7,"b":["q"],"c":{"a":8},"M":{"z":2.25}}`), &v)
	fmt.Println(v.A, v.B, v.C.A, v.M, err)
	var a any
	err = json.Unmarshal([]byte(`{"n":[1,2,{"x":null}]}`), &a)
	fmt.Println(a, err)
}
