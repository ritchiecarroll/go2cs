// AnonStructTypeText: the printed type of an anonymous struct. An embedded field prints as its type alone, and an ordinary
// field prints its name, also where the name is the name of its type.
package main

import (
	"fmt"
	"io"
	"reflect"

	"go2cs/AnonStructTypeText/lib"
)

type Inner struct{ B int }

type Box[T any] struct{ V T }

type count int

type Reader interface{ Read() int }

type alias = Inner

type Tree struct {
	Inner struct{ Inner Inner }
	Lib   struct{ lib.Inner }
}

func main() {
	show(struct{ Inner Inner }{Inner{2}})
	show(struct{ Inner }{Inner{2}})
	show(struct{ Inner *Inner }{})
	show(struct{ *Inner }{})
	show(struct{ Inner lib.Inner }{})
	show(struct{ lib.Inner }{})
	show(struct{ *lib.Inner }{})
	show(struct {
		Inner lib.Inner
		*Box[int]
	}{})
	show(struct{ Box Box[int] }{})
	show(struct{ Box[string] }{})
	show(struct{ Reader Reader }{})
	show(struct{ Reader }{})
	show(struct{ io.Reader }{})
	show(struct{ Reader io.Reader }{})
	show(struct{ Namer lib.Namer }{})
	show(struct{ count count }{})
	show(struct{ count }{})
	show(struct{ int int }{})
	show(struct{ int }{})
	show(struct{ string string }{})
	show(struct{ byte }{})
	show(struct{ byte byte }{})
	show(struct{ error error }{})
	show(struct{ error }{})
	show(struct{ any }{})
	show(struct{ alias }{})
	show(struct{ alias alias }{})
	show(struct {
		Inner Inner `json:"inner"`
		count `json:"n"`
	}{})
	show(struct{ Inner struct{ Inner Inner } }{})
	show([]struct{ Inner Inner }{})
	show(map[string]*struct{ Inner }{})
	show(func(struct{ Inner Inner }) struct{ Inner } { return struct{ Inner }{} })
	show(Tree{}.Inner)
	show(Tree{}.Lib)
	show(Box[struct{ Inner Inner }]{})

	inner := reflect.TypeFor[Inner]()
	show(reflect.New(reflect.StructOf([]reflect.StructField{{Name: "Inner", Type: inner}})).Elem().Interface())
	show(reflect.New(reflect.StructOf([]reflect.StructField{{Name: "Inner", Type: inner, Anonymous: true}})).Elem().Interface())

	defer func() { fmt.Println(recover()) }()
	var v any = struct{ Inner Inner }{}
	fmt.Println(v.(struct{ Inner }))
}

func show(v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("%T | %s", v, t)
	if t.Kind() == reflect.Struct {
		for i := range t.NumField() {
			fmt.Print(" | ", t.Field(i).Name, " ", t.Field(i).Anonymous)
		}
		fmt.Printf(" | %#v", v)
	}
	fmt.Println()
}
