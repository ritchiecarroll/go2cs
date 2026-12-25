package main

import (
	"fmt"
	"reflect"

	"anfn/lib"
)

func V() any { return struct{ X, Y int }{1, 2} }
func P() any { return &struct{ X, Y int }{1, 2} }
func S() any { return []struct{ X, Y int }{{1, 2}} }
func M() any { return map[string]struct{ X, Y int }{"a": {1, 2}} }
func C() any { return make(chan struct{ X, Y int }, 1) }
func F() any { return func(struct{ X, Y int }) {} }

func v2() any { return struct{ X, Y int }{1, 2} }
func s2() any { return []struct{ X, Y int }{{1, 2}} }

func check(n string, v, p, s, m, c, f any) {
	_, a := v.(struct{ X, Y int })
	_, b := p.(*struct{ X, Y int })
	_, d := s.([]struct{ X, Y int })
	_, e := m.(map[string]struct{ X, Y int })
	_, g := c.(chan struct{ X, Y int })
	_, h := f.(func(struct{ X, Y int }))
	fmt.Println(n, "assert", a, b, d, e, g, h)
	sw := "none"
	switch s.(type) {
	case []struct{ X, Y int }:
		sw = "slice"
	}
	switch p.(type) {
	case *struct{ X, Y int }:
		sw += " ptr"
	}
	fmt.Println(n, "switch", sw)
	fmt.Println(n, "typeof", reflect.TypeOf(v) == reflect.TypeOf(v2()), reflect.TypeOf(s) == reflect.TypeOf(s2()))
	fmt.Println(n, "deep", reflect.DeepEqual(v, v2()), reflect.DeepEqual(s, s2()))
	fmt.Println(n, "eq", v == v2())
}
func main() {
	check("own", V(), P(), S(), M(), C(), F())
	check("lib", lib.V(), lib.P(), lib.S(), lib.M(), lib.C(), lib.F())
}
