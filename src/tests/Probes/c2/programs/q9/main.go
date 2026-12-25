package main

import (
	"errors"
	"fmt"

	"example/q9/base"
)

type P struct {
	*base.B
	k int
}

type T struct{ *P }

func fail() error { return T{&P{&base.B{Msg: "m"}, 1}} }

func failp() error { return &T{&P{&base.B{Msg: "q"}, 1}} }

func main() {
	err := fail()
	var t T
	fmt.Println(err, errors.As(err, &t), t.k, t.Code(), failp())
	var c interface{ Code() int } = t
	fmt.Println(c.Code(), t.Error())
	_, ok := any(P{}).(error)
	fmt.Println(ok)
}
