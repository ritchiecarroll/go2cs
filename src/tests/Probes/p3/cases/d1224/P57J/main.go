package main

import "fmt"

var named = func() string {
	type local struct{ A int }
	x := local{1}
	return fmt.Sprintf("%T", x)
}

func main() {
	fmt.Println(named())
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %T\n", v, p)
}
