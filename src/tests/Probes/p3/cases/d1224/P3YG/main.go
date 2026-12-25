package main

import (
	"fmt"

	"P3YG/lib"
)

type Mine struct{ In struct{ X int } }

type MyDeep struct {
	A struct {
		B struct{ Z int }
	}
}

type MyTag struct {
	Name string
	In   struct{ S string }
}

func main() {
	l := lib.Get()
	m := Mine(l)
	m.In.X++
	fmt.Println(1, l, m, lib.Show(lib.One(m)), lib.Show(l))
	d := lib.GetDeep()
	md := MyDeep(d)
	md.A.B.Z += 3
	fmt.Println(2, d, md, lib.ShowDeep(lib.Deep(md)), lib.ShowDeep(d))
	mt := MyTag{Name: "n"}
	mt.In.S = "s"
	lt := lib.Tag(mt)
	lt.In.S += "!"
	fmt.Println(3, mt, lt, lib.ShowTag(lt), lib.ShowTag(lib.Tag(mt)), MyTag(lt))
	pm := (*Mine)(&l)
	pm.In.X = 40
	fmt.Println(4, l, *pm, lib.Show(l))
}
