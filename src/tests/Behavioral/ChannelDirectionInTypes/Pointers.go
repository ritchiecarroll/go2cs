package main

import (
	"fmt"
	"reflect"
)

type ptrs struct {
	P *<-chan int
	Q **chan<- int
}

func ptr(n string, v any) {
	_, b := v.(*chan int)
	_, r := v.(*<-chan int)
	_, s := v.(*chan<- int)
	k := "none"
	switch v.(type) {
	case *chan int:
		k = "both"
	case *<-chan int:
		k = "recv"
	case *chan<- int:
		k = "send"
	}
	fmt.Printf("%s %t %t %t %s %T %v\n", n, b, r, s, k, v, reflect.TypeOf(v).Elem())
}

func pointers() {
	c := make(chan int, 1)
	var r <-chan int = c
	var s chan<- int = c
	ptr("recv", &r)
	ptr("send", &s)
	ptr("new", new(<-chan int))
	ptr("nil", (*<-chan int)(nil))
	var p *chan<- int
	ptr("nil var", p)
	ptr("reflect new", reflect.New(reflect.TypeOf(r)).Interface())
	ptr("reflect addr", reflect.ValueOf(&r).Elem().Addr().Interface())
	ptr("ptr to", reflect.Zero(reflect.PointerTo(reflect.TypeOf(s))).Interface())
	x := ptrs{P: &r}
	ptr("field", x.P)
	ptr("reflect field", reflect.ValueOf(x).Field(0).Interface())
	fmt.Println(reflect.TypeOf(x).Field(0).Type, reflect.TypeOf(x).Field(1).Type, reflect.TypeOf(&p), any(&r) == any(&r), any(&r) == any(&s))
	_ = any(&r).(*<-chan int)
	c <- 3
	fmt.Println(<-*any(&r).(*<-chan int))
	q := &s
	pp := &q
	_, ok := any(pp).(**chan<- int)
	_, ok2 := any(pp).(**<-chan int)
	fmt.Printf("%T %t %t\n", pp, ok, ok2)
	*reflect.ValueOf(&r).Interface().(*<-chan int) = nil
	fmt.Println(r == nil, reflect.TypeOf(&r), reflect.TypeFor[*<-chan int](), reflect.TypeFor[*<-chan int]() == reflect.TypeOf(&r))
	m := map[any]int{&s: 1}
	fmt.Println(m[&s])
	mk := reflect.MakeFunc(reflect.TypeOf(func(<-chan int) {}), func([]reflect.Value) []reflect.Value { return nil }).Interface()
	_, a := mk.(func(<-chan int))
	_, b := mk.(func(chan int))
	_, d := mk.(func(chan<- int))
	fmt.Printf("%T %t %t %t\n", mk, a, b, d)
	nf := reflect.Zero(reflect.TypeOf(func(<-chan int) {})).Interface()
	_, a = nf.(func(<-chan int))
	_, b = nf.(func(chan int))
	fmt.Printf("%T %t %t\n", nf, a, b)
	fo := reflect.New(reflect.FuncOf([]reflect.Type{reflect.TypeOf(s)}, nil, false)).Elem().Interface()
	_, a = fo.(func(chan<- int))
	_, b = fo.(func(<-chan int))
	fmt.Printf("%T %t %t\n", fo, a, b)
	fl := func(<-chan int) (chan<- int, error) { return nil, nil }
	fv := reflect.ValueOf(&fl).Elem().Interface()
	_, a = fv.(func(<-chan int) (chan<- int, error))
	_, b = fv.(func(chan int) (chan int, error))
	fmt.Printf("%T %t %t\n", fv, a, b)
}
