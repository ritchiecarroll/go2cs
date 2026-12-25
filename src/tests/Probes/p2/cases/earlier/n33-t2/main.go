package main

import (
	"fmt"
	"time"

	"t2probe/lib"
)

func main() {
	fmt.Println(lib.Describe[fmt.Stringer](time.Second))
	d := lib.Pick[fmt.Stringer](true, time.Second, time.Minute)
	fmt.Println(d)
}
