package main

import (
	"fmt"
	"time"
)

type Local string

func (l Local) Hello() string { return "hi " + string(l) }

type localRef Local

type dur time.Duration

func main() {
	l := Local("q")
	r := localRef(l)
	back := Local(r)
	fmt.Println(r, back, back.Hello(), len(r), string(r)+"!")
	x := 1500 * time.Millisecond
	d := dur(x)
	td := time.Duration(d)
	fmt.Println(d, td, int64(d), d+1)
	fmt.Printf("%v %d %T\n", d, d, d)
}
