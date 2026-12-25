package main

import (
	"fmt"
	"kicmp/lib"
	"time"
)

func main() {
	var st fmt.Stringer = time.Second
	fmt.Println(lib.C(st, st))
}
