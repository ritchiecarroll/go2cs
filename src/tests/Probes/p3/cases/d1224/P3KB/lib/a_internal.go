package lib

import "fmt"

type hidden struct{ n int }

func (h hidden) String() string { return fmt.Sprint("hidden-", h.n) }

type one struct{ n int }

func (o one) Read() int { return o.n }

// The first sites of each unnamed type are unexported.
var gan struct{ N int }

func register() string {
	v := struct{ X int }{X: 3}
	w := struct{ H hidden }{hidden{4}}
	gan.N++
	return fmt.Sprint(v, w, gan)
}

func takes(r interface{ Read() int }) int { return r.Read() }

func pair() struct{ X, Y int } { return struct{ X, Y int }{1, 2} }
