// ReflectStructOfUnexported makes types by reflect.StructOf and reflect.FuncOf that name unexported types, of this package and of
// two others. An unexported type is internal in C#, and the made type, which is in an assembly of its own, was refused it.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"ReflectStructOfUnexported/other"
	"ReflectStructOfUnexported/sub"
)

type route struct{ Path string }

func (r route) Pattern() string { return r.Path }

type pattern interface{ Pattern() string }
type kind int
type Pub struct{ A int }

func field(name string, t reflect.Type, tag string) reflect.StructField {
	return reflect.StructField{Name: name, Type: t, Tag: reflect.StructTag(tag)}
}

func main() {
	t := reflect.StructOf([]reflect.StructField{field("R", reflect.TypeOf(route{}), `json:"r"`), field("K", reflect.TypeOf(kind(0)), ""), field("L", reflect.TypeFor[[]*route](), ""), field("I", reflect.TypeFor[pattern](), "")})
	fmt.Println(t, t.NumField(), t.Field(0).Tag)
	v := reflect.New(t).Elem()
	v.Field(0).Set(reflect.ValueOf(route{"/a"}))
	v.Field(1).SetInt(7)
	v.Field(3).Set(reflect.ValueOf(route{"/i"}))
	fmt.Printf("%+v %v\n", v.Interface(), v.Field(0).Interface().(route).Pattern())
	j, err := json.Marshal(v.Interface())
	fmt.Println(string(j), err)

	u := reflect.StructOf([]reflect.StructField{field("H", sub.Type(), ""), field("R", reflect.TypeOf(route{}), "")})
	w := reflect.New(u).Elem()
	w.Field(0).Set(reflect.ValueOf(sub.New(3)))
	fmt.Printf("%v %+v\n", u, w)
	fmt.Println(reflect.StructOf([]reflect.StructField{field("O", other.Type(), "")}))
	fmt.Println(reflect.StructOf([]reflect.StructField{field("P", reflect.TypeOf(Pub{}), "")}))
	fmt.Println(u == reflect.StructOf([]reflect.StructField{field("H", sub.Type(), ""), field("R", reflect.TypeOf(route{}), "")}), u == t)

	e := reflect.StructOf([]reflect.StructField{{Name: "Route", Type: reflect.TypeFor[Route](), Anonymous: true}, field("H", sub.Type(), "")})
	x := reflect.New(e).Elem()
	x.Field(0).Set(reflect.ValueOf(Route{"/e"}))
	fmt.Println(e, e.NumMethod(), x.Method(0).Call(nil)[0])

	f := reflect.FuncOf([]reflect.Type{reflect.TypeOf(route{}), sub.Type()}, []reflect.Type{reflect.TypeFor[pattern](), reflect.TypeOf(kind(0))}, false)
	g := reflect.MakeFunc(f, func(args []reflect.Value) []reflect.Value {
		return []reflect.Value{args[0].Convert(reflect.TypeFor[pattern]()), reflect.ValueOf(kind(args[1].Field(0).Int()))}
	})
	r := g.Call([]reflect.Value{reflect.ValueOf(route{"/f"}), reflect.ValueOf(sub.New(4))})
	fmt.Println(f, r[0], r[1])
	h := reflect.FuncOf([]reflect.Type{reflect.TypeFor[[]route]()}, []reflect.Type{reflect.TypeOf(route{})}, true)
	fmt.Println(h)
	fmt.Println(reflect.MakeFunc(h, func(a []reflect.Value) []reflect.Value { return []reflect.Value{a[0].Index(1)} }).Call([]reflect.Value{reflect.ValueOf(route{"1"}), reflect.ValueOf(route{"2"})})[0])
	fmt.Println(reflect.New(reflect.ArrayOf(2, reflect.TypeOf(route{}))).Elem())
}

type Route struct{ Path string }

func (r Route) Pattern() string { return r.Path }
