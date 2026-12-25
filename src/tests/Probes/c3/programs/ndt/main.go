package main

import (
	"encoding/json"
	"fmt"
)

type S [][2]int
type P *[][2]int
type M map[string][][2]int

var doc = []byte("[[1,2],[3,4]]")

func dec(n string, p any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	err := json.Unmarshal(doc, p)
	fmt.Println(n, err)
}

func param(x [][2]int, s S, p *[][2]int) {
	dec("param", &x)
	dec("param S", &s)
	dec("param p", p)
	fmt.Println(x, s, *p)
}

func lit() (func() any, *[][2]int) {
	x := [][2]int(nil)
	return func() any { return &x }, &x
}

func main() {
	x := [][2]int(nil)
	p := &x
	dec("p", p)
	fmt.Println(x)
	s := S(nil)
	dec("S", &s)
	y := [][2]int(s[:0:0])
	dec("y", &y)
	z := [][2]int(nil)
	dec("(*S)(&z)", (*S)(&z))
	w := S(nil)
	dec("(*[][2]int)(&w)", (*[][2]int)(&w))
	v := [][2]int(nil)
	dec("P(&v)", P(&v))
	fmt.Println(s, y, z, w, v)
	var n [][2]int
	n = nil
	param(nil, nil, &n)
	f, q := lit()
	dec("closure", f())
	fmt.Println(*q)
	m := M(nil)
	fmt.Println(json.Unmarshal([]byte(`{"a":[[1,2]]}`), &m), m)
	pp := &p
	dec("pp", pp)
	fmt.Println(**pp)
}
