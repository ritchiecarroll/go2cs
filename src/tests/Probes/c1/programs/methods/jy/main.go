package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) Arr(a [2]int) [3]string          { return [3]string{"x", "y", "z"} }
func (T) Dir(c <-chan int) chan<- string  { return nil }
func (T) Cb(f func([2]int) [3]string) int { return len(f([2]int{})) }
func (T) Cd(f func(<-chan int)) int       { return 5 }
func (T) Plain(a int, s string) error     { return nil }
func (T) Send(c chan<- int)               {}

type H struct {
	A func([2]int) [3]string
	D func(<-chan int) chan<- string
	S func(chan<- int)
	P func(int, string) error
}
type FA func([2]int) [3]string
type FD func(<-chan int) chan<- string
type FS func(chan<- int)

type I interface {
	Arr(a [2]int) [3]string
	Dir(c <-chan int) chan<- string
}

func arr(a [2]int) [3]string         { return [3]string{} }
func dir(c <-chan int) chan<- string { return nil }
func send(c chan<- int)              {}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func takeA(f func([2]int) [3]string) int         { return len(f([2]int{})) }
func takeD(f func(<-chan int) chan<- string) int { return 1 }
func takeS(f func(chan<- int)) int               { return 2 }
func gen[F any](f F) string                      { return reflect.TypeOf(f).String() }

