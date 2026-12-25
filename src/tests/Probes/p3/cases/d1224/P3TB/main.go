package main

import (
	"fmt"

	"P3TB/lib"
)

func main() {
	fmt.Println(1, lib.Is(lib.Make()), lib.Is(lib.MakeI()), lib.Is([]struct{ A any }{}), lib.Is([]struct{ A interface{} }{}))
	_, a := lib.Make().([]struct{ A interface{} })
	_, b := lib.Make().([]struct{ A any })
	_, c := lib.MakeI().([]struct{ A any })
	fmt.Println(2, a, b, c)
	fmt.Println(3, lib.Take(struct{ A any }{5}), lib.Take(lib.V), lib.V == struct{ A interface{} }{1})
	lib.W = append(lib.W, struct{ A any }{6})
	fmt.Println(4, len(lib.W), lib.W[0].A)
	var h lib.Holder
	h.F = struct{ B uint8 }{7}
	fmt.Println(5, h.F.B)
	_, d := lib.One().([]struct{ N any })
	_, e := lib.One().([]struct{ N interface{} })
	fmt.Println(6, d, e, lib.IsOne([]struct{ N any }{}), lib.IsOne([]struct{ N interface{} }{}))
	_, f := lib.Solo().([]struct{ S any })
	_, g := lib.Solo().([]struct{ S interface{} })
	fmt.Println(7, f, g, lib.IsSolo([]struct{ S any }{}), lib.IsSolo([]struct{ S interface{} }{}))
}
