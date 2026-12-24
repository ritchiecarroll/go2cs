package main

import (
	"fmt"
	"reflect"
)

// A channel type with a direction that reflect is given by itself, `reflect.TypeOf((*chan<- int)(nil)).Elem()` or
// TypeFor: a variable that New makes of it takes such a channel, Convert to it gives one, and a func of MakeFunc has its
// arguments in its own parameters' directions. A type that comes from a container does not say its direction in C#, and
// what New makes of it takes the channel all the same (clone).
type (
	SendOnly chan<- int
	RecvOnly <-chan int
	TwoWay   chan int
	holder   struct {
		B chan int
		S chan<- int
		R <-chan int
	}
)

func fs(c chan<- int) string    { return fmt.Sprintf("%T", c) }
func fr(c <-chan int) string    { return fmt.Sprintf("%T", c) }
func ret(c chan int) <-chan int { return c }

func types() {
	c := make(chan int, 1)
	h := holder{c, c, c}
	st, rt, bt := reflect.TypeOf((*chan<- int)(nil)).Elem(), reflect.TypeOf((*<-chan int)(nil)).Elem(), reflect.TypeOf((*chan int)(nil)).Elem()
	fmt.Println(st, rt, bt, st.ChanDir(), rt.ChanDir(), st == rt, st == bt, reflect.TypeFor[chan<- int](), reflect.TypeOf(new(<-chan int)))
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

	r := make(chan int, 2)
	p := (<-chan int)(r)
	d := deep{R: r, W: r, B: r, Rs: []<-chan int{r, nil}, Ws: []chan<- int{r}, A: [1]<-chan int{r}, M: map[string]chan<- int{"a": r},
		MR: map[string]<-chan int{"b": r}, P: &p, F: fr, I: (<-chan int)(r)}
	e := clone(reflect.ValueOf(d)).Interface().(deep)
	r <- 7
	fmt.Println(cap(e.R), cap(e.W), cap(e.B), len(e.Rs), cap(e.Rs[0]), e.Rs[1] == nil, cap(e.Ws[0]), cap(e.A[0]), cap(e.M["a"]), cap(e.MR["b"]))
	fmt.Println(e.P != d.P, *e.P == *d.P, <-e.Rs[0], e.F(r), e.I == d.I, fmt.Sprintf("%T %T %T", e.R, e.W, e.I))
}

type deep struct {
	R  <-chan int
	W  chan<- int
	B  chan int
	Rs []<-chan int
	Ws []chan<- int
	A  [1]<-chan int
	M  map[string]chan<- int
	MR map[string]<-chan int
	P  *<-chan int
	F  func(<-chan int) string
	I  any
}

// clone is a deep copy as libraries write it.
func clone(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Slice:
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			out.Index(i).Set(clone(v.Index(i)))
		}
		return out
	case reflect.Array:
		out := reflect.New(v.Type()).Elem()
		for i := range v.Len() {
			out.Index(i).Set(clone(v.Index(i)))
		}
		return out
	case reflect.Map:
		out := reflect.MakeMapWithSize(v.Type(), v.Len())
		for it := v.MapRange(); it.Next(); {
			out.SetMapIndex(it.Key(), clone(it.Value()))
		}
		return out
	case reflect.Pointer:
		out := reflect.New(v.Type().Elem())
		out.Elem().Set(clone(v.Elem()))
		return out
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		for i := range v.NumField() {
			out.Field(i).Set(clone(v.Field(i)))
		}
		return out
	default:
		out := reflect.New(v.Type()).Elem()
		out.Set(v)
		return out
	}
}
