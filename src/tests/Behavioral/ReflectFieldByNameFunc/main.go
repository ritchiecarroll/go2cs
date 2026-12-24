// ReflectFieldByNameFunc guards reflect's FieldByNameFunc, on a type and on a value. Both panicked for every struct:
// the converted body read the type's descriptor as Go's own structType, which a synthesized descriptor is not.
// Each line is a rule of Go's search: breadth first, one match at a depth or none, and the path in Index.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type person struct {
	Name string
	Age  int
	tags []string
}

// pair has two fields that differ only in case.
type pair struct {
	ID int
	Id int
}

type deep struct{ Depth, Shared int }
type middle struct {
	deep
	Level int
}
type Outer struct {
	middle
	Top    string
	Shared string
}

type viaPointer struct {
	*Outer
	Own bool
}

type left struct{ Side, OnlyLeft int }
type right struct{ Side int }
type both struct {
	left
	right
}

// twice reaches deep by two embeds at one depth, so nothing of deep counts.
type a struct{ deep }
type b struct{ deep }
type twice struct {
	a
	b
}

// hidden has a match below two that annihilate each other: the deeper one is not taken.
type below struct{ Side int }
type carrier struct{ below }
type hidden struct {
	left
	right
	carrier
}

// Loop embeds a pointer to itself.
type Loop struct {
	Count int
	*Loop
}

type sized struct {
	Hash [4]byte
	Send chan<- int
}
type withSized struct{ sized }

type Number int
type holder struct {
	Number
	fmt.Stringer
}

func is(want string) func(string) bool   { return func(s string) bool { return s == want } }
func fold(want string) func(string) bool { return func(s string) bool { return strings.EqualFold(s, want) } }

func show(label string, v any, match func(string) bool) {
	f, ok := reflect.TypeOf(v).FieldByNameFunc(match)
	if !ok {
		fmt.Println(label, "none", f.Name == "", f.Type == nil, len(f.Index))
		return
	}
	fmt.Println(label, f.Name, f.Type, f.Index, f.Anonymous, f.IsExported(), f.PkgPath)
}

func value(label string, v any, match func(string) bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panic:", r)
		}
	}()
	f := reflect.ValueOf(v).FieldByNameFunc(match)
	fmt.Println(label, f.IsValid(), f)
}

func main() {
	p := person{"Ann", 30, []string{"x"}}
	show("exact", p, is("Age"))
	show("fold", p, fold("NAME"))
	show("unexported", p, is("tags"))
	show("no match", p, is("Email"))
	show("two direct", pair{}, fold("id"))
	show("one of two", pair{}, is("Id"))

	show("two depths", Outer{}, is("Depth"))
	show("one depth", Outer{}, fold("level"))
	show("shallow wins", Outer{}, is("Shared"))
	show("embed itself", Outer{}, is("middle"))
	show("inner embed", Outer{}, is("deep"))
	show("through pointer", viaPointer{}, fold("top"))
	show("pointer embed itself", viaPointer{}, is("Outer"))
	show("three down", viaPointer{}, is("Depth"))

	show("ambiguous", both{}, is("Side"))
	show("beside ambiguous", both{}, is("OnlyLeft"))
	show("reached twice", twice{}, is("Depth"))
	show("hidden below", hidden{}, is("Side"))
	show("loop", Loop{}, is("Count"))
	show("loop none", Loop{}, is("Missing"))
	show("array", withSized{}, is("Hash"))
	show("channel", withSized{}, fold("send"))
	show("direct array", sized{}, is("Hash"))
	show("defined embed", holder{}, is("Number"))
	show("interface embed", holder{}, is("Stringer"))
	show("empty struct", struct{}{}, is("x"))

	// The match function sees every field of a depth, also after the match, and nothing of the next depth then.
	var seen []string
	f, ok := reflect.TypeOf(Outer{}).FieldByNameFunc(func(s string) bool { seen = append(seen, s); return s == "Top" })
	fmt.Println("seen", seen, f.Name, ok)
	seen = nil
	_, ok = reflect.TypeOf(Outer{}).FieldByNameFunc(func(s string) bool { seen = append(seen, s); return false })
	fmt.Println("seen", seen, ok)

	value("value", p, fold("age"))
	value("value none", p, is("Email"))
	value("value deep", Outer{middle: middle{deep{7, 8}, 9}, Shared: "s"}, is("Depth"))
	value("value pointer", viaPointer{Outer: &Outer{Top: "t"}}, fold("TOP"))
	value("value nil pointer", viaPointer{}, fold("TOP"))
	value("value beside nil pointer", viaPointer{Own: true}, is("Own"))
	value("value ambiguous", both{}, is("Side"))
	value("value not a struct", 5, is("Side"))

	e := reflect.ValueOf(&p).Elem().FieldByNameFunc(fold("NAME"))
	e.SetString("Bob")
	fmt.Println("set", p.Name, e.CanSet())

	func() {
		defer func() { fmt.Println("panic:", recover()) }()
		reflect.TypeOf(3).FieldByNameFunc(is("x"))
	}()
	func() {
		defer func() { fmt.Println("match panic:", recover()) }()
		reflect.TypeOf(p).FieldByNameFunc(func(string) bool { panic("own") })
	}()
}
