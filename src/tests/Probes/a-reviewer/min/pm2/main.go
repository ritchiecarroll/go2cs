package main

import (
	"fmt"

	"pm2/lib"
)

type gen[T any] struct{ Name string }

func (g gen[T]) Get() string { return "gen.Get/" + g.Name }

type outer struct{ gen[int] } // all in main

type direct struct{ lib.Gen[string] } // main embeds the instantiation itself

func main() {
	o := lib.NewOuter()
	fmt.Println("way around, the embed named:", o.Gen.Get())
	fmt.Println("inside lib:", lib.ViaLib(o))
	p := lib.NewOuterPlain()
	fmt.Println("no generic:", p.Get())
	m := outer{gen[int]{"m"}}
	fmt.Println("all in main:", m.Get())
	d := direct{lib.Gen[string]{"d", "v"}}
	fmt.Println("main embeds it:", d.Get())
	g := lib.Gen[string]{"g", "v"}
	fmt.Println("no embed:", g.Get())
}
