package main

import (
	"fmt"
	"se1/lib2"
	"se1/lib3"
)

type W struct{ lib2.V }
type PW struct{ *lib2.V }
type PP struct{ lib2.P }
type PPP struct{ *lib2.P }
type D struct{ lib2.Deep }
type H struct{ lib2.Hid }
type M struct{ lib3.Mid }
type Own struct{ lib2.V }

func (Own) seal() string   { return "own" }
func (Own) Decode() string { return "own decode" }

type OwnBad struct{ lib2.V }

func (OwnBad) Decode() int { return 1 }

type I struct{ lib2.Sealed }
type Two struct {
	lib2.V
	lib2.P
}
type G[T any] struct {
	lib2.V
	X T
}
type Def W
type Ali = W

func show(name string, v any) {
	fmt.Println(name, lib2.IsSealed(v), lib2.IsMarker(v), lib2.Switch(v), lib2.IsHidden(v), lib2.IsAnon(v), lib3.Ask(v))
	_, ok := v.(lib2.Sealed)
	fmt.Println(name, "main", ok)
}

func main() {
	v := lib2.V{N: "v"}
	show("V", v)
	show("W", W{v})
	show("*W", &W{v})
	show("PW", PW{&v})
	show("*PW", &PW{&v})
	show("PP", PP{})
	pp := &PP{}
	show("*PP", pp)
	fmt.Println(pp.N)
	show("PPP", PPP{&lib2.P{}})
	show("*PPP", &PPP{&lib2.P{}})
	show("D", D{lib2.Deep{v}})
	show("H", H{})
	show("*H", &H{})
	show("M", M{lib3.Mid{v}})
	show("*M", &M{lib3.Mid{v}})
	show("Own", Own{v})
	show("*Own", &Own{v})
	show("OwnBad", OwnBad{v})
	show("I", I{v})
	show("*I", &I{v})
	show("Two", Two{})
	show("G", G[int]{V: v})
	show("*G", &G[int]{V: v})
	show("Def", Def{v})
	show("Ali", Ali{v})
	type L struct{ lib2.V }
	show("L", L{v})
	show("*L", &L{v})
	show("anon", struct{ lib2.V }{v})
}
