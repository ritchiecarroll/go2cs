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

func chain() {
	type a struct{ A int }
	type b a
	type c = a
	type d = struct{ A int }
	type e d
	type outer struct {
		In struct{ A int }
		a
	}
	fmt.Printf("%T %T %T %T %T\n", a{1}, b{2}, c{3}, d{4}, e{5})
	fmt.Println(isAnon(a{1}), isAnon(b{2}), isAnon(c{3}), isAnon(d{4}), isAnon(e{5}), isAnonPtr(&d{6}), isAnonPtr(&a{7}))
	o := outer{struct{ A int }{8}, a{9}}
	fmt.Printf("%T %T %v %v\n", o.In, o.a, isAnon(o.In), isAnon(o.a))
}

func main() {
	fmt.Println(isAnonPtr(first))
	chain()
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
