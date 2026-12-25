package main

import (
	"fmt"

	"example.com/probe/lib"
)

type a struct{ lib.Top }

func main() {
	v := a{}
	q := &v
	q.ID = 5
	q.Top.ID++
	fmt.Println(q.ID, v.ID)
}
