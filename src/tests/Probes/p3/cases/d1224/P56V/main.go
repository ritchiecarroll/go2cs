package main

import "fmt"

type T struct{}

var first any = &struct{ A int }{0}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonPtr(v any) bool {
	_, ok := v.(*struct{ A int })
	return ok
}

func (T) named() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func main() {
	fmt.Println(isAnonPtr(first))
	T{}.named()
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
