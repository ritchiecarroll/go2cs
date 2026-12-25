package main

import (
	"fmt"

	"example.com/probe/lib"
)

type low struct{ id int }
type mid struct{ low }
type plain struct {
	mid
	lib.Base
}

func main() {
	v := plain{mid: mid{low{30}}}
	p := &v
	p.id++
	fmt.Println(v.id, p.id)
}
