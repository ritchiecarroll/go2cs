package main

import (
	"fmt"

	"si4/lib"
)

func who(n lib.Namer) string { return n.Who() }
func gen[T lib.Namer](t T) string { return t.Who() }

type mid struct{ lib.Namer }
type Q struct{ Namer lib.Namer }
type Namer struct {
	mid
	Q Q
}
type Namer2 struct {
	mid
	Q *Q
}

func main() {
	a, b := lib.Num{S: "a"}, lib.Num{S: "b"}
	x, y := Namer{mid{a}, Q{b}}, Namer2{mid{a}, &Q{b}}
	fmt.Println(x.Who(), who(x), who(&x), gen(x), x.Q.Namer.Who())
	fmt.Println(who(y), who(&y), y.Who(), x.Namer.Who())
}
