// A channel of each direction, put by reflect into a slot of each direction. One line a unit: what the slot's owner
// can then do with it, or the panic.
package main

import (
	"fmt"
	"reflect"
)

type SendOnly chan<- int
type RecvOnly <-chan int
type TwoWay chan int

var base = make(chan int, 1)

func useBoth(c chan int) string {
	if c == nil {
		return "nil"
	}
	c <- 9
	return fmt.Sprint("both ", <-c)
}

func useSend(c chan<- int) string {
	if c == nil {
		return "nil"
	}
	c <- 7
	return fmt.Sprint("sent ", <-base)
}

func useRecv(c <-chan int) string {
	if c == nil {
		return "nil"
	}
	base <- 8
	return fmt.Sprint("got ", <-c)
}

type T struct{}

type holder struct {
	B chan int
	S chan<- int
	R <-chan int
}

type slot struct {
	name string
	do   func(v reflect.Value) string
}

var key = reflect.ValueOf("k")

func one(v reflect.Value) []reflect.Value { return []reflect.Value{v} }

func f_bi(c chan int) string            { return useBoth(c) }
func fv_bi(cs ...chan int) string       { return useBoth(cs[0]) }
func fx_bi(s string, c chan int) string { return s + useBoth(c) }
func (T) Mbi(c chan int) string         { return useBoth(c) }
func (*T) PMbi(c chan int) string       { return useBoth(c) }

type I_bi interface{ Mbi(c chan int) string }

var slots_bi = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_bi).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c chan int) string { return useBoth(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_bi).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mbi").Call(one(v))[0].String() }},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMbi").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mbi).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mbi).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mbi")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_bi = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mbi").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_bi = T{}
		return reflect.ValueOf(i.Mbi).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_bi), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useBoth(args[0].Interface().(chan int)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_bi).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]chan int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useBoth(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]chan int
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useBoth(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F chan int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useBoth(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F chan int }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useBoth(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c chan int
		reflect.ValueOf(&c).Elem().Set(v)
		return useBoth(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*chan int)(nil)).Elem())
		p.Elem().Set(v)
		return useBoth(*(p.Interface().(*chan int)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]chan int{make([]chan int, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useBoth(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]chan int(nil)), 1, 1)
		s.Index(0).Set(v)
		return useBoth(s.Interface().([]chan int)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]chan int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useBoth(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]chan int(nil)))
		m.SetMapIndex(key, v)
		return useBoth(m.Interface().(map[string]chan int)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]chan int(nil)), v).Interface().([]chan int)
		return useBoth(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (chan int), 1)
		reflect.ValueOf(cc).Send(v)
		return useBoth(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useBoth(v.Convert(reflect.TypeOf((*chan int)(nil)).Elem()).Interface().(chan int))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(chan int)
		if !ok {
			return "not this type"
		}
		return useBoth(c)
	}},
}

func f_so(c chan<- int) string            { return useSend(c) }
func fv_so(cs ...chan<- int) string       { return useSend(cs[0]) }
func fx_so(s string, c chan<- int) string { return s + useSend(c) }
func (T) Mso(c chan<- int) string         { return useSend(c) }
func (*T) PMso(c chan<- int) string       { return useSend(c) }

type I_so interface{ Mso(c chan<- int) string }

var slots_so = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_so).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c chan<- int) string { return useSend(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_so).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mso").Call(one(v))[0].String() }},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMso").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mso).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mso).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mso")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_so = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mso").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_so = T{}
		return reflect.ValueOf(i.Mso).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_so), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useSend(args[0].Interface().(chan<- int)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_so).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]chan<- int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useSend(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]chan<- int
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useSend(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F chan<- int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useSend(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F chan<- int }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useSend(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c chan<- int
		reflect.ValueOf(&c).Elem().Set(v)
		return useSend(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*chan<- int)(nil)).Elem())
		p.Elem().Set(v)
		return useSend(*(p.Interface().(*chan<- int)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]chan<- int{make([]chan<- int, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useSend(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]chan<- int(nil)), 1, 1)
		s.Index(0).Set(v)
		return useSend(s.Interface().([]chan<- int)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]chan<- int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useSend(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]chan<- int(nil)))
		m.SetMapIndex(key, v)
		return useSend(m.Interface().(map[string]chan<- int)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]chan<- int(nil)), v).Interface().([]chan<- int)
		return useSend(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (chan<- int), 1)
		reflect.ValueOf(cc).Send(v)
		return useSend(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useSend(v.Convert(reflect.TypeOf((*chan<- int)(nil)).Elem()).Interface().(chan<- int))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(chan<- int)
		if !ok {
			return "not this type"
		}
		return useSend(c)
	}},
}