func main() {
	v := reflect.ValueOf(T{})
	A, D, S, P := v.MethodByName("Arr"), v.MethodByName("Dir"), v.MethodByName("Send"), v.MethodByName("Plain")
	var h H
	hv := reflect.ValueOf(&h).Elem()
	for i, m := range []reflect.Value{A, D, S, P} {
		i, m := i, m
		n := hv.Type().Field(i).Name
		try("set "+n, func() any { hv.Field(i).Set(m); return hv.Field(i).IsNil() })
		try("assignable "+n, func() any { return m.Type().AssignableTo(hv.Field(i).Type()) })
		try("assignable back "+n, func() any { return hv.Field(i).Type().AssignableTo(m.Type()) })
		try("convertible "+n, func() any { return m.Type().ConvertibleTo(hv.Field(i).Type()) })
		try("eq field "+n, func() any { return m.Type() == hv.Field(i).Type() })
		try("eq type field "+n, func() any { return m.Type() == hv.Type().Field(i).Type })
	}
	eqs := map[string][2]reflect.Type{
		"a func":   {A.Type(), reflect.TypeOf(arr)},
		"b func":   {D.Type(), reflect.TypeOf(dir)},
		"c func":   {S.Type(), reflect.TypeOf(send)},
		"d lit":    {A.Type(), reflect.TypeOf(func([2]int) [3]string { return [3]string{} })},
		"e lit":    {D.Type(), reflect.TypeOf(func(<-chan int) chan<- string { return nil })},
		"f lit":    {S.Type(), reflect.TypeOf(func(chan<- int) {})},
		"g mval":   {A.Type(), reflect.TypeOf(T{}.Arr)},
		"h mval":   {D.Type(), reflect.TypeOf(T{}.Dir)},
		"i mval":   {S.Type(), reflect.TypeOf(T{}.Send)},
		"j for":    {A.Type(), reflect.TypeFor[func([2]int) [3]string]()},
		"k for":    {D.Type(), reflect.TypeFor[func(<-chan int) chan<- string]()},
		"l for":    {S.Type(), reflect.TypeFor[func(chan<- int)]()},
		"m nil":    {A.Type(), reflect.TypeOf((func([2]int) [3]string)(nil))},
		"n nil":    {D.Type(), reflect.TypeOf((func(<-chan int) chan<- string)(nil))},
		"o plain":  {P.Type(), reflect.TypeOf(T{}.Plain)},
		"p funcof": {A.Type(), reflect.FuncOf([]reflect.Type{reflect.TypeOf([2]int{})}, []reflect.Type{reflect.TypeOf([3]string{})}, false)},
		"q other":  {D.Type(), reflect.TypeOf(func(chan int) chan string { return nil })},
		"r two":    {A.Type(), reflect.ValueOf(&T{}).MethodByName("Arr").Type()},
		"s ptr":    {S.Type(), reflect.TypeOf((*func(chan<- int))(nil)).Elem()},
		"t in":     {A.Type(), reflect.TypeOf(T.Cb).In(1)},
		"u in":     {A.Type(), reflect.TypeOf(takeA).In(0)},
		"v in":     {D.Type(), reflect.TypeOf(takeD).In(0)},
		"w in":     {S.Type(), reflect.TypeOf(takeS).In(0)},
	}
	for _, k := range []string{"a func", "b func", "c func", "d lit", "e lit", "f lit", "g mval", "h mval", "i mval", "j for", "k for", "l for", "m nil", "n nil", "o plain", "p funcof", "q other", "r two", "s ptr", "t in", "u in", "v in", "w in"} {
		p := eqs[k]
		try(k, func() any { return p[0] == p[1] })
		try(k+" as", func() any { return p[0].AssignableTo(p[1]) })
		try(k+" sa", func() any { return p[1].AssignableTo(p[0]) })
		try(k+" conv", func() any { return p[0].ConvertibleTo(p[1]) })
	}
	for _, c := range []struct {
		n string
		f any
		a reflect.Value
	}{{"A", takeA, A}, {"D", takeD, D}, {"S", takeS, S}} {
		try("call "+c.n, func() any { return reflect.ValueOf(c.f).Call([]reflect.Value{c.a})[0] })
	}
	try("call Cb", func() any { return v.MethodByName("Cb").Call([]reflect.Value{A})[0] })
	try("call Cb arr", func() any { return v.MethodByName("Cb").Call([]reflect.Value{reflect.ValueOf(arr)})[0] })
	try("call Cd", func() any { return v.MethodByName("Cd").Call([]reflect.Value{reflect.ValueOf(func(<-chan int) {})})[0] })
	try("call Arr", func() any { return A.Call([]reflect.Value{reflect.ValueOf([2]int{1, 2})})[0] })
	try("call Arr4", func() any { return A.Call([]reflect.Value{reflect.ValueOf([4]int{1, 2})})[0] })
	try("call Dir", func() any { return D.Call([]reflect.Value{reflect.ValueOf(make(chan int))})[0].Type() })
	try("call Dir ro", func() any { return D.Call([]reflect.Value{reflect.ValueOf((<-chan int)(make(chan int)))})[0].Type() })
	try("call Dir so", func() any { return D.Call([]reflect.Value{reflect.ValueOf((chan<- int)(make(chan int)))})[0].Type() })
	try("call new", func() any { return A.Call([]reflect.Value{reflect.New(A.Type().In(0)).Elem()})[0] })
	try("call zero", func() any { return D.Call([]reflect.Value{reflect.Zero(D.Type().In(0))})[0].IsNil() })
	try("conv FA", func() any { return A.Convert(reflect.TypeFor[FA]()).Type() })
	try("conv FD", func() any { return D.Convert(reflect.TypeFor[FD]()).Type() })
	try("conv FS", func() any { return S.Convert(reflect.TypeFor[FS]()).Type() })
	try("conv lit", func() any { return D.Convert(reflect.TypeOf(func(<-chan int) chan<- string { return nil })).Type() })
	try("append", func() any {
		var s []func(<-chan int) chan<- string
		return reflect.Append(reflect.ValueOf(s), D).Len()
	})
	try("append A", func() any {
		var s []func([2]int) [3]string
		return reflect.Append(reflect.ValueOf(s), A).Len()
	})
	try("setmap", func() any {
		m := map[string]func(chan<- int){}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), S)
		return len(m)
	})
	try("setany", func() any {
		var x any
		reflect.ValueOf(&x).Elem().Set(D)
		_, ok := x.(func(<-chan int) chan<- string)
		_, ok2 := x.(func(chan int) chan string)
		return fmt.Sprintf("%T %v %v", x, ok, ok2)
	})
	try("assert A", func() any { _, ok := A.Interface().(func([2]int) [3]string); return ok })
	try("assert A4", func() any { _, ok := A.Interface().(func([4]int) [3]string); return ok })
	try("assert S", func() any { _, ok := S.Interface().(func(chan<- int)); return ok })
	try("assert FA", func() any { _, ok := A.Interface().(FA); return ok })
	try("switch", func() any {
		switch S.Interface().(type) {
		case func(chan int):
			return "both"
		case func(chan<- int):
			return "send"
		}
		return "none"
	})
	try("gen", func() any { return gen(T{}.Send) + gen(T{}.Arr) })
	var i I = T{}
	iv := reflect.ValueOf(&i).Elem()
	try("iface", func() any {
		return fmt.Sprint(iv.Method(0).Type(), iv.Method(1).Type(), iv.Method(1).Type() == D.Type())
	})
	try("deep", func() any { return reflect.DeepEqual(A.Type(), reflect.TypeOf(arr)) })
	try("swap field", func() any {
		x := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "F", Type: D.Type()}})).Elem()
		x.Field(0).Set(D)
		return x.Type()
	})
	try("makemap", func() any {
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), S.Type()))
		m.SetMapIndex(reflect.ValueOf("a"), S)
		return m.Type()
	})
	try("makeslice", func() any {
		m := reflect.MakeSlice(reflect.SliceOf(A.Type()), 0, 1)
		return reflect.Append(m, A).Type()
	})
}
