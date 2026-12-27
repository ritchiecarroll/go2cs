package main

import (
	"fmt"
	"go2cs/UnnamedTypesInTypes/lib"
	"reflect"
	"time"
)

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprint(p.Key, "=", p.Val) }

type events struct {
	ch   chan Pair[struct{ ID int }, struct{ Name string }]
	done [2]Pair[struct{ ID int }, error]
}

func each[K comparable, V any](m map[K]V, f func(K, V)) {
	for k, v := range m {
		f(k, v)
	}
}

func named() (r map[struct{ A int }]struct{ B string }, err error) {
	r = map[struct{ A int }]struct{ B string }{{7}: {"seven"}}
	return
}

var _ = struct{ N int }{}

func packages() {
	p, l := lib.Load(map[struct{ A int }]struct{ B string }{{1}: {"one"}})
	fmt.Println(p.Rows, p.Index, l, p.Rows[0].Get().N)
	a, b := p.Two(struct{ X int }{5}, struct{ Y []struct{ Z int } }{[]struct{ Z int }{{6}}})
	fmt.Println(a, b, a.P, b.Q)
	p.Index[struct{ A int }{2}] = struct{ B string }{"two"}
	each(p.Index, func(k struct{ A int }, v struct{ B string }) {
		if k.A == 2 {
			fmt.Println(k, v)
		}
	})
	fmt.Printf("%T %v\n", lib.Global, lib.Global)
	t := lib.Table{{"k"}: {V: time.Second}}
	for k, v := range t {
		fmt.Println(k.K, v.V.String())
	}
	e := events{ch: make(chan Pair[struct{ ID int }, struct{ Name string }], 1)}
	e.ch <- Pair[struct{ ID int }, struct{ Name string }]{struct{ ID int }{1}, struct{ Name string }{"x"}}
	e.done[1].Key.ID = 4
	got := <-e.ch
	fmt.Println(got, got.Key == e.done[0].Key, e.done[1].Key)
	r, _ := named()
	fmt.Println(r[struct{ A int }{7}].B, reflect.TypeOf(r) == reflect.TypeOf(p.Index))
	var x any = p.Index
	m, ok := x.(map[struct{ A int }]struct{ B string })
	fmt.Println(ok, len(m))
	switch v := x.(type) {
	case map[struct{ A int }]struct{ C string }:
		fmt.Println("no")
	case map[struct{ A int }]struct{ B string }:
		fmt.Println("yes", len(v))
	}
	type local struct{ N int }
	z := map[struct{ L local }]struct{ M local }{{local{1}}: {local{2}}}
	fmt.Println(z)
	w := new(struct {
		F map[struct{ U int }]Pair[struct{ V int }, []struct{ W int }]
	})
	fmt.Printf("%T %v\n", w, w.F == nil)
}
