package main

import (
	"ali/lib"
	"encoding/json"
	"fmt"
	"reflect"
)

type Base = lib.Meta
type Again = lib.Alias
type Text = string
type Str = fmt.Stringer
type num int

func (n num) String() string { return "num" }

type Num = num

type direct struct{ lib.Meta }
type viaBase struct {
	Base
	X int
}
type viaAlias struct{ lib.Alias }
type viaAgain struct{ Again }
type viaPtr struct{ *Base }
type viaText struct{ Text }
type viaStr struct{ Str }
type viaNum struct{ Num }
type gen[T any] struct {
	Base
	V T
}
type titler interface{ Title() string }
type renamer interface{ Rename(string) }

func show(name string, v any) {
	t := reflect.TypeOf(v)
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Print(name, " ", f.Name, " ", f.Anonymous, " ", f.Type, "; ")
	}
	_, a := v.(titler)
	_, b := v.(renamer)
	_, s := v.(fmt.Stringer)
	j, err := json.Marshal(v)
	fmt.Println(a, b, s, string(j), err, len(reflect.VisibleFields(t)))
	fmt.Printf("%T %+v %#v\n", v, v, v)
}

func main() {
	m := lib.Meta{Name: "n", Kind: 2}
	show("direct", direct{m})
	show("viaBase", viaBase{m, 1})
	show("viaAlias", viaAlias{m})
	show("viaAgain", viaAgain{m})
	show("viaText", viaText{"x"})
	show("viaNum", viaNum{3})
	show("gen", gen[int]{m, 4})
	show("viaStr", viaStr{num(1)})
	show("unnamed", struct{ Base }{m})
	show("unnamed alias", struct{ lib.Alias }{m})
	show("unnamed mixed", struct {
		Base
		Y int `json:"y"`
	}{m, 5})
	show("unnamed plain", struct{ lib.Meta }{m})
	show("unnamed text", struct{ Text }{"z"})
	p := viaPtr{&m}
	f := reflect.TypeOf(p).Field(0)
	j, _ := json.Marshal(p)
	fmt.Println(f.Name, f.Anonymous, f.Type, string(j))
	var b viaBase
	fmt.Println(json.Unmarshal([]byte(`{"name":"in","Kind":3,"X":4}`), &b), b)
	var u struct{ Base }
	fmt.Println(json.Unmarshal([]byte(`{"name":"in","Kind":3}`), &u), u)
	u.Rename("again")
	fmt.Println(u.Title(), any(u).(titler).Title())
}
