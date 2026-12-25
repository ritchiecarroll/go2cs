package main

import (
	"fmt"

	"example.com/hh/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("t", t.n) }

func main() {
	h := lib.Hold(lib.Hold(tag{1}), lib.Hold(tag{2}, tag{3}))
	fmt.Println(h.Label())
	p := lib.Pair[*lib.Holder[tag], tag]{lib.Hold(tag{4}), tag{5}}
	fmt.Println(p.Label())
	fmt.Println(lib.Nest(tag{6}).Label())
}
