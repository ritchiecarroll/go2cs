package main

import (
	"fmt"
	"reflect"

	"example/eif/lib"
)

type local interface{}

type list []lib.Any

type holder struct {
	lib.Any
	m map[string]lib.Any
}

func gen[T any](x any) (T, bool) { v, ok := x.(T); return v, ok }

func kind(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int:
		return "int"
	case lib.Any:
		return fmt.Sprintf("any %T", v)
	}
	return "none"
}

func main() {
	var x any = "s"
	a, ok := x.(lib.Any)
	fmt.Println(a, ok)
	b := x.(lib.Same)
	c, _ := x.(lib.Alias)
	d, _ := x.(local)
	fmt.Println(b, c, d, x.(lib.Any))
	x = nil
	a, ok = x.(lib.Any)
	fmt.Println(a == nil, ok, kind(nil), kind(1), kind("q"))
	func() {
		defer func() { fmt.Println(recover() != nil) }()
		_ = x.(lib.Any)
	}()
	l := list{1, "b", lib.Any(2.5)}
	h := holder{Any: 3, m: map[string]lib.Any{"k": l}}
	p := lib.Pair{1, "z"}
	fmt.Println(l, h, p, lib.Id(7), len(h.m))
	fmt.Println(gen[lib.Any]("g"))
	fmt.Println(new(lib.Any) != nil, *new(lib.Any), make([]lib.Any, 2), make(chan lib.Any, 1) != nil)
	f := func(v lib.Any) lib.Any { return v }
	var arr [2]lib.Any
	arr[0] = f(1)
	q := &arr[0]
	*q = "w"
	fmt.Println(arr, reflect.TypeOf(arr).Len(), []lib.Same{1}, [...]lib.Any{1, 2})
	ptr, ok := any(q).(*lib.Any)
	fmt.Println(*ptr, ok)
	sl, ok := any([]lib.Any{1}).([]lib.Any)
	fmt.Println(sl, ok)
	fn, ok := any(f).(func(lib.Any) lib.Any)
	fmt.Println(fn("c"), ok)
}
