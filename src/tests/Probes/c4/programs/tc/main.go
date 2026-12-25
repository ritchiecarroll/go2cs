package main

import (
	"example.com/tc/base"
	"fmt"
)

type app struct {
	n int
	base.Server
}
type app2 struct{ *base.Server }

func main() {
	a := app{1, base.Make(4)}
	s := base.Make(5)
	b := app2{&s}
	fmt.Println(a.Get(), a.N, b.Get(), b.N, a.Server.N)
}
