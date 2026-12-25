package main

import (
	"fmt"
	"reflect"
)

type Any interface{}
type Any2 interface{ Any }
type AliasAny = any
type Str interface{ String() string }

type T1 struct{ N int }
type T2 struct{ N int }
type TS struct{ S []int }
type TP struct{ P *int }
type TM struct{ M map[string]int }
type TI struct{ I any }
type TE struct{ T1 }
type TF struct{ F func() int }
type TA struct{ A [2]int }
type TStr struct{ s string }
type N1 T1
type Int int
type Ints []int
type Arr [2]int
type G[T any] struct{ V T }
type S struct{}

func (S) String() string { return "S" }

type holder struct {
	A Any
	B Any2
	L []Any
}

func attempt(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	x := 5
	values := []any{7, "s", 2.5, true, []int{1}, map[string]int{"a": 1}, &x, [2]int{1, 2}, T1{1}, N1{2}, Int(3), Ints{4}, S{}, func() int { return 1 }, struct{ N int }{9}, Arr{5, 6}, G[int]{8}, TS{nil}}
	targets := []reflect.Type{reflect.TypeFor[Any](), reflect.TypeFor[Any2](), reflect.TypeFor[any](), reflect.TypeFor[Str](),
		reflect.TypeFor[T1](), reflect.TypeFor[T2](), reflect.TypeFor[N1](), reflect.TypeFor[TS](), reflect.TypeFor[TP](), reflect.TypeFor[TM](), reflect.TypeFor[TI](), reflect.TypeFor[TE](), reflect.TypeFor[TF](), reflect.TypeFor[TA](), reflect.TypeFor[TStr](), reflect.TypeFor[G[int]](), reflect.TypeFor[G[[]int]](), reflect.TypeFor[struct{ N int }](), reflect.TypeFor[struct{ S []int }](),
		reflect.TypeFor[Int](), reflect.TypeFor[Ints](), reflect.TypeFor[Arr](), reflect.TypeFor[[]int]()}
	show := func(v reflect.Value) string {
		if v.Kind() == reflect.Pointer || v.Kind() == reflect.Func || v.Kind() == reflect.Interface && (v.Elem().Kind() == reflect.Pointer || v.Elem().Kind() == reflect.Func) {
			return fmt.Sprint(v.Kind(), " ", v.IsNil())
		}
		return fmt.Sprintf("%v %+v", v.Kind(), v)
	}
	for _, x := range values {
		v := reflect.ValueOf(x)
		for i, t := range targets {
			name := fmt.Sprintf("%T -> %d", x, i)
			fmt.Println(name, v.Type().AssignableTo(t), v.CanConvert(t))
			attempt(name+" convert", func() any { return show(v.Convert(t)) })
			attempt(name+" set", func() any { p := reflect.New(t); p.Elem().Set(v); return show(p.Elem()) })
			attempt(name+" append", func() any { return show(reflect.Append(reflect.MakeSlice(reflect.SliceOf(t), 0, 1), v).Index(0)) })
		}
		attempt(fmt.Sprintf("%T key", x), func() any {
			if !v.Comparable() {
				return "skip"
			}
			m := reflect.MakeMap(reflect.MapOf(reflect.TypeFor[Any](), reflect.TypeFor[Any2]()))
			m.SetMapIndex(v, v)
			n := reflect.MakeMap(reflect.TypeFor[map[Any]Any]())
			n.SetMapIndex(v, v)
			return fmt.Sprint(m.Len(), " ", show(m.MapIndex(v)), " ", show(n.MapIndex(v)))
		})
		attempt(fmt.Sprintf("%T field", x), func() any {
			var h holder
			r := reflect.ValueOf(&h).Elem()
			r.Field(0).Set(v)
			r.Field(1).Set(r.Field(0))
			r.Field(0).Set(r.Field(1))
			r.Field(2).Set(reflect.Append(r.Field(2), v, r.Field(1)))
			return fmt.Sprintf("%T %T %d", h.A, h.B, len(h.L))
		})
		attempt(fmt.Sprintf("%T call", x), func() any {
			f := reflect.ValueOf(func(a Any, b ...Any2) string { return fmt.Sprintf("%T %d", a, len(b)) })
			c := make(chan Any, 1)
			reflect.ValueOf(c).Send(v)
			return fmt.Sprintf("%v %T", f.Call([]reflect.Value{v, v})[0], <-c)
		})
	}
	attempt("nil", func() any {
		var a Any
		v := reflect.ValueOf(&a).Elem()
		w := v.Convert(reflect.TypeFor[Any2]())
		v.Set(reflect.Zero(reflect.TypeFor[Any2]()))
		return fmt.Sprint(w.IsNil(), " ", v.IsNil(), " ", reflect.TypeFor[Any]().NumMethod())
	})
}
