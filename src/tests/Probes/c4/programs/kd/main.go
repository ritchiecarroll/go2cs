package main

import "fmt"

type cfg struct{ extra map[any]string }

func main() {
	c := []cfg{{map[any]string{}}}
	c[0].extra["k"] = "v"
	var p *cfg = &c[0]
	p.extra["a"+"b"] = "w"
	n := map[any]string{}
	n["k"] = "v"
	n[""] = "e"
	fmt.Println(c, n)
}
