package main

import (
	"fmt"

	"g14/lib"
)

type byValue struct{ lib.V }
type top struct {
	lib.Inner2
	byValue
}
type t2 struct {
	lib.Inner2
	lib.DV
}
type t3 struct {
	lib.Held
	lib.DV
}
type t4 struct {
	lib.Held
	byValue
}
type t5 struct {
	*lib.Inner2
	byValue
}
type t6[T any] struct {
	lib.Inner2
	byValue
	t T
}
type t7 struct{ top }
type ok1 struct {
	lib.Inner
	lib.V
}
type ok2 struct {
	lib.Held
	lib.V
}
type ok3 struct {
	lib.Inner2
	*byValue
}
type behind struct{ lib.Inner2 }
type ok4 struct {
	behind
	byValue
}
type ok5 struct {
	ok4
	n int
}

func show(name string, v, p any) { fmt.Println(name, lib.Try(v), lib.Try(p)) }

func main() {
	v := lib.V{Name: "v"}
	b := byValue{v}
	var t top
	t.Name = "v"
	fmt.Println(t.Name, t.byValue.Decode())
	show("top", top{byValue: b}, &top{byValue: b})
	show("t2", t2{DV: lib.DV{V: v}}, &t2{DV: lib.DV{V: v}})
	show("t3", t3{DV: lib.DV{V: v}}, &t3{DV: lib.DV{V: v}})
	show("t4", t4{byValue: b}, &t4{byValue: b})
	show("t5", t5{Inner2: &lib.Inner2{}, byValue: b}, &t5{Inner2: &lib.Inner2{}, byValue: b})
	show("t6", t6[int]{byValue: b}, &t6[int]{byValue: b})
	show("t7", t7{top{byValue: b}}, &t7{top{byValue: b}})
	show("ok1", ok1{V: v}, &ok1{V: v})
	show("ok2", ok2{V: v}, &ok2{V: v})
	show("ok3", ok3{byValue: &b}, &ok3{byValue: &b})
	show("ok4", ok4{byValue: b}, &ok4{byValue: b})
	show("ok5", ok5{ok4: ok4{byValue: b}}, &ok5{ok4: ok4{byValue: b}})
}
