package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type ID [16]byte
type Pt [2]int
type Sums []map[ID]string
type Sum map[ID]string
type Hash map[Pt]*Sum
type Plain map[string]int
type Rows []ID
type Holder struct {
	P *Sum
	S Sum
	L []*Sum
	F func(*Sum) *Hash
	M map[string]*Hash
}
type Deep struct{ Holder }
type Gen[T comparable] map[T]Pt

func want(name string, ok bool) { fmt.Println(name, ok) }

func check[T any](name string, v T) {
	t := reflect.TypeOf(v)
	p := reflect.TypeOf((*T)(nil))
	want(name+" PointerTo == TypeOf((*T)(nil))", reflect.PointerTo(t) == p)
	want(name+" New(t).Type() == TypeOf(&v)", reflect.New(t).Type() == reflect.TypeOf(&v))
	want(name+" Elem back", p.Elem() == t && reflect.PointerTo(t).Elem() == t)
	want(name+" TypeFor", reflect.TypeFor[T]() == t && reflect.TypeFor[*T]() == p)
	_, ok := reflect.New(t).Interface().(*T)
	want(name+" assertion on New", ok)
	want(name+" SliceOf", reflect.SliceOf(t) == reflect.TypeOf([]T(nil)))
	want(name+" SliceOf pointer", reflect.SliceOf(reflect.PointerTo(t)) == reflect.TypeOf([]*T(nil)))
	want(name+" MapOf", reflect.MapOf(reflect.TypeOf(""), t) == reflect.TypeOf(map[string]T(nil)))
	want(name+" pointer of pointer", reflect.PointerTo(reflect.PointerTo(t)) == reflect.TypeOf((**T)(nil)))
	reg := map[reflect.Type]string{p: "found"}
	fmt.Println(name, "registry:", reg[reflect.PointerTo(t)], reg[reflect.New(t).Type()], reg[reflect.TypeOf(&v)])
	want(name+" assignable", reflect.New(t).Type().AssignableTo(p) && p.AssignableTo(reflect.PointerTo(t)))
	var dst *T
	reflect.ValueOf(&dst).Elem().Set(reflect.New(t))
	want(name+" Set", dst != nil)
}

func main() {
	check("Sums empty", Sums{})
	check("Sums filled", Sums{{{1, 2}: "x"}})
	check("Sum nil", Sum(nil))
	check("Sum filled", Sum{{1, 2}: "x"})
	check("Hash", Hash{{1, 2}: nil})
	check("Hash nil", Hash(nil))
	check("Rows", Rows{{1, 2}})
	check("Gen", Gen[ID]{{1, 2}: Pt{3}})
	check("unnamed", map[ID]string{{1, 2}: "u"})
	check("unnamed nil", map[ID]string(nil))
	check("unnamed slice", []map[Pt]ID{{{1, 2}: ID{3}}})
	check("set", map[ID]struct{}{{1}: {}})
	check("struct of arrays", struct{ A [4]byte; M map[ID][2]int }{})
	check("struct", Holder{})
	t := reflect.TypeOf(Holder{})
	want("field P", t.Field(0).Type == reflect.TypeOf((*Sum)(nil)))
	want("field P PointerTo", t.Field(0).Type == reflect.PointerTo(reflect.TypeOf(Sum{})))
	want("field P PointerTo field S", t.Field(0).Type == reflect.PointerTo(t.Field(1).Type))
	want("field S", t.Field(1).Type == reflect.TypeOf(Sum{}))
	want("field L elem", t.Field(2).Type.Elem() == t.Field(0).Type)
	want("func in", t.Field(3).Type.In(0) == t.Field(0).Type)
	want("func out", t.Field(3).Type.Out(0) == reflect.TypeOf((*Hash)(nil)))
	want("map elem", t.Field(4).Type.Elem() == reflect.TypeOf((*Hash)(nil)))
	h := Holder{P: &Sum{{1, 2}: "p"}, S: Sum{{3, 4}: "s"}}
	v := reflect.ValueOf(h)
	want("value field P", v.Field(0).Type() == reflect.TypeOf((*Sum)(nil)))
	want("value field P elem", v.Field(0).Elem().Type() == reflect.TypeOf(Sum{}))
	want("value field S addr", reflect.ValueOf(&h).Elem().Field(1).Addr().Type() == reflect.TypeOf((*Sum)(nil)))
	want("ValueOf(&s)", reflect.ValueOf(&h.S).Type() == reflect.TypeOf((*Sum)(nil)))
	want("ValueOf(p).Elem().Addr()", reflect.ValueOf(h.P).Elem().Addr().Type() == reflect.TypeOf((*Sum)(nil)))
	fmt.Printf("%T %T %v %v\n", h.P, h.S, h.P, h.S)
	b, err := json.Marshal(struct{ X map[string]*Plain }{map[string]*Plain{"k": {"a": 1}}})
	fmt.Println(string(b), err)
}
