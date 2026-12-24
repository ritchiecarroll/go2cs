package main

import (
	"fmt"
	"reflect"
)

type (
	SendOnly chan<- int
	RecvOnly <-chan int
	TwoWay   chan int
	H        struct {
		B chan int
		S chan<- int
		R <-chan int
	}
)

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println(name, f())
}

func fs(c chan<- int) string    { return fmt.Sprintf("%T", c) }
func fr(c <-chan int) string    { return fmt.Sprintf("%T", c) }
func ret(c chan int) <-chan int { return c }

func main() {
	c := make(chan int, 1)
	h := H{c, c, c}
	st, rt, bt := reflect.TypeOf((*chan<- int)(nil)).Elem(), reflect.TypeOf((*<-chan int)(nil)).Elem(), reflect.TypeOf((*chan int)(nil)).Elem()
	fmt.Println(st, rt, bt, st.ChanDir(), rt.ChanDir(), st == rt, st == bt, reflect.TypeFor[chan<- int](), reflect.TypeOf(new(<-chan int)), reflect.TypeOf([]*<-chan int{nil}).Elem())
	rc := make(chan (<-chan int), 2)
	rc <- c
	got, _ := reflect.ValueOf(rc).Recv()
	vals := []struct {
		n   string
		v   reflect.Value
		dir string
	}{
		{"chan", reflect.ValueOf(c), "b"}, {"send", reflect.ValueOf((chan<- int)(c)), "s"}, {"recv", reflect.ValueOf((<-chan int)(c)), "r"},
		{"field B", reflect.ValueOf(h).Field(0), "b"}, {"field S", reflect.ValueOf(h).Field(1), "s"}, {"field R", reflect.ValueOf(h).Field(2), "r"},
		{"map S", reflect.ValueOf(map[int]chan<- int{1: c}).MapIndex(reflect.ValueOf(1)), "s"}, {"elem R", reflect.ValueOf([]<-chan int{c}).Index(0), "r"},
		{"Recv R", got, "r"}, {"SendOnly", reflect.ValueOf(SendOnly(c)), "s"}, {"RecvOnly", reflect.ValueOf(RecvOnly(c)), "r"}, {"TwoWay", reflect.ValueOf(TwoWay(c)), "b"},
		{"nil S", reflect.ValueOf((chan<- int)(nil)), "s"}, {"nil R", reflect.ValueOf((<-chan int)(nil)), "r"},
		{"made S", reflect.ValueOf(c).Convert(reflect.TypeOf((chan<- int)(c))), "s"}, {"Call R", reflect.ValueOf(ret).Call([]reflect.Value{reflect.ValueOf(c)})[0], "r"},
	}
	ptr := map[string]reflect.Type{"s": st, "r": rt}
	val := map[string]reflect.Type{"s": reflect.TypeOf((chan<- int)(c)), "r": reflect.TypeOf((<-chan int)(c))}
	for _, x := range vals {
		for _, d := range []string{"s", "r"} {
			if x.dir != "b" && x.dir != d {
				continue
			}
			for k, ts := range []map[string]reflect.Type{ptr, val} {
				t := ts[d]
				n := fmt.Sprint(x.n, "->", d, k, ":")
				try("New "+n, func() any {
					p := reflect.New(t)
					p.Elem().Set(x.v)
					return fmt.Sprint(p.Elem().Cap(), p.Elem().Type(), p.Type())
				})
				try("New Interface "+n, func() any { p := reflect.New(t); p.Elem().Set(x.v); return fmt.Sprintf("%T", p.Elem().Interface()) })
				try("Convert "+n, func() any {
					w := x.v.Convert(t)
					if d == "s" {
						return cap(w.Interface().(chan<- int))
					}
					return cap(w.Interface().(<-chan int))
				})
				try("ConvertibleTo "+n, func() any {
					return fmt.Sprint(x.v.Type().ConvertibleTo(t), x.v.Type().AssignableTo(t), x.v.CanConvert(t))
				})
				try("Zero "+n, func() any { return reflect.Zero(t).Type() })
			}
			f := any(fs)
			if d == "r" {
				f = fr
			}
			body := func(args []reflect.Value) []reflect.Value {
				a := args[0]
				if d == "s" {
					return []reflect.Value{reflect.ValueOf(fmt.Sprint(a.Type(), cap(a.Interface().(chan<- int))))}
				}
				return []reflect.Value{reflect.ValueOf(fmt.Sprint(a.Type(), cap(a.Interface().(<-chan int))))}
			}
			try("MakeFunc "+x.n+"->"+d+":", func() any { return reflect.MakeFunc(reflect.TypeOf(f), body).Call([]reflect.Value{x.v})[0] })
		}
	}
	g := reflect.MakeFunc(reflect.TypeOf(fs), func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(fmt.Sprintf("%T %v", a[0].Interface(), a[0].Type()))}
	}).Interface().(func(chan<- int) string)
	fmt.Println(g(c), g(nil))
	for _, x := range vals {
		try("wrong New "+x.n, func() any { p := reflect.New(reflect.TypeOf(c)); p.Elem().Set(x.v); return "set" })
		try("wrong Convert "+x.n, func() any { return x.v.Convert(reflect.TypeOf(c)).Type() })
	}
}
