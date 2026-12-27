package main

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sync/atomic"

	"UnnamedTypeHomes/far"
	"UnnamedTypeHomes/lib"
	"UnnamedTypeHomes/next"
)

type impl struct{ n int }

func (x impl) Get() struct{ A int } { return struct{ A int }{x.n} }

type Box[T lib.Face] struct{ V T }

type named struct{ X int }

func which(v any) string {
	switch v := v.(type) {
	case *struct{ X int }:
		v.X++
		return fmt.Sprint("pointer ", v.X)
	case []struct{ X int }:
		return fmt.Sprint("slice ", len(v), v[0].X)
	case map[string]struct{ X int }:
		return fmt.Sprint("map ", v["a"].X)
	case chan struct{ X int }:
		v <- struct{ X int }{9}
		return fmt.Sprint("chan ", (<-v).X)
	case [2]struct{ X int }:
		return fmt.Sprint("array ", v)
	case *struct {
		X int `json:"x"`
	}:
		text, _ := json.Marshal(v)
		return "tagged " + string(text)
	case *struct{ In struct{ Y []uint8 } }:
		return "nested " + string(v.In.Y)
	case *struct{ lib.Point }:
		return fmt.Sprint("embedded ", v.X, v.Point.Y)
	case *struct{ lib.Num }:
		return fmt.Sprint("alias ", v.Num)
	case *struct{ *atomic.Int32 }:
		return fmt.Sprint("pointer embed ", v.Int32 == nil)
	case []interface{ Close() error }:
		return fmt.Sprint("interfaces ", len(v))
	case *interface{ Close() error }:
		return fmt.Sprint("interface ", *v == nil)
	case func(...struct{ X int }) int:
		return fmt.Sprint("func ", v(struct{ X int }{}, struct{ X int }{}))
	case *struct{ A [2]int }:
		return fmt.Sprint("array field ", v.A[1])
	case struct{ X interface{} }:
		return fmt.Sprint("any ", v.X)
	case []struct{ R io.Reader }:
		return fmt.Sprint("reader ", v[0].R == nil)
	case []struct{ F func(int) error }:
		return fmt.Sprint("func field ", v[0].F == nil)
	}

	return "none"
}

func main() {
	for _, v := range lib.Values() {
		fmt.Printf("%s %T\n", which(v), v)
	}

	type Local struct{ X int }

	for _, v := range lib.Unshared() {
		_, a := v.(*struct{ x int })
		_, b := v.(*struct{ L Local })
		fmt.Println(a, b, which(v))
	}

	var f lib.Face = impl{5}
	fmt.Println(f.Get().A, Box[*lib.P]{&lib.P{N: 6}}.V.Get(), Box[impl]{impl{7}}.V.Get().A)
	six := lib.P{N: 6}
	add := six.Add
	fmt.Println(six.Add(struct{ By int }{1}), add(struct{ By int }{2}), lib.P.Add(six, struct{ By int }{3}))
	_, ok := any(impl{}).(lib.Face)
	fmt.Println(ok, reflect.TypeOf(impl{}).Implements(reflect.TypeFor[lib.Face]()))

	rows := []struct{ X int }{{1}, {2}, {3}}
	fmt.Println(lib.Rows(rows), reflect.TypeOf(rows) == reflect.TypeOf(lib.Values()[1]))
	fmt.Println(which(next.Pointer()), next.Is(lib.Values()[0]), next.Is(&struct{ X int }{}), next.Is(&named{}))
	fmt.Println(far.Is(lib.Values()[0]))
	fmt.Println(far.Is(far.Own()))
	own, ok := far.Own().(*struct{ Own int })
	fmt.Println(own.Own, ok)

	one, two := struct{ X int }{1}, any(struct{ X int }{1})
	n := named(one)
	one = struct{ X int }(n)
	fmt.Println(any(one) == two, *lib.Values()[0].(*struct{ X int }) == one, map[any]int{one: 1}[two])
	p := (*struct{ X int })(&n)
	p.X = 8
	fmt.Println(n.X, which(p))
	_, ok = lib.Of(1).(*struct{ V string })
	fmt.Println(ok)
}
