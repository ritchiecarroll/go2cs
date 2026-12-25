package main

import (
	"fmt"
	"reflect"
)

type M struct{}

func (*M) Use(h func([]byte) [32]byte) {}
func (M) UseV(h func([]byte) [32]byte) {}
func (*M) New() func([]byte) [32]byte  { return own }
func own(b []byte) [32]byte            { return [32]byte{1} }
func newOwn() func([]byte) [32]byte    { return own }
func use(h func([]byte) [32]byte)      {}

func main() {
	m := &M{}
	lit := func([]byte) [32]byte { return [32]byte{} }
	keys := []struct {
		n string
		t reflect.Type
	}{
		{"TypeOf(own)", reflect.TypeOf(own)},
		{"TypeOf(newOwn())", reflect.TypeOf(newOwn())},
		{"TypeOf(lit)", reflect.TypeOf(lit)},
		{"Call()[0].Type", reflect.ValueOf(newOwn).Call(nil)[0].Type()},
		{"m.New Call()[0].Type", reflect.ValueOf(m.New).Call(nil)[0].Type()},
		{"newOwn.Out(0)", reflect.TypeOf(newOwn).Out(0)},
		{"m.New.Out(0)", reflect.TypeOf(m.New).Out(0)},
		{"use.In(0)", reflect.TypeOf(use).In(0)},
		{"literal.In(0)", reflect.TypeOf(func(h func([]byte) [32]byte) {}).In(0)},
		{"m.Use.In(0)", reflect.TypeOf(m.Use).In(0)},
		{"m.UseV.In(0)", reflect.TypeOf(m.UseV).In(0)},
		{"Method.In(1)", reflect.TypeOf(m).Method(1).Type.In(1)},
		{"nil", reflect.TypeOf((func([]byte) [32]byte)(nil))},
		{"TypeFor", reflect.TypeFor[func([]byte) [32]byte]()},
	}
	for _, a := range keys {
		s := ""
		for _, b := range keys {
			if a.t == b.t {
				s += "="
			} else {
				s += "."
			}
		}
		fmt.Println(s, a.n, a.t)
	}
}
