package main

import "fmt"

func funcSingle(a uint32) uint32 {
	var f func(struct{ A uint32 }) struct{ B uint32 }
	f = func(x struct{ A uint32 }) struct{ B uint32 } { return struct{ B uint32 }{x.A + 1} }
	return f(struct{ A uint32 }{a}).B
}

func main() {
	fmt.Println(funcSingle(4))
}
