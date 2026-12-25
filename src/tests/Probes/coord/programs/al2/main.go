package main

import (
	"fmt"

	"example.com/al2/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return "t" }
func (t tag) Size() int     { return t.n }

type own[S lib.Labeler] = lib.Holder[S]

func local[S lib.Labeler](x S) any { return own[S]{V: x} }

func main() {
	_, ok := local(tag{2}).(lib.Holder[tag])
	fmt.Println(ok)
}
