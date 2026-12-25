package main

import "fmt"

var first any = &struct{ A int }{0}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonPtr(v any) bool {
	_, ok := v.(*struct{ A int })
	return ok
}

func aliased() {
	type local = struct{ A int }
	x := local{1}
	q := &local{6}
	fmt.Printf("%T %v %T %v\n", x, isAnon(x), q, isAnonPtr(q))
}

func main() {
	fmt.Println(isAnonPtr(first))
	aliased()
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
