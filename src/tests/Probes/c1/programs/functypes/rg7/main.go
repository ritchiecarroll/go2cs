package main

import (
	"fmt"
	"reflect"
)

type Sum func([]byte) [4]byte

type Block [4]byte

type C struct{}

func (*C) In(Sum)                   {}
func (*C) Out() Sum                 { return sum }
func (*C) BIn(func([]byte) Block)   {}
func (*C) BOut() func([]byte) Block { return bsum }
func out() Sum                      { return sum }
func bout() func([]byte) Block      { return bsum }
func in(Sum)                        {}
func bin(func([]byte) Block)        {}

type P struct {
	S Sum
	B func([]byte) Block
}

func sum(b []byte) [4]byte { return [4]byte{1} }
func bsum(b []byte) Block  { return Block{1} }

func show(n string, base reflect.Type, ts ...reflect.Type) {
	s := ""
	for _, t := range ts {
		if t == base {
			s += "="
		} else {
			s += "."
		}
	}
	fmt.Println(n, s, base)
}

func main() {
	c := &C{}
	show("defined func", reflect.TypeOf(Sum(sum)), reflect.TypeOf(in).In(0), reflect.TypeOf(out).Out(0), reflect.TypeOf(P{}).Field(0).Type,
		reflect.TypeOf(c.In).In(0), reflect.TypeOf(c.Out).Out(0), reflect.ValueOf(c).MethodByName("In").Type().In(0), reflect.ValueOf(out).Call(nil)[0].Type(),
		reflect.ValueOf(P{S: sum}).Field(0).Type(), reflect.TypeOf(Sum(nil)), reflect.TypeFor[Sum](), reflect.TypeOf((*Sum)(nil)).Elem(), reflect.TypeOf([]Sum{}).Elem())
	show("defined array", reflect.TypeOf(bsum), reflect.TypeOf(bin).In(0), reflect.TypeOf(bout).Out(0), reflect.TypeOf(P{}).Field(1).Type,
		reflect.TypeOf(c.BIn).In(0), reflect.TypeOf(c.BOut).Out(0), reflect.ValueOf(c).MethodByName("BIn").Type().In(0), reflect.ValueOf(bout).Call(nil)[0].Type(),
		reflect.ValueOf(P{B: bsum}).Field(1).Type(), reflect.TypeOf((func([]byte) Block)(nil)), reflect.TypeFor[func([]byte) Block](), reflect.TypeOf((*func([]byte) Block)(nil)).Elem(), reflect.TypeOf([]func([]byte) Block{}).Elem())
	// values, not nil, wherever they come from
	p := P{S: sum}
	type Q struct{ F func([]byte) [4]byte }
	q := Q{sum}
	l := []func([]byte) [4]byte{sum}
	show("func values", reflect.TypeOf(sum), reflect.TypeOf(q.F), reflect.TypeOf(l[0]), reflect.TypeOf((func([]byte) [4]byte)(p.S)), reflect.TypeOf(reflect.ValueOf(q).Field(0).Interface()))
	fmt.Println(reflect.TypeOf(Q{}).Field(0).Type.String() == reflect.TypeOf(sum).String())
}
