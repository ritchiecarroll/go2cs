package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) Recv(c <-chan int) bool           { return c == nil }
func (T) Send(c chan<- int) bool           { return c == nil }
func (T) Both(c chan int) bool             { return c == nil }
func (T) Many(n int, c ...<-chan int) int  { return len(c) }
func (T) In(f func(<-chan int)) bool       { return f == nil }
func (T) Sl(f []<-chan int) bool           { return f == nil }
func (T) St(f struct{ C <-chan int }) bool { return f.C == nil }
func recv(c <-chan int) bool               { return c == nil }

type E struct{ T }
type I interface{ Recv(<-chan int) bool }

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	var i I = T{}
	for _, x := range []struct {
		n string
		f reflect.Value
	}{
		{"Recv", reflect.ValueOf(T{}).MethodByName("Recv")}, {"Send", reflect.ValueOf(T{}).MethodByName("Send")}, {"Both", reflect.ValueOf(T{}).MethodByName("Both")},
		{"In", reflect.ValueOf(T{}).MethodByName("In")}, {"Sl", reflect.ValueOf(T{}).MethodByName("Sl")}, {"St", reflect.ValueOf(T{}).MethodByName("St")},
		{"promoted", reflect.ValueOf(E{}).MethodByName("Recv")}, {"pointer", reflect.ValueOf(&T{}).MethodByName("Recv")},
		{"method value", reflect.ValueOf(T{}.Recv)}, {"func", reflect.ValueOf(recv)}, {"literal", reflect.ValueOf(func(c <-chan int) bool { return c == nil })},
		{"iface", reflect.ValueOf(&i).Elem().Method(0)}, {"nil iface type", reflect.ValueOf(i).Method(0)},
	} {
		in := x.f.Type().In(0)
		try(x.n+" Zero", func() any { return x.f.Call([]reflect.Value{reflect.Zero(in)})[0] })
		try(x.n+" New", func() any { return x.f.Call([]reflect.Value{reflect.New(in).Elem()})[0] })
		if in.Kind() == reflect.Chan {
			try(x.n+" chan", func() any { return x.f.Call([]reflect.Value{reflect.ValueOf(make(chan int))})[0] })
			try(x.n+" recv", func() any {
				return x.n == "Send" || x.f.Call([]reflect.Value{reflect.ValueOf((<-chan int)(make(chan int)))})[0].Bool()
			})
			try(x.n+" MakeChan", func() any {
				return x.f.Call([]reflect.Value{reflect.MakeChan(reflect.ChanOf(reflect.BothDir, in.Elem()), 1)})[0]
			})
		}
	}
	m, _ := reflect.TypeOf(T{}).MethodByName("Recv")
	try("Method.Func Zero", func() any { return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), reflect.Zero(m.Type.In(1))})[0] })
	f := reflect.ValueOf(T{}).MethodByName("Recv")
	try("bound type, own zero", func() any { return f.Call([]reflect.Value{reflect.Zero(m.Type.In(1))})[0] })
	try("Many", func() any {
		v := reflect.ValueOf(T{}).MethodByName("Many")
		return v.Call([]reflect.Value{reflect.ValueOf(1), reflect.Zero(v.Type().In(1).Elem())})[0]
	})
}
