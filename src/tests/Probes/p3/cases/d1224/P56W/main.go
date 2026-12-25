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

func outer() {
	f := func() {
		type local struct{ A int }
		fmt.Printf("%T\n", local{1})
		w := struct{ A int }{4}
		fmt.Printf("%T %v\n", w, isAnon(w))
	}
	f()
	u := struct{ A int }{5}
	fmt.Printf("%T %v\n", u, isAnon(u))
}

func main() {
	fmt.Println(isAnonPtr(first))
	outer()
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