func f_ro(c <-chan int) string            { return useRecv(c) }
func fv_ro(cs ...<-chan int) string       { return useRecv(cs[0]) }
func fx_ro(s string, c <-chan int) string { return s + useRecv(c) }
func (T) Mro(c <-chan int) string         { return useRecv(c) }
func (*T) PMro(c <-chan int) string       { return useRecv(c) }

type I_ro interface{ Mro(c <-chan int) string }

var slots_ro = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_ro).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c <-chan int) string { return useRecv(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_ro).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mro").Call(one(v))[0].String() }},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMro").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mro).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mro).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mro")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_ro = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mro").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_ro = T{}
		return reflect.ValueOf(i.Mro).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_ro), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useRecv(args[0].Interface().(<-chan int)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_ro).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]<-chan int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useRecv(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]<-chan int
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useRecv(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F <-chan int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useRecv(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F <-chan int }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useRecv(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c <-chan int
		reflect.ValueOf(&c).Elem().Set(v)
		return useRecv(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*<-chan int)(nil)).Elem())
		p.Elem().Set(v)
		return useRecv(*(p.Interface().(*<-chan int)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]<-chan int{make([]<-chan int, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useRecv(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]<-chan int(nil)), 1, 1)
		s.Index(0).Set(v)
		return useRecv(s.Interface().([]<-chan int)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]<-chan int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useRecv(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]<-chan int(nil)))
		m.SetMapIndex(key, v)
		return useRecv(m.Interface().(map[string]<-chan int)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]<-chan int(nil)), v).Interface().([]<-chan int)
		return useRecv(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (<-chan int), 1)
		reflect.ValueOf(cc).Send(v)
		return useRecv(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useRecv(v.Convert(reflect.TypeOf((*<-chan int)(nil)).Elem()).Interface().(<-chan int))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(<-chan int)
		if !ok {
			return "not this type"
		}
		return useRecv(c)
	}},
}

func f_nso(c SendOnly) string            { return useSend(c) }
func fv_nso(cs ...SendOnly) string       { return useSend(cs[0]) }
func fx_nso(s string, c SendOnly) string { return s + useSend(c) }
func (T) Mnso(c SendOnly) string         { return useSend(c) }
func (*T) PMnso(c SendOnly) string       { return useSend(c) }

type I_nso interface{ Mnso(c SendOnly) string }

var slots_nso = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_nso).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c SendOnly) string { return useSend(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_nso).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string {
		return reflect.ValueOf(T{}).MethodByName("Mnso").Call(one(v))[0].String()
	}},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMnso").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mnso).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mnso).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mnso")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_nso = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mnso").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_nso = T{}
		return reflect.ValueOf(i.Mnso).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_nso), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useSend(args[0].Interface().(SendOnly)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_nso).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]SendOnly, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useSend(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]SendOnly
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useSend(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F SendOnly }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useSend(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F SendOnly }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useSend(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c SendOnly
		reflect.ValueOf(&c).Elem().Set(v)
		return useSend(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*SendOnly)(nil)).Elem())
		p.Elem().Set(v)
		return useSend(*(p.Interface().(*SendOnly)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]SendOnly{make([]SendOnly, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useSend(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]SendOnly(nil)), 1, 1)
		s.Index(0).Set(v)
		return useSend(s.Interface().([]SendOnly)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]SendOnly{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useSend(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]SendOnly(nil)))
		m.SetMapIndex(key, v)
		return useSend(m.Interface().(map[string]SendOnly)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]SendOnly(nil)), v).Interface().([]SendOnly)
		return useSend(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (SendOnly), 1)
		reflect.ValueOf(cc).Send(v)
		return useSend(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useSend(v.Convert(reflect.TypeOf((*SendOnly)(nil)).Elem()).Interface().(SendOnly))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(SendOnly)
		if !ok {
			return "not this type"
		}
		return useSend(c)
	}},
}

func f_nro(c RecvOnly) string            { return useRecv(c) }
func fv_nro(cs ...RecvOnly) string       { return useRecv(cs[0]) }
func fx_nro(s string, c RecvOnly) string { return s + useRecv(c) }
func (T) Mnro(c RecvOnly) string         { return useRecv(c) }
func (*T) PMnro(c RecvOnly) string       { return useRecv(c) }

type I_nro interface{ Mnro(c RecvOnly) string }

