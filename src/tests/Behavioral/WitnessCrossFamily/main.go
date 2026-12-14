package main

import (
	"fmt"

	"WitnessCrossFamily/api"
	"WitnessCrossFamily/check"
	"WitnessCrossFamily/lib"
	"WitnessCrossFamily/wrap"
)

func main() {
	var c lib.Client[*api.Node]
	c.Put(&api.Node{Name: "a"})
	var s check.Store[*api.Node] = c.Store()
	fmt.Println(s.Names(), check.Default().Names())

	var c2 lib.Client[api.Object]
	c2.Put(api.Item{ID: "i"})
	var s2 check.Store[api.Object] = c2.Store()
	fmt.Println(s2.Names())

	_, ok := c.Boxed().(check.Store[*api.Node])
	_, ok2 := c2.Boxed().(check.Store[api.Object])
	fmt.Println(ok, ok2)

	m, ok3 := lib.Make(&api.Node{Name: "m"}).(check.Store[*api.Node])
	fmt.Println(m.Names(), ok3)

	var h wrap.Holder[*api.Node]
	h.Put(&api.Node{Name: "h"})
	var c3 lib.Client[*api.Node] = h.Client()
	var s3 check.Store[*api.Node] = c3.Store()
	fmt.Println(s3.Names())
}
