package main

import (
	"fmt"

	"si5/lib"
)

func who(n lib.Namer) string { return n.Who() }
func gen[T lib.Namer](t T) string { return t.Who() }

type U struct {
	lib.U
	n int
}
type P struct {
	*lib.P
	n int
}

func main() {
	a := lib.Num{S: "a"}
	l, p := lib.U{Namer: a, Q: lib.Q{Who: "q"}}, lib.P{Namer: a, Q: &lib.Q{Who: "q"}}
	fmt.Println(l.Who(), who(l), who(&l), gen(l), l.Q.Who)
	fmt.Println(p.Who(), who(p), who(&p), p.Q.Who)
	u, v := U{l, 1}, P{&p, 1}
	fmt.Println(u.Who(), who(u), who(&u), u.Q.Who)
	fmt.Println(v.Who(), who(v), who(&v), v.Q.Who)
}
