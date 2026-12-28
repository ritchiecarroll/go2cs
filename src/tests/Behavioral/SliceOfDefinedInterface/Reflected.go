package main

import (
	"fmt"
	"reflect"
)

func more() {
	a := append([]Any{}, 5, 2.5, 'x', "s")
	_, isInt := a[0].(int)
	fmt.Printf("%v %T %T %T %T\n", isInt, a[0], a[1], a[2], a[3])
	type pt struct{ X, Y Any }
	fmt.Println(reflect.DeepEqual(gen([]Any{1}), []Any{1}), gen([1]Any{1}) == any([1]Any{1}))
	p := &a
	v := reflect.ValueOf(p).Elem()
	fmt.Println(v.Type(), v.Interface().([]Any)[0], is[[]Any](v.Interface()))
	fmt.Println(is[[]Any](reflect.ValueOf(Holder{A: a}).Field(0).Interface()), is[map[string]Any](reflect.ValueOf(&Holder{M: map[string]Any{}}).Elem().Field(1).Interface()))
	mm := map[string][]Any{"q": {1}}
	it := reflect.ValueOf(mm).MapRange()
	for it.Next() {
		fmt.Println(it.Value().Type(), is[[]Any](it.Value().Interface()), kind(it.Value().Interface()))
	}
	fmt.Println(is[[]Any](reflect.ValueOf(mm).MapIndex(reflect.ValueOf("q")).Interface()), kind(reflect.ValueOf([][]Any{{1}}).Index(0).Interface()))
	fmt.Println(kind(reflect.ValueOf(a).Slice(0, 1).Interface()), kind(reflect.New(reflect.TypeOf(a)).Interface()), kind(reflect.Zero(reflect.TypeOf(a)).Interface()))
	var h Holder
	reflect.ValueOf(&h).Elem().Field(0).Set(reflect.MakeSlice(reflect.TypeOf(a), 2, 2))
	try("set", func() { reflect.ValueOf(&h).Elem().Field(0).Set(reflect.ValueOf([]Else{1})) })
	fmt.Println(len(h.A), h)
	fmt.Println(pt{1, 2})
	ch := make(chan []Any, 1)
	ch <- a
	x, _ := reflect.ValueOf(ch).Recv()
	fmt.Println(x.Type(), kind(x.Interface()), reflect.TypeOf(ch))
	f := func(q []Any) []Any { return q }
	out := reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(a)})
	fmt.Println(out[0].Type(), kind(out[0].Interface()), reflect.TypeOf(f))
	fmt.Println(reflect.TypeOf(a).AssignableTo(reflect.TypeOf([]Else{})), reflect.TypeOf(a).ConvertibleTo(reflect.TypeOf(Named{})), reflect.TypeOf(a).AssignableTo(reflect.TypeOf(Named{})))
	count := reflect.ValueOf(func(q ...Any) int { return len(q) })
	fmt.Println(count.Call([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf("x")})[0], count.CallSlice([]reflect.Value{reflect.ValueOf(a)})[0], count.Type())
	try("slice", func() { count.CallSlice([]reflect.Value{reflect.ValueOf([]Else{1})}) })
	try("equal", func() { fmt.Println(any(a) == any(a)) })
	try("equal func", func() { fmt.Println(any(f) == any(f)) })
	nested := []any{a, []any{1}, map[string]Any{"a": a}}
	for _, n := range nested {
		fmt.Printf("%T ", n)
	}
	fmt.Println()
	for _, n := range []any{a, []any{1}, 5, fmt.Errorf("e")} {
		switch x := n.(type) {
		case []any:
			fmt.Print("plain ", len(x), " ")
		case error:
			fmt.Print("error ", x, " ")
		case any:
			_, ok := x.([]Any)
			fmt.Printf("%T %v ", x, ok)
		}
		switch x := gen(n).(type) {
		case any:
			p := &x
			fmt.Printf("%T ", *p)
			*p = 1
		}
		switch x := n.(type) {
		case int, []any:
			fmt.Print("multi ", x, " ")
		default:
			fmt.Printf("%T ", x)
		}
	}
	fmt.Println()
	defer func() { fmt.Printf("%T\n", recover()) }()
	panic([]Any{1})
}
