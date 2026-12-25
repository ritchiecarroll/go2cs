package main

import (
	"example.com/tb/lib"
	"fmt"
)

type D2 lib.Duration

func main() {
	d := D2{N: 1}
	d.Duration += 3
	fmt.Println(d.Duration, d.N)
}
