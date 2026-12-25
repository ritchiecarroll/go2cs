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

func gen[E any](e E) {
	type local struct{ A int }
	type pair struct {
		A int
		E E
	}
	fmt.Printf("%T %T\n", local{1}, pair{1, e})
	w := struct{ A int }{4}
	fmt.Printf("%T %v\n", w, isAnon(w))
}

func main() {
	fmt.Println(isAnonPtr(first))
	gen("x")
	gen(7)
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
