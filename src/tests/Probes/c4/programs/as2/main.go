package main

import (
	"fmt"
	"reflect"

	"example.com/as2/lib"
)

type said string

func (s said) W() string      { return "W" }
func (s said) Decode() string { return "D" }
func (s said) String() string { return "S" }

type d1 struct{ lib.Near }
type d2 struct{ lib.Far }
type d3 struct{ d2 }
type d4 struct{ *lib.Far }
type w1 struct{ lib.K }
type w2 struct{ lib.KK }
type w3 struct{ w1 }
type w4 struct{ lib.KP }
type st struct{ lib.Str }
type hi struct{ lib.Hid }
type mine struct{ lib.V }
type S struct {
	lib.Far
	mine
}
type S2 struct {
	lib.Far
	*mine
}
type S3 struct {
	lib.Hid
	mine
}
type S4 struct {
	lib.Far
	lib.V
}
type j1 struct{ lib.Jp }
type j2 struct{ lib.JJ }
type j3 struct{ j1 }
type j4 struct{ *lib.Jp }
type jv struct{ lib.JV }
type TS struct{ S }
type TS2 struct {
	lib.Far
	S
}
type dec interface{ Decode() string }
type wer interface{ W() string }

func ask(n string, v any) {
	_, a := v.(lib.Decoder)
	_, b := v.(dec)
	_, c := v.(lib.Wer)
	_, d := v.(wer)
	_, e := v.(fmt.Stringer)
	_, f := v.(interface{ Decode() string })
	fmt.Println(n, a, b, f, c, d, e, reflect.TypeOf(v).NumMethod())
}

func main() {
	near := lib.Near{Decoder: said("")}
	far := lib.Far{Near: near}
	k := lib.NewK(said(""))
	ask("d1", d1{near})
	ask("*d1", &d1{near})
	ask("d2", d2{far})
	ask("*d2", &d2{far})
	ask("d3", d3{d2{far}})
	ask("d4", d4{&far})
	ask("w1", w1{k})
	ask("*w1", &w1{k})
	ask("w2", w2{lib.KK{K: k}})
	ask("w3", w3{w1{k}})
	ask("w4", w4{lib.KP{K: &k}})
	ask("st", st{lib.NewStr(said(""))})
	ask("hi", hi{lib.NewHid(said(""))})
	ask("*hi", &hi{lib.NewHid(said(""))})
	ask("S", S{Far: far})
	ask("*S", &S{Far: far})
	ask("S2", S2{far, &mine{}})
	ask("S3", S3{Hid: lib.NewHid(said(""))})
	ask("S4", S4{Far: far})
	jj := lib.Jp{PtrP: &lib.PtrP{}}
	ask("j1", j1{jj})
	ask("*j1", &j1{jj})
	ask("j2", j2{lib.JJ{Jp: jj}})
	ask("j3", j3{j1{jj}})
	ask("j4", j4{&jj})
	ask("jv", jv{})
	ask("*jv", &jv{})
	ask("TS", TS{S{Far: far}})
	ask("*TS", &TS{S{Far: far}})
	ask("TS2", TS2{Far: far})
	ask("lib.Jp", jj)
	ask("lib.K", k)
	ask("lib.Far", far)
	ask("lib.Hid", lib.NewHid(said("")))
}
