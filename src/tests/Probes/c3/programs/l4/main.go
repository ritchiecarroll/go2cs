package main

import (
	"fmt"
	"reflect"
)

type Node struct {
	Val  int
	Kids []struct {
		Name string
		Sub  *struct{ Deep []struct{ Z int } }
	}
}

var Global = struct {
	Items []struct{ Z int }
	Any   any
}{Items: []struct{ Z int }{{1}}}

var table = []struct {
	name string
	in   any
	want []struct{ Z int }
}{
	{"a", []struct{ Z int }{{1}}, []struct{ Z int }{{1}}},
	{"b", struct{ Items []struct{ Z int } }{[]struct{ Z int }{{2}}}, nil},
	{"c", &struct{ Deep []struct{ Z int } }{[]struct{ Z int }{{3}}}, nil},
}

type Named struct{ Z int }

func conv(n Named) struct{ Z int } { return n }

func check() {
	for _, tt := range table {
		switch v := tt.in.(type) {
		case []struct{ Z int }:
			fmt.Println(tt.name, v, reflect.DeepEqual(v, tt.want))
		case struct{ Items []struct{ Z int } }:
			fmt.Println(tt.name, v.Items)
		case *struct{ Deep []struct{ Z int } }:
			v.Deep = append(v.Deep, struct{ Z int }{4})
			fmt.Println(tt.name, len(v.Deep), cap(v.Deep) >= 2)
		}
	}
	fmt.Println(len(table[2].in.(*struct{ Deep []struct{ Z int } }).Deep))
}

func variadic(xs ...struct{ Z int }) (t int) {
	for _, x := range xs {
		t += x.Z
	}
	return
}

func closures() {
	var v any = func(a []struct{ Z int }) int { return len(a) }
	f, ok := v.(func([]struct{ Z int }) int)
	fmt.Println(ok)
	if ok {
		fmt.Println(f(Global.Items))
	}
	func() {
		w := struct{ Z int }{3}
		Global.Items = append(Global.Items, w)
	}()
	fmt.Println(Global, variadic(Global.Items...), variadic(conv(Named{5})))
}

func main() {
	check()
	closures()
	n := Node{Val: 1}
	n.Kids = append(n.Kids, struct {
		Name string
		Sub  *struct{ Deep []struct{ Z int } }
	}{"k", &struct{ Deep []struct{ Z int } }{Global.Items}})
	var a any = n.Kids[0].Sub
	d := a.(*struct{ Deep []struct{ Z int } })
	d.Deep[0].Z = 100
	fmt.Println(Global.Items, n.Kids[0].Sub.Deep)
	fmt.Printf("%T %T %T\n", n.Kids, a, Global)
	fmt.Println(Named(struct{ Z int }{8}), reflect.TypeOf(a) == reflect.TypeOf(d), reflect.TypeOf(struct{ Z int }{}) == reflect.TypeOf(Global.Items).Elem())
	eq := any(struct{ Z int }{1}) == any(struct{ Z int }{1})
	fmt.Println(eq, any(Named{1}) == any(struct{ Z int }{1}))
}
