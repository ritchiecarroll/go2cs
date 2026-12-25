package main

import "fmt"

type Pair interface{ First() string }

type impl struct{}

func (impl) First() string { return "first" }

type wrap struct{ Pair }

type plain struct{ wrap }

type S struct {
	wrap
	Pair string
}

func main() {
	var v, p any = S{wrap{impl{}}, "text"}, plain{wrap{impl{}}}
	_, ok := v.(Pair)
	_, okPlain := p.(Pair)
	fmt.Println(ok, okPlain)
}
