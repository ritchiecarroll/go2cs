package main

import (
	"fmt"
	"reflect"
)

type V struct{}
type W struct{ V }
type P struct{ *V }
type F struct {
	A func(V, <-chan int) chan<- string
	B func(W, <-chan int) chan<- string
	C func(*V, <-chan int) <-chan int
	D func(*W, <-chan int) <-chan int
}

func (V) Dir(c <-chan int) chan<- string { return nil }
func (*V) Ptr(c <-chan int) <-chan int   { return c }
func (*V) Cb(f func(<-chan int)) int     { return 1 }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func takeB(f func(W, <-chan int) chan<- string) int { return 1 }
func takeD(f func(*W, <-chan int) <-chan int) int   { return 2 }

func main() {
	var fs F
	fv := reflect.ValueOf(&fs).Elem()
	exprs := []any{V.Dir, W.Dir, (*V).Ptr, (*W).Ptr}
	for i, x := range []any{V{}, W{}, &V{}, &W{}, P{&V{}}, &P{&V{}}} {
		t := reflect.TypeOf(x)
		for k := range t.NumMethod() {
			m := t.Method(k)
			n := fmt.Sprint(t, ".", m.Name)
			try(n, func() any { return m.Type })
			try(n+" func", func() any { return m.Func.Type() })
			if m.Name == "Cb" {
				try(n+" cb", func() any {
					return m.Func.Call([]reflect.Value{reflect.ValueOf(x), reflect.ValueOf(func(<-chan int) {})})[0]
				})
				continue
			}
			for a, arg := range []any{make(chan int), (<-chan int)(make(chan int))} {
				try(n+fmt.Sprint(" call", a), func() any { return m.Func.Call([]reflect.Value{reflect.ValueOf(x), reflect.ValueOf(arg)})[0].Kind() })
			}
			try(n+" zero", func() any {
				return m.Func.Call([]reflect.Value{reflect.ValueOf(x), reflect.Zero(m.Type.In(1))})[0].Kind()
			})
			try(n+" out", func() any {
				return m.Func.Call([]reflect.Value{reflect.ValueOf(x), reflect.New(m.Type.In(1)).Elem()})[0].Type()
			})
			try(n+" make", func() any {
				f := reflect.MakeFunc(m.Type, func(a []reflect.Value) []reflect.Value { return m.Func.Call(a) })
				return f.Call([]reflect.Value{reflect.ValueOf(x), reflect.ValueOf(make(chan int))})[0].Kind()
			})
			if i < 4 && ((i < 2) == (m.Name == "Dir")) {
				e := reflect.TypeOf(exprs[i])
				try(n+" expr", func() any { return m.Type == e })
				try(n+" field", func() any { return m.Type == fv.Type().Field(i).Type })
				try(n+" set", func() any { fv.Field(i).Set(m.Func); return fv.Field(i).IsNil() })
				try(n+" set expr", func() any { fv.Field(i).Set(reflect.ValueOf(exprs[i])); return fv.Field(i).IsNil() })
				try(n+" nil", func() any { return m.Type == reflect.Zero(fv.Type().Field(i).Type).Type() })
				try(n+" iface", func() any { return fmt.Sprintf("%T", m.Func.Interface()) })
			}
		}
	}
	try("takeB", func() any { return reflect.ValueOf(takeB).Call([]reflect.Value{reflect.ValueOf(W.Dir)})[0] })
	try("takeD", func() any { return reflect.ValueOf(takeD).Call([]reflect.Value{reflect.ValueOf((*W).Ptr)})[0] })
	try("takeB m", func() any { return reflect.ValueOf(takeB).Call([]reflect.Value{reflect.TypeOf(W{}).Method(0).Func})[0] })
	try("assert", func() any { _, ok := any(W.Dir).(func(W, <-chan int) chan<- string); return ok })
	try("assert2", func() any { _, ok := any(W.Dir).(func(W, chan int) chan string); return ok })
	try("printf", func() any { return fmt.Sprintf("%T %T %T", W.Dir, (*W).Ptr, (*V).Ptr) })
}
