package main

import (
	"fmt"
	"reflect"
)

type nest struct {
	A [2][]Any
	B map[[2]string][]<-chan int
	C []struct{ D []Any }
	E *[3]Any
	F []func(...Any) (<-chan int, error)
}

func lift[T any](v []T) any { return v }

func types(vs ...any) {
	for _, v := range vs {
		t := reflect.TypeOf(v)
		fmt.Printf("%T | %v | %v\n", v, t, t.Kind())
	}
}

func arrays() {
	c := make(chan int)
	var s [][2]<-chan int
	var m map[[2]string][3]Any
	var p *[2]Any
	var pp **[]Any
	var ps []*[3]Any
	types(s, m, p, pp, ps, [2][]Any{}, [2][3]Any{}, [][2]<-chan int{{c}}, map[[1]<-chan int][]Any{}, &[2]Any{}, []struct{ D []Any }{}, struct{ X [2]Any }{})
	types(func(...<-chan int) {}, func(a [2]Any, b ...[]Any) (x []Any, err error) { return }, make(chan []Any), make(<-chan []Any), make(chan<- [2]<-chan int), (*<-chan int)(nil), []error{nil}, map[error]Any{})
	t := reflect.TypeOf(nest{})
	for i := range t.NumField() {
		fmt.Println(t.Field(i).Type)
	}
	fmt.Println(reflect.TypeOf([2]Any{}).Len(), reflect.TypeOf([2]Any{}).Elem(), reflect.TypeOf(p).Elem().Len(), reflect.TypeOf(s).Elem().Len(), reflect.TypeOf(m).Key().Len(), reflect.TypeOf(m).Elem().Len())
	var x any = [2]Any{1, 2}
	_, a := x.([2]Any)
	_, b := x.([3]Any)
	_, d := x.([2]any)
	fmt.Println(a, b, d)
	switch y := x.(type) {
	case [3]Any:
		fmt.Println("3", y)
	case [2]any:
		fmt.Println("any", y)
	case [2]Any:
		y[0] = 5
		fmt.Println("2", y, x)
	}
	x = make(chan []Any, 1)
	_, a = x.(chan []any)
	_, b = x.(chan []Any)
	_, d = x.(<-chan []Any)
	fmt.Println(a, b, d)
	switch x.(type) {
	case chan []any:
		fmt.Println("any")
	case <-chan []Any:
		fmt.Println("recv")
	case chan []Any:
		fmt.Println("Any")
	}
	f := func(q []Any) int { return len(q) }
	x = f
	_, a = x.(func([]any) int)
	g, b := x.(func([]Any) int)
	fmt.Println(a, b, g([]Any{1}))
	x = lift([]Any{1})
	fmt.Println(len(x.([]Any)))
	x = &s
	*x.(*[][2]<-chan int) = append(s, [2]<-chan int{c})
	fmt.Println(len(s), reflect.ValueOf(x).Elem().Index(0).Index(0).Type())
	z := reflect.Zero(reflect.TypeOf([2]Any{}))
	fmt.Println(z.Type(), z.Len(), z.Interface() == any([2]Any{}), reflect.New(reflect.TypeOf([2]<-chan int{})).Elem().Index(1).Type())
}
