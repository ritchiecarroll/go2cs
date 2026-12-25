package main

import (
	"fmt"
	"u3wk/lib"
)

type h struct{ *lib.In }

func main() {
	p := h{lib.New()}
	read := func() int { return p.Read() }
	fmt.Println(read(), p.Read())
	defer func() { p.Inc() }()
	f := func() { p.Inc() }
	f()
	var q lib.Plain
	bump := q.Bump
	bump()
	r := q.Read
	bump()
	fmt.Println(r(), q.Read())
}
