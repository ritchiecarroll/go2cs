package main

import (
	"fmt"

	"example/q7/al"
	"example/q7/lib"
)

type n int

func (a n) Eq(o lib.Val) lib.Val { return a }
func (a n) Name() string         { return fmt.Sprint("n", int(a)) }

type inner struct{ al.Val }

type outer struct {
	*inner
	k int
}

type deep struct{ *outer }

func main() {
	w := al.New(n(1), 2)
	o := outer{&inner{n(3)}, 4}
	var v lib.Val = o
	var x al.Val = w
	fmt.Println(w.Name(), o.Name(), v.Name(), x.Name(), v.Eq(nil), o.Eq(w), deep{&o}.Name())
}
