package main

import "fmt"

func early() {
	v := struct{ A int }{1}
	p := &v
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}

func named() {
	type local struct{ A int }
	x := local{2}
	fmt.Printf("%T %v %v\n", x, isAnon(x), isAnonPtr(&x))
}

var first any = &struct{ A int }{0}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonPtr(v any) bool {
	_, ok := v.(*struct{ A int })
	return ok
}

func main() {
	fmt.Println(isAnonPtr(first))
	early()
	named()
	v := struct{ A int }{3}
	fmt.Printf("%T %v\n", v, isAnon(v))
}