var slots_nro = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_nro).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c RecvOnly) string { return useRecv(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_nro).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string {
		return reflect.ValueOf(T{}).MethodByName("Mnro").Call(one(v))[0].String()
	}},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMnro").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mnro).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mnro).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mnro")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_nro = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mnro").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_nro = T{}
		return reflect.ValueOf(i.Mnro).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_nro), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useRecv(args[0].Interface().(RecvOnly)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_nro).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]RecvOnly, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useRecv(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]RecvOnly
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useRecv(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F RecvOnly }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useRecv(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F RecvOnly }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useRecv(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c RecvOnly
		reflect.ValueOf(&c).Elem().Set(v)
		return useRecv(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*RecvOnly)(nil)).Elem())
		p.Elem().Set(v)
		return useRecv(*(p.Interface().(*RecvOnly)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]RecvOnly{make([]RecvOnly, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useRecv(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]RecvOnly(nil)), 1, 1)
		s.Index(0).Set(v)
		return useRecv(s.Interface().([]RecvOnly)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]RecvOnly{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useRecv(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]RecvOnly(nil)))
		m.SetMapIndex(key, v)
		return useRecv(m.Interface().(map[string]RecvOnly)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]RecvOnly(nil)), v).Interface().([]RecvOnly)
		return useRecv(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (RecvOnly), 1)
		reflect.ValueOf(cc).Send(v)
		return useRecv(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useRecv(v.Convert(reflect.TypeOf((*RecvOnly)(nil)).Elem()).Interface().(RecvOnly))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(RecvOnly)
		if !ok {
			return "not this type"
		}
		return useRecv(c)
	}},
}

func f_nbi(c TwoWay) string            { return useBoth(c) }
func fv_nbi(cs ...TwoWay) string       { return useBoth(cs[0]) }
func fx_nbi(s string, c TwoWay) string { return s + useBoth(c) }
func (T) Mnbi(c TwoWay) string         { return useBoth(c) }
func (*T) PMnbi(c TwoWay) string       { return useBoth(c) }

type I_nbi interface{ Mnbi(c TwoWay) string }

var slots_nbi = []slot{
	{"call a declared func", func(v reflect.Value) string { return reflect.ValueOf(f_nbi).Call(one(v))[0].String() }},
	{"call a func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c TwoWay) string { return useBoth(c) }).Call(one(v))[0].String()
	}},
	{"call a declared func, second parameter", func(v reflect.Value) string {
		return reflect.ValueOf(fx_nbi).Call([]reflect.Value{reflect.ValueOf(""), v})[0].String()
	}},
	{"call a method by name", func(v reflect.Value) string {
		return reflect.ValueOf(T{}).MethodByName("Mnbi").Call(one(v))[0].String()
	}},
	{"call a pointer method by name", func(v reflect.Value) string {
		return reflect.ValueOf(&T{}).MethodByName("PMnbi").Call(one(v))[0].String()
	}},
	{"call a bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mnbi).Call(one(v))[0].String() }},
	{"call a method expression", func(v reflect.Value) string {
		return reflect.ValueOf(T.Mnbi).Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call a method of the type", func(v reflect.Value) string {
		m, _ := reflect.TypeOf(T{}).MethodByName("Mnbi")
		return m.Func.Call([]reflect.Value{reflect.ValueOf(T{}), v})[0].String()
	}},
	{"call an interface's method", func(v reflect.Value) string {
		var i I_nbi = T{}
		return reflect.ValueOf(&i).Elem().MethodByName("Mnbi").Call(one(v))[0].String()
	}},
	{"call an interface's bound method value", func(v reflect.Value) string {
		var i I_nbi = T{}
		return reflect.ValueOf(i.Mnbi).Call(one(v))[0].String()
	}},
	{"call a MakeFunc", func(v reflect.Value) string {
		f := reflect.MakeFunc(reflect.TypeOf(f_nbi), func(args []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(useBoth(args[0].Interface().(TwoWay)))}
		})
		return f.Call(one(v))[0].String()
	}},
	{"call a variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_nbi).Call(one(v))[0].String() }},
	{"set a slice element", func(v reflect.Value) string {
		s := make([]TwoWay, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return useBoth(s[0])
	}},
	{"set an array element", func(v reflect.Value) string {
		var a [1]TwoWay
		reflect.ValueOf(&a).Elem().Index(0).Set(v)
		return useBoth(a[0])
	}},
	{"set a struct field", func(v reflect.Value) string {
		var h struct{ F TwoWay }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return useBoth(h.F)
	}},
	{"set a field of a slice element", func(v reflect.Value) string {
		s := make([]struct{ F TwoWay }, 1)
		reflect.ValueOf(s).Index(0).Field(0).Set(v)
		return useBoth(s[0].F)
	}},
	{"set a variable", func(v reflect.Value) string {
		var c TwoWay
		reflect.ValueOf(&c).Elem().Set(v)
		return useBoth(c)
	}},
	{"set a reflect.New", func(v reflect.Value) string {
		p := reflect.New(reflect.TypeOf((*TwoWay)(nil)).Elem())
		p.Elem().Set(v)
		return useBoth(*(p.Interface().(*TwoWay)))
	}},
	{"set an element of a slice in a slice", func(v reflect.Value) string {
		s := [][]TwoWay{make([]TwoWay, 1)}
		reflect.ValueOf(s).Index(0).Index(0).Set(v)
		return useBoth(s[0][0])
	}},
	{"set an element of a made slice", func(v reflect.Value) string {
		s := reflect.MakeSlice(reflect.TypeOf([]TwoWay(nil)), 1, 1)
		s.Index(0).Set(v)
		return useBoth(s.Interface().([]TwoWay)[0])
	}},
	{"set a map entry", func(v reflect.Value) string {
		m := map[string]TwoWay{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return useBoth(m["k"])
	}},
	{"set an entry of a made map", func(v reflect.Value) string {
		m := reflect.MakeMap(reflect.TypeOf(map[string]TwoWay(nil)))
		m.SetMapIndex(key, v)
		return useBoth(m.Interface().(map[string]TwoWay)["k"])
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]TwoWay(nil)), v).Interface().([]TwoWay)
		return useBoth(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (TwoWay), 1)
		reflect.ValueOf(cc).Send(v)
		return useBoth(<-cc)
	}},
	{"convert", func(v reflect.Value) string {
		return useBoth(v.Convert(reflect.TypeOf((*TwoWay)(nil)).Elem()).Interface().(TwoWay))
	}},
	{"set an interface, then assert", func(v reflect.Value) string {
		var x any
		reflect.ValueOf(&x).Elem().Set(v)
		c, ok := x.(TwoWay)
		if !ok {
			return "not this type"
		}
		return useBoth(c)
	}},
}

