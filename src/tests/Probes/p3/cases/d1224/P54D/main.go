package main

import (
	"fmt"

	"P54D/mid"
)

type T struct{ mid.A }

func main() {
	var t T
	t.Inc()
	p := &t
	p.Inc()
	fmt.Println(t.N)
}
