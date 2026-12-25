package main

import (
	"em2/lib"
	"fmt"
	"reflect"
)

type Any interface{}
type Gen[T any] interface{}
type Sealed interface{ Any }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	type Local interface{}
	for _, t := range []reflect.Type{reflect.TypeFor[Any](), reflect.TypeFor[Sealed](), reflect.TypeFor[Local](), reflect.TypeFor[Gen[int]](), reflect.TypeFor[lib.Any](), reflect.TypeFor[lib.Any3](), reflect.TypeFor[lib.Wide](), reflect.TypeFor[lib.Box[int]](), reflect.TypeFor[interface{}]()} {
		v := reflect.ValueOf(7)
		try(t.String()+" convert", func() any { return v.Convert(t).Kind() })
		try(t.String()+" set", func() any { p := reflect.New(t).Elem(); p.Set(v); return p })
		try(t.String()+" map", func() any {
			m := reflect.MakeMap(reflect.MapOf(t, t))
			m.SetMapIndex(v, v)
			return m.MapIndex(v)
		})
		try(t.String()+" assignable", func() any { return fmt.Sprint(v.Type().AssignableTo(t), v.Type().Implements(t), t.NumMethod()) })
	}
}