type source struct {
	name string
	mk   func() reflect.Value
}

var sources = []source{
	{"chan int", func() reflect.Value { return reflect.ValueOf(base) }},
	{"chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(base)) }},
	{"<-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(base)) }},
	{"SendOnly", func() reflect.Value { return reflect.ValueOf(SendOnly(base)) }},
	{"RecvOnly", func() reflect.Value { return reflect.ValueOf(RecvOnly(base)) }},
	{"TwoWay", func() reflect.Value { return reflect.ValueOf(TwoWay(base)) }},
	{"chan int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(0) }},
	{"chan<- int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(1) }},
	{"<-chan int out of a struct field", func() reflect.Value { return reflect.ValueOf(holder{base, base, base}).Field(2) }},
	{"<-chan int out of a slice", func() reflect.Value { return reflect.ValueOf([]<-chan int{base}).Index(0) }},
	{"chan<- int out of a map", func() reflect.Value {
		return reflect.ValueOf(map[int]chan<- int{0: base}).MapIndex(reflect.ValueOf(0))
	}},
	{"<-chan int received from a channel", func() reflect.Value {
		cc := make(chan (<-chan int), 1)
		cc <- base
		v, _ := reflect.ValueOf(cc).Recv()
		return v
	}},
	{"<-chan int returned by a call", func() reflect.Value {
		return reflect.ValueOf(func() <-chan int { return base }).Call(nil)[0]
	}},
	{"chan<- int by Convert", func() reflect.Value {
		return reflect.ValueOf(base).Convert(reflect.ChanOf(reflect.SendDir, reflect.TypeOf(0)))
	}},
	{"nil chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(nil)) }},
	{"nil <-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(nil)) }},
	{"chan string", func() reflect.Value { return reflect.ValueOf(make(chan string, 1)) }},
}

var unit int

func run(slotType string, slots []slot) {
	for _, sl := range slots {
		for _, src := range sources {
			unit++
			for len(base) > 0 {
				<-base
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("%04d %s <- %s; %s: PANIC %v\n", unit, slotType, src.name, sl.name, r)
					}
				}()
				fmt.Printf("%04d %s <- %s; %s: %s\n", unit, slotType, src.name, sl.name, sl.do(src.mk()))
			}()
		}
	}
}

func main() {
	run("chan int", slots_bi)
	run("chan<- int", slots_so)
	run("<-chan int", slots_ro)
	run("SendOnly", slots_nso)
	run("RecvOnly", slots_nro)
	run("TwoWay", slots_nbi)
}
