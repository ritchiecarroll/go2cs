package main

import (
	"fmt"
	"reflect"
)

type Inner struct{ N int }

type Box[T any] struct{ V T }

type Two[K comparable, V any] struct {
	K K
	V V
}

type D13 struct{ *Box[struct{ Inner }] }

type D14 struct{ F Box[struct{ Inner }] }

type D15 struct {
	F map[struct{ A int }]struct{ B int }
}

type D16 map[struct{ A int }]struct{ B int }

type D17 struct {
	Two[struct{ A int }, struct{ B int }]
}

func f18(m map[struct{ A int }]struct{ B int }) { show(m) }

func f19(m Box[struct{ A int }]) { show(m) }

func f20() (m struct{ Box[struct{ A int }] }) { return }

var g21 map[struct{ A int }]struct{ B int }

var g22 struct{ *Box[struct{ A int }] }

type I23 interface {
	M(map[struct{ A int }]struct{ B int })
}

// show prints the type and the value of v, and of a struct with an embedded field the type of that field.
func show(v any) {
	t := reflect.TypeOf(v)
	if t != nil && t.Kind() == reflect.Struct && t.Field(0).Anonymous {
		t = t.Field(0).Type
	}
	fmt.Printf("%v %+v\n", t, v)
}

// shapes writes an unnamed type as a type argument, or beside another one, in every place that a type can be written.
func shapes() {
	show(struct{ *Box[struct{ Inner }] }{})
	show(struct{ Box[struct{ Inner }] }{})
	show(struct{ F Box[struct{ Inner }] }{})
	show(struct{ F []*Box[struct{ Inner }] }{})
	show(struct {
		F Two[struct{ A int }, struct{ B int }]
	}{})
	show(map[struct{ Inner }]struct{ I Inner }{})
	show(map[struct{ A int }]struct{ B int }{})
	show(map[struct{ A int }]*struct{ B int }{})
	show([]map[struct{ A int }]struct{ B int }{})
	{
		var m map[struct{ A int }]struct{ B int }
		show(m)
	}
	{
		var m struct{ *Box[struct{ Inner }] }
		show(m)
	}
	{
		m := make(map[struct{ A int }]struct{ B int })
		show(m)
	}
	show(D13{})
	show(D14{})
	show(D15{})
	show(D16{})
	show(D17{})
	f18(nil)
	f19(Box[struct{ A int }]{})
	show(f20())
	show(g21)
	show(g22)
	{
		var i I23
		show(i)
	}
	show(*new(struct{ *Box[struct{ Inner }] }))
	show(new(map[struct{ A int }]struct{ B int }))
	show(struct {
		*Box[map[struct{ A int }]struct{ B int }]
	}{})
	show(struct{ *Box[Box[struct{ A int }]] }{})
	show(struct {
		F func(map[struct{ A int }]struct{ B int })
	}{})
	show(struct{ *Box[interface{ M() }] }{})
	show(map[interface{ M() }]struct{ B int }{})
}
