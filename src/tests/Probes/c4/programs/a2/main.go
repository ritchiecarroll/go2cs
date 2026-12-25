package main

import "fmt"

type System struct{ n int }

type Node interface{ Each(f func(int)) }
type impl struct{ n int }

func (i impl) Each(f func(int)) { f(i.n) }

func main() {
	var n Node = impl{3}
	n.Each(func(i int) { fmt.Println(i, System{4}.n) })
}
