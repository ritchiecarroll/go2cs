// What a slot holds after reflect put a channel into it: its %T, and which of chan int, chan<- int and <-chan int it
// asserts to. In Go the answer is the slot's own type whatever went in, or the panic.
package main

import (
	"fmt"
	"reflect"
)

var base = make(chan int, 1)

func what(x any) string {
	_, a := x.(chan int)
	_, b := x.(chan<- int)
	_, c := x.(<-chan int)
	return fmt.Sprintf("%T %v %v %v", x, a, b, c)
}

type T struct{}

type slot struct {
	name string
	do   func(v reflect.Value) string
}

var key = reflect.ValueOf("k")

func one(v reflect.Value) []reflect.Value { return []reflect.Value{v} }

func f_bi(c chan int) string      { return what(c) }
func fv_bi(cs ...chan int) string { return what(cs[0]) }
func (T) Mbi(c chan int) string   { return what(c) }

var slots_bi = []slot{
	{"declared func", func(v reflect.Value) string { return reflect.ValueOf(f_bi).Call(one(v))[0].String() }},
	{"func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c chan int) string { return what(c) }).Call(one(v))[0].String()
	}},
	{"bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mbi).Call(one(v))[0].String() }},
	{"method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mbi").Call(one(v))[0].String() }},
	{"variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_bi).Call(one(v))[0].String() }},
	{"slice element", func(v reflect.Value) string {
		s := make([]chan int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return what(s[0]) + " | " + reflect.ValueOf(s).Index(0).Type().String() + " | " + what(reflect.ValueOf(s).Index(0).Interface())
	}},
	{"struct field", func(v reflect.Value) string {
		var h struct{ F chan int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return what(h.F) + " | " + reflect.ValueOf(h).Field(0).Type().String() + " | " + what(reflect.ValueOf(h).Field(0).Interface())
	}},
	{"map entry", func(v reflect.Value) string {
		m := map[string]chan int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return what(m["k"]) + " | " + what(reflect.ValueOf(m).MapIndex(key).Interface())
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]chan int(nil)), v).Interface().([]chan int)
		return what(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (chan int), 1)
		reflect.ValueOf(cc).Send(v)
		return what(<-cc)
	}},
}

func f_so(c chan<- int) string      { return what(c) }
func fv_so(cs ...chan<- int) string { return what(cs[0]) }
func (T) Mso(c chan<- int) string   { return what(c) }

var slots_so = []slot{
	{"declared func", func(v reflect.Value) string { return reflect.ValueOf(f_so).Call(one(v))[0].String() }},
	{"func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c chan<- int) string { return what(c) }).Call(one(v))[0].String()
	}},
	{"bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mso).Call(one(v))[0].String() }},
	{"method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mso").Call(one(v))[0].String() }},
	{"variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_so).Call(one(v))[0].String() }},
	{"slice element", func(v reflect.Value) string {
		s := make([]chan<- int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return what(s[0]) + " | " + reflect.ValueOf(s).Index(0).Type().String() + " | " + what(reflect.ValueOf(s).Index(0).Interface())
	}},
	{"struct field", func(v reflect.Value) string {
		var h struct{ F chan<- int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return what(h.F) + " | " + reflect.ValueOf(h).Field(0).Type().String() + " | " + what(reflect.ValueOf(h).Field(0).Interface())
	}},
	{"map entry", func(v reflect.Value) string {
		m := map[string]chan<- int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return what(m["k"]) + " | " + what(reflect.ValueOf(m).MapIndex(key).Interface())
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]chan<- int(nil)), v).Interface().([]chan<- int)
		return what(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (chan<- int), 1)
		reflect.ValueOf(cc).Send(v)
		return what(<-cc)
	}},
}

func f_ro(c <-chan int) string      { return what(c) }
func fv_ro(cs ...<-chan int) string { return what(cs[0]) }
func (T) Mro(c <-chan int) string   { return what(c) }

var slots_ro = []slot{
	{"declared func", func(v reflect.Value) string { return reflect.ValueOf(f_ro).Call(one(v))[0].String() }},
	{"func literal", func(v reflect.Value) string {
		return reflect.ValueOf(func(c <-chan int) string { return what(c) }).Call(one(v))[0].String()
	}},
	{"bound method value", func(v reflect.Value) string { return reflect.ValueOf(T{}.Mro).Call(one(v))[0].String() }},
	{"method by name", func(v reflect.Value) string { return reflect.ValueOf(T{}).MethodByName("Mro").Call(one(v))[0].String() }},
	{"variadic func", func(v reflect.Value) string { return reflect.ValueOf(fv_ro).Call(one(v))[0].String() }},
	{"slice element", func(v reflect.Value) string {
		s := make([]<-chan int, 1)
		reflect.ValueOf(s).Index(0).Set(v)
		return what(s[0]) + " | " + reflect.ValueOf(s).Index(0).Type().String() + " | " + what(reflect.ValueOf(s).Index(0).Interface())
	}},
	{"struct field", func(v reflect.Value) string {
		var h struct{ F <-chan int }
		reflect.ValueOf(&h).Elem().Field(0).Set(v)
		return what(h.F) + " | " + reflect.ValueOf(h).Field(0).Type().String() + " | " + what(reflect.ValueOf(h).Field(0).Interface())
	}},
	{"map entry", func(v reflect.Value) string {
		m := map[string]<-chan int{}
		reflect.ValueOf(m).SetMapIndex(key, v)
		return what(m["k"]) + " | " + what(reflect.ValueOf(m).MapIndex(key).Interface())
	}},
	{"append", func(v reflect.Value) string {
		s := reflect.Append(reflect.ValueOf([]<-chan int(nil)), v).Interface().([]<-chan int)
		return what(s[0])
	}},
	{"send", func(v reflect.Value) string {
		cc := make(chan (<-chan int), 1)
		reflect.ValueOf(cc).Send(v)
		return what(<-cc)
	}},
}

var sources = []struct {
	name string
	mk   func() reflect.Value
}{
	{"chan int", func() reflect.Value { return reflect.ValueOf(base) }},
	{"chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(base)) }},
	{"<-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(base)) }},
	{"nil chan<- int", func() reflect.Value { return reflect.ValueOf((chan<- int)(nil)) }},
	{"nil <-chan int", func() reflect.Value { return reflect.ValueOf((<-chan int)(nil)) }},
	{"chan<- int by Convert", func() reflect.Value {
		return reflect.ValueOf(base).Convert(reflect.ChanOf(reflect.SendDir, reflect.TypeOf(0)))
	}},
	{"<-chan int returned by a call", func() reflect.Value {
		return reflect.ValueOf(func() <-chan int { return base }).Call(nil)[0]
	}},
	{"chan int made by MakeChan", func() reflect.Value { return reflect.MakeChan(reflect.TypeOf(base), 1) }},
}

func run(slotType string, slots []slot) {
	for _, sl := range slots {
		for _, src := range sources {
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("%s <- %s; %s: PANIC %v\n", slotType, src.name, sl.name, r)
					}
				}()
				fmt.Printf("%s <- %s; %s: %s\n", slotType, src.name, sl.name, sl.do(src.mk()))
			}()
		}
	}
}

func main() {
	run("chan int", slots_bi)
	run("chan<- int", slots_so)
	run("<-chan int", slots_ro)
}
