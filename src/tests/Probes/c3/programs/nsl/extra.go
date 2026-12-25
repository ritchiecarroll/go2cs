package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
)

var global = [][2]int(nil)

type holder struct{ G [][2]int }

func (h *holder) load() error { return json.Unmarshal(doc, &h.G) }
func ptrParam(p *[][2]int) error { return json.Unmarshal(doc, p) }
func generic[T any](v T) (T, error) {
	err := json.Unmarshal(doc, &v)
	return v, err
}
func variadic(xs ...[2]int) { err := json.Unmarshal(doc, &xs); fmt.Println("variadic", xs, err) }

func init() {
	show("global", func() { err := json.Unmarshal(doc, &global); fmt.Println("global", global, err) })
	show("method", func() { h := &holder{G: none()}; err := h.load(); fmt.Println("method", h.G, err) })
	show("ptrparam", func() { x := none(); err := ptrParam(&x); fmt.Println("ptrparam", x, err) })
	show("variadic", func() { variadic() })
	show("held", func() { x := [][2]int{{9, 9}}; var p any = &x; x = nil; err := json.Unmarshal(doc, p); fmt.Println("held", x, err) })
	show("types", func() {
		x := none()
		fmt.Println("types", reflect.TypeOf(&x).Elem() == reflect.TypeOf(x), reflect.TypeOf(&x), reflect.TypeOf(&x) == reflect.TypeOf(&global), reflect.TypeOf(&x).Elem().Elem().Len())
		y := [][2]int{{1, 2}}
		fmt.Println("types", reflect.TypeOf(&y).Elem() == reflect.TypeOf(y), reflect.TypeOf(&x) == reflect.TypeOf(&y), reflect.TypeOf(x) == reflect.TypeOf(y))
		n := [][][2]int{{{1, 2}}}
		fmt.Println("nested types", reflect.TypeOf(&n).Elem() == reflect.TypeOf(n))
	})
	show("arrwhole", func() { a := [2][][2]int{}; err := json.Unmarshal([]byte(`[[[1,2]],[[3,4]]]`), &a); fmt.Println("arrwhole", a, err) })
	show("arrptrs", func() { a := &[2][][2]int{{{7, 7}}}; err := json.Unmarshal([]byte(`[[[1,2]],[[3,4]]]`), a); fmt.Println("arrptrs", *a, err) })
	show("nestlive", func() { a := [][][2]int{{{7, 7}}}; err := json.Unmarshal([]byte(`[[[1,2]],[[3,4]]]`), &a); fmt.Println("nestlive", a, err) })
	show("mapkey", func() { m := map[[2]int]bool(nil); fmt.Println("mapkey", reflect.TypeOf(&m).Elem().Key().Len(), reflect.TypeOf(&m).Elem() == reflect.TypeOf(m)) })
	show("gob", func() {
		var b bytes.Buffer
		gob.NewEncoder(&b).Encode([][2]int{{1, 2}, {3, 4}})
		x := [][2]int(nil)
		err := gob.NewDecoder(&b).Decode(&x)
		fmt.Println("gob", x, err)
	})
	show("gobmap", func() {
		var b bytes.Buffer
		want := map[int][][2]int{1: {{1, 2}}}
		gob.NewEncoder(&b).Encode(want)
		var x map[int][][2]int
		err := gob.NewDecoder(&b).Decode(&x)
		fmt.Println("gobmap", x, err, reflect.DeepEqual(x, want))
	})
	show("structfield", func() {
		var s struct {
			A [][2]int
			M map[string][][3]int
		}
		s.A = none()
		err := json.Unmarshal([]byte(`{"A":[[1,2]],"M":{"k":[[1,2,3]]}}`), &s)
		fmt.Println("structfield", s, err)
	})
	show("iter", func() { m := map[string][][2]int{"a": nil}; for k, v := range m { err := json.Unmarshal(doc, &v); fmt.Println("iter", k, v, err) } })
	show("chanrecv", func() { c := make(chan [][2]int, 1); c <- nil; x := <-c; err := json.Unmarshal(doc, &x); fmt.Println("chanrecv", x, err) })
	show("assert", func() { var a any = none(); x := a.([][2]int); err := json.Unmarshal(doc, &x); fmt.Println("assert", x, err) })
	show("typeswitch", func() { var a any = none(); switch x := a.(type) { case [][2]int: err := json.Unmarshal(doc, &x); fmt.Println("typeswitch", x, err) } })
	show("closureparam", func() { f := func(x [][2]int) { err := json.Unmarshal(doc, &x); fmt.Println("closureparam", x, err) }; f(nil) })
	show("named result", func() { f := func() (r [][2]int, err error) { defer func() { recover() }(); err = json.Unmarshal(doc, &r); return }; r, err := f(); fmt.Println("named result", r, err) })
	show("index", func() { defer func() { fmt.Println(recover()) }(); reflect.ValueOf([]int{1}).Index(3) })
}
