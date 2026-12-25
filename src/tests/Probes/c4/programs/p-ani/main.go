package main

import (
	"fmt"
	"reflect"
)

func a() any { return struct{ X, Y int }{1, 2} }
func b() any { return struct{ X, Y int }{1, 2} }

type key = struct{ X, Y int }

func c() any { return key{1, 2} }
func d() any { return key{1, 2} }

func put(m map[any]string) { m[struct{ X, Y int }{1, 2}] = "put" }

func ptr() any { return &struct{ X int }{3} }
func sl() any  { return []struct{ X int }{{3}} }
func mp() any  { return map[string]struct{ X int }{"a": {3}} }
func ch() any  { return make(chan struct{ X int }, 2) }

func main() {
	fmt.Println("==", a() == b())
	fmt.Println("== alias", c() == d())
	fmt.Println("== literal", a() == any(struct{ X, Y int }{1, 2}))
	m := map[any]string{a(): "one"}
	fmt.Println("key", m[b()])
	put(m)
	fmt.Println("key put", len(m))
	fmt.Println("reflect", reflect.TypeOf(a()) == reflect.TypeOf(b()), reflect.DeepEqual(a(), b()))
	switch v := a().(type) {
	case struct{ X, Y int }:
		fmt.Println("switch", v.X)
	default:
		fmt.Println("switch default")
	}
	p, ok := ptr().(*struct{ X int })
	fmt.Println("pointer", p != nil, ok)
	s, ok := sl().([]struct{ X int })
	fmt.Println("slice", len(s), ok)
	g, ok := mp().(map[string]struct{ X int })
	fmt.Println("map", len(g), ok)
	k, ok := ch().(chan struct{ X int })
	fmt.Println("chan", cap(k), ok)
}
