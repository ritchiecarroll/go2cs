package main

import (
	"fmt"

	"fp/lib"
)

func main() {
	var s lib.Sizer = &lib.Shown
	fmt.Println(s.Size())
	lib.Shown.N = 9
	fmt.Println(s.Size())
	lib.Set(12)
	fmt.Println(s.Size())

	var c lib.Sizer = &lib.Counted
	fmt.Println(c.Size(), c.Size(), lib.Counted.N)
}
