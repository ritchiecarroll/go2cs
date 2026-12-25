package main

import (
	"fmt"

	"si3/lib"
)

func who(n lib.Namer) string { return n.Who() }
func gen[T lib.Namer](t T) string { return t.Who() }

type In struct{ who string }
type Q struct{ who string }
type U struct {
	lib.Sealed
	In
	Q Q
}
type V struct {
	lib.Sealed
	Q Q
}
type W struct {
	lib.Sealed
	*In
	Q *Q
}

func main() {
	i := lib.Impl{S: "i"}
	u := U{i, In{"in"}, Q{"q"}}
	v := V{i, Q{"q"}}
	w := W{i, &In{"in"}, &Q{"q"}}
	fmt.Println(lib.Call(u), lib.Call(&u), u.who, u.Q.who)
	fmt.Println(lib.Call(v), lib.Call(&v), v.Q.who)
	fmt.Println(lib.Call(w), lib.Call(&w), w.who, w.Q.who)
	fmt.Println(who(lib.Num{S: "x"}), gen(lib.Num{S: "y"}))
}
