package main

import (
	"fmt"

	"acc/lib"
)

func main() {
	lib.Run()
	o := lib.NewOuter()
	fmt.Println(o.Pro, o.Pro.X1, o.ProI.M1(), o.N)
	h := lib.Hid(3)
	fmt.Println(h, h.Y, h.Val(), h.Ptr().Y.Z)
	d := lib.NewDeep()
	fmt.Println(d.De, d.DeL[0].X3, d.Meth(), d.MethP(struct{ X5 int }{5}), d.Im().X6)
	var g lib.Gen[string]
	fmt.Println(g.Add("x"), g.Add("y"))
}
