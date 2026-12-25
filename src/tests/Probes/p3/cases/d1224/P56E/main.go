package main

import "fmt"

var pkg any = struct{ A int }{0}

func a() {
	type local struct{ A int }
	fmt.Printf("%T\n", struct{ local }{local{1}})
}

func main() {
	a()
	var v any = struct{ A int }{2}
	_, same := v.(struct{ A int })
	fmt.Printf("%T %T %v %v\n", pkg, v, same, pkg == any(struct{ A int }{0}))
}
