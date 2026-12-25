package main

import (
	"fmt"

	"example.com/probe/lib"
)

type low struct{ id int }
type mid struct{ low }
type b struct {
	mid
	lib.Def
}

func main() {
	v := b{mid{low{8}}, lib.NewDef()}
	fmt.Println(v.id)
	v.id = 80
	fmt.Println(v.mid.low.id, lib.ID(v.Def))
	v.mid.id = 81
	fmt.Println(v.mid.id, lib.ID(v.Def))
}
