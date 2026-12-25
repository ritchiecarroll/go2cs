package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

var doc = []byte(`[[1,2],[3,4]]`)

type grid [][2]int
type rec struct{ F [][2]int }

func show(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func dec(x [][2]int) {
	err := json.Unmarshal(doc, &x)
	fmt.Println("param", x, err)
}

func none() [][2]int { return nil }
func pair() ([][2]int, error) { return nil, nil }
func named() (r [][2]int, err error) {
	err = json.Unmarshal(doc, &r)
	return
}

func main() {
	show("conv", func() { x := [][2]int(nil); err := json.Unmarshal(doc, &x); fmt.Println("conv", x, err) })
	show("param", func() { dec(nil) })
	show("result", func() { x := none(); err := json.Unmarshal(doc, &x); fmt.Println("result", x, err) })
	show("tuple", func() { x, _ := pair(); err := json.Unmarshal(doc, &x); fmt.Println("tuple", x, err) })
	show("named", func() { fmt.Println(named()) })
	show("assign", func() { var x [][2]int; x = none(); err := json.Unmarshal(doc, &x); fmt.Println("assign", x, err) })
	show("assignnil", func() { x := [][2]int{{9, 9}}; x = nil; err := json.Unmarshal(doc, &x); fmt.Println("assignnil", x, err) })
	show("field", func() { var r rec; r.F = none(); err := json.Unmarshal(doc, &r.F); fmt.Println("field", r, err) })
	show("elem", func() { a := make([][][2]int, 1); err := json.Unmarshal(doc, &a[0]); fmt.Println("elem", a, err) })
	show("elemlit", func() { a := [][][2]int{nil}; err := json.Unmarshal(doc, &a[0]); fmt.Println("elemlit", a, err) })
	show("arrelem", func() { var a [2][][2]int; err := json.Unmarshal(doc, &a[0]); fmt.Println("arrelem", a, err) })
	show("mapval", func() { m := map[int][][2]int{1: nil}; x := m[1]; err := json.Unmarshal(doc, &x); fmt.Println("mapval", x, err) })
	show("range", func() {
		for _, x := range [][][2]int{nil} {
			err := json.Unmarshal(doc, &x)
			fmt.Println("range", x, err)
		}
	})
	show("closure", func() { x := none(); f := func() { err := json.Unmarshal(doc, &x); fmt.Println("closure", x, err) }; f() })
	show("defined", func() { x := grid(nil); err := json.Unmarshal(doc, &x); fmt.Println("defined", x, err) })
	show("definedptr", func() { x := none(); err := json.Unmarshal(doc, (*grid)(&x)); fmt.Println("definedptr", x, err) })
	show("mapofslice", func() {
		x := map[int][][2]int(nil)
		err := json.Unmarshal([]byte(`{"1":[[1,2]]}`), &x)
		fmt.Println("mapofslice", x, err)
	})
	show("map", func() { x := map[string][2]int(nil); err := json.Unmarshal([]byte(`{"a":[1,2]}`), &x); fmt.Println("map", x, err) })
	show("ptrs", func() { x := []*[2]int(nil); err := json.Unmarshal(doc, &x); fmt.Println("ptrs", len(x), *x[0], err) })
	show("deep", func() {
		var x map[int][][2]int
		json.Unmarshal([]byte(`{"1":[[1,2]]}`), &x)
		fmt.Println("deep", reflect.DeepEqual(x, map[int][][2]int{1: {{1, 2}}}))
	})
	show("new", func() { p := new([][2]int); *p = none(); err := json.Unmarshal(doc, p); fmt.Println("new", *p, err) })
	show("nest", func() { x := [][][2]int(nil); err := json.Unmarshal([]byte(`[[[1,2]],[[3,4],[5,6]]]`), &x); fmt.Println("nest", x, err) })
}
