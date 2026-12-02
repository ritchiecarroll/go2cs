package main

import "fmt"

type Pair [2]int

func (p Pair) Name() string { return fmt.Sprint("pair", p[0], p[1]) }
func (p Pair) Extra() int   { return p[1] }

type namer interface{ Name() string }

type namer2 interface {
	Name() string
	Extra() int
}

func conv(n2 namer2) string {
	var n namer = n2
	return n.Name()
}

func sub[T namer2](v T) string {
	var n namer = v
	return n.Name()
}

func main() {
	fmt.Println(conv(Pair{1, 2}), sub(Pair{3, 4}))
}
