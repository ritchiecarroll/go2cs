package main

import (
	"fmt"

	"P3YF/lib"
)

type Other struct {
	In  struct{ X int }
	Out struct{ Y string }
}

type Mine struct{ In struct{ X int } }

func main() {
	t := lib.Make()
	o := Other(t)
	o.In.X++
	o.Out.Y += "+"
	fmt.Println(1, t, o, lib.Two(o))
	m := Mine{}
	m.In.X = 5
	l := lib.One(m)
	l.In.X++
	fmt.Println(2, m, l, Mine(l))
	fmt.Println(3, lib.Take(t), lib.Take(o), lib.Take(lib.Two(o)))
	var u struct {
		In  struct{ X int }
		Out struct{ Y string }
	} = t
	u.In.X = 9
	fmt.Println(4, u, lib.Two(u), Other(u))
}
