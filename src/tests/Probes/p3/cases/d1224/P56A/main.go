package main

import "fmt"

func a() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func main() {
	a()
	fmt.Printf("%T\n", struct{ A int }{2})
	var v any = struct{ A int }{3}
	_, isAnon := v.(struct{ A int })
	fmt.Println(isAnon)
}
