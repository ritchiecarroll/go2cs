package main

import "fmt"

func a() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func b() any { return struct{ A int }{2} }

func main() {
	a()
	v := b()
	_, isAnon := v.(struct{ A int })
	fmt.Printf("%T %v\n", v, isAnon)
}
