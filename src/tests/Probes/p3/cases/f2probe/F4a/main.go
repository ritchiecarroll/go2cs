package main

import (
	"fmt"

	"P3F4a/lib"
)

type nm string

func (n nm) Name() string { return string(n) }

func (n nm) String() string { return "str:" + string(n) }

type src[T any] struct{ v T }

func (s src[T]) Get() T { return s.v }

func main() {
	var a lib.Namer = &lib.ViaIface[int]{Namer: nm("pi")}
	var b lib.Namer = &lib.ViaIface[string]{Namer: nm("ps")}
	var c lib.Namer = lib.ViaIface[bool]{Namer: nm("vb")}
	fmt.Println(a.Name(), b.Name(), c.Name())
	var g lib.Getter[int] = lib.ViaGen[int]{Getter: src[int]{7}}
	var h lib.Getter[string] = lib.ViaGen[string]{Getter: src[string]{"g"}}
	var i lib.Getter[bool] = &lib.ViaGen[bool]{Getter: src[bool]{true}}
	fmt.Println(g.Get(), h.Get(), i.Get())
	var s fmt.Stringer = lib.ViaStringer[int]{Stringer: nm("one")}
	var t fmt.Stringer = lib.ViaStringer[string]{Stringer: nm("two")}
	var u fmt.Stringer = &lib.ViaStringer[bool]{Stringer: nm("three")}
	fmt.Println(s.String(), t.String(), u.String())
}
