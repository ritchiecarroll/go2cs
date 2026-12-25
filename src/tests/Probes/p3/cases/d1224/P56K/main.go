package main

import "fmt"

func a() {
	var keep *struct{ A int }
	keep = &struct{ A int }{1}
	again, ok := any(keep).(*struct{ A int })
	fmt.Printf("%T %v %v\n", keep, again == keep, ok)
}

func b() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{2})
}

func main() {
	a()
	b()
	var v any = struct{ A int }{3}
	_, same := v.(struct{ A int })
	fmt.Printf("%T %v\n", v, same)
}
