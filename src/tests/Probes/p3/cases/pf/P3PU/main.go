package main

import (
	"fmt"

	"P3PU/lib"
)

type S struct {
	lib.Def
	n int
}

type P struct{ *lib.Def2 }

type V struct{}

func (V) Vol() int { return -1 }

type W2 struct{ lib.Def }

// V's method Vol is one embed down, Def's field Vol two: Go selects the method.
type S2 struct {
	V
	W2
}

type Voler interface{ Vol() int }

func say(s lib.Speaker) string { return s.Speak() }

func main() {
	s := S{lib.NewDef("s"), 1}
	var sp lib.Speaker = s
	s.Vol++
	fmt.Println(1, s.Speak(), sp.Speak(), say(&s), s.Vol, s.Speaker.Speak())
	d2 := lib.Def2(lib.NewDef("p"))
	p := P{&d2}
	p.Vol += 5
	fmt.Println(2, p.Speak(), say(p), say(&p), p.Vol, d2.Vol)
	s2 := S2{V{}, W2{lib.NewDef("w")}}
	var vv Voler = s2
	s2.W2.Vol = 9
	fmt.Println(3, s2.Vol(), vv.Vol(), s2.W2.Vol, s2.Speak(), say(s2))
	s.Speaker = lib.En{"new"}
	fmt.Println(4, s.Speak(), sp.Speak())
}
