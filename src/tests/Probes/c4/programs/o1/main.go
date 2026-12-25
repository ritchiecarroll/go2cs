package main

import "fmt"

type Adapter = fmt.Stringer
type base struct {
	Adapter
	n int
}
type S struct{ *base }

func main() { println(S{}.base == nil) }
