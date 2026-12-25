package main

import (
	"fmt"

	"example.com/recalias/record"
)

func f(a record.A) int { return len(a) }

func main() {
	m := record.A{"k": record.T{V: 1}}
	var s record.B = record.B{{V: 2}}
	fmt.Println(f(m), m["k"].V, s[0].V)
}
