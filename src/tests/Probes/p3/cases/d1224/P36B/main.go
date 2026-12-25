package main

import (
	"fmt"

	"P36B/lib"
)

type shower interface{ Show() string }

type setter[T any] interface {
	*T
	Set(string)
}

func fill[T any, PT setter[T]](p PT, s string) T {
	p.Set(s)
	return *p
}

func each[T shower](xs ...T) string {
	out := ""
	for _, x := range xs {
		out += x.Show() + ";"
	}
	return out
}

func main() {
	p := lib.NewPlain(1)
	fmt.Println(1, each(p), each(*p), each(fill(p, "2")))

	pr := lib.NewPair(3)
	fmt.Println(2, each(pr.V), each(&pr.V), each(fill(&pr.V, "4")))

	r := lib.NewRec(5)
	fmt.Println(3, each(r.F), each(&r.F), each(fill(&r.F, "6")))

	m := lib.Maker(7)
	fmt.Println(4, each(m), each(*m), each(fill(m, "8")))
}
