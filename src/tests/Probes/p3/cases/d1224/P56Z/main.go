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

func main() {
	fmt.Println(isAnonPtr(first))
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
	named()
	later()
}

func named() {
	type local struct{ A int }
	x := local{1}
	fmt.Printf("%T %v\n", x, isAnon(x))
}

func later() {
	v := struct{ A int }{8}
	p := &struct{ A int }{9}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
	type local struct{ A int }
	y := local(v)
	fmt.Printf("%T %v\n", y, isAnon(y))
}
