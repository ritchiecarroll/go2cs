package main

import (
	"fmt"

	"example.com/probe/lib"
)

type d1 lib.Base
type d2 lib.Base

func main() {
	v := d2{Name: "n"}
	fmt.Println(v.Name)
}
