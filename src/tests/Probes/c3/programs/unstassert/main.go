package main

import "fmt"

func main() {
	var i any = struct{ A int }{1}
	y := i.(struct{ A int })
	p := &y
	p.A = 5
	fmt.Println(y, i)
}
