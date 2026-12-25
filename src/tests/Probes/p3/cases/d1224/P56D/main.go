package main

import "fmt"

var pkg any = struct{ A int }{0}

func a() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func b() any { return struct{ A int }{2} }

func main() {
	a()
	v := b()
	_, same := v.(struct{ A int })
	fmt.Printf("%T %T %v %v\n", pkg, v, same, pkg == any(struct{ A int }{0}))
}
