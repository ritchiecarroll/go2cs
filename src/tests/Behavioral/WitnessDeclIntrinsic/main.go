package main

import (
	"fmt"

	"WitnessDeclIntrinsic/api"
	"WitnessDeclIntrinsic/lib"
)

func main() {
	c := lib.NewClient[*api.Pod]()
	p := &api.Pod{Name: "p"}
	c.Add(p)
	c.Add(&api.Pod{Name: "q"})
	var x any = c
	_, same := x.(*lib.Client[*api.Pod])
	_, other := x.(*lib.Client[*api.Node])
	fmt.Println(c.Names(), c.Has(p), c.Has(&api.Pod{Name: "p"}), same, other)

	l := lib.New(&api.Node{ID: "n"}, &api.Node{ID: "m"})
	fmt.Println(l.First())
}
