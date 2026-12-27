package main

import (
	"fmt"

	"example.com/as3/lib"
)

type mine struct{ lib.V }
type S struct {
	lib.Far
	mine
}
type T struct{ lib.K }
type said string

func (s said) W() string { return "said" }

func main() {
	var d lib.Decoder = S{}
	var e lib.Decoder = &S{}
	t := T{lib.NewK(said("t"))}
	var w lib.Wer = t
	var x lib.Wer = &t
	f, g := t.W, S{}.Decode
	fmt.Println(d.Decode(), e.Decode(), w.W(), x.W(), f(), g())
	fmt.Println(T.W(t), (*T).W(&t), S.Decode(S{}))
}
