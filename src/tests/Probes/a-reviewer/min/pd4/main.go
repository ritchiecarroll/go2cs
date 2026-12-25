package main

import (
	"fmt"

	"pd4/lib"
)

type low struct{ id int }
type mid struct{ low }

type a struct { // lib's own id is not a name of this package: v.id is low's, two levels down
	mid
	lib.Base
}

type b struct {
	mid
	lib.Def
}

type c struct {
	mid
	lib.Def2
}

func main() {
	{
		v := a{mid{low{7}}, lib.NewBase()}
		fmt.Println("a read", v.id)
		v.id = 70
		x, _, _ := lib.IDs(v.Base, lib.Def{}, lib.Def2{})
		fmt.Println("a write", v.mid.low.id, x)
	}
	{
		v := b{mid{low{8}}, lib.NewDef()}
		fmt.Println("b read", v.id)
		v.id = 80
		_, x, _ := lib.IDs(lib.Base{}, v.Def, lib.Def2{})
		fmt.Println("b write", v.mid.low.id, x)
	}
	{
		v := c{mid{low{9}}, lib.NewDef2()}
		fmt.Println("c read", v.id)
		v.id = 90
		_, _, x := lib.IDs(lib.Base{}, lib.Def{}, v.Def2)
		fmt.Println("c write", v.mid.low.id, x)
	}
}
