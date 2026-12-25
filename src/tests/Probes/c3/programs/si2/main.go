package main

import (
	"fmt"

	"si2/lib"
)

func who(n lib.Namer) string { return n.Who() }
func gen[T lib.Namer](t T) string { return t.Who() }

type Q struct{ Who string }
type U struct {
	lib.Namer
	Q *Q
}
type O struct {
	U
	n int
}

func main() {
	n := lib.Num{S: "n"}
	u := U{n, &Q{"q"}}
	fmt.Println(u.Who(), (&u).Who(), who(u), who(&u), gen(u), lib.Who(u))
	f := u.Who
	g := U.Who
	fmt.Println(f(), g(u), (*U).Who(&u))
	fmt.Println(u.Q.Who)
	o := O{u, 1}
	fmt.Println(o.Who(), who(o), who(&o), o.Q.Who)
}
