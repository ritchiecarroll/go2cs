package main

import (
	"fmt"

	"P3F2/lib"
)

func show(a lib.Agg) { fmt.Println(a.Mark()) }

func main() {
	show(lib.List[int]{1, 2, 3})
	show(lib.Table[string, int]{"a": 1})
	show(lib.Vec[bool]{true, false})
	show(lib.Pipe[int](make(chan int, 4)))
	show(lib.Fn[int](func(x int) int { return x }))
}
