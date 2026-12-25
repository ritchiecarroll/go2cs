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

var named = func() string {
	type local struct{ A int }
	x := local{1}
	return fmt.Sprintf("%T %v", x, isAnon(x))
}

func init() {
	type inInit struct{ A int }
	fmt.Printf("%T %v\n", inInit{1}, isAnon(inInit{1}))
}

func main() {
	fmt.Println(isAnonPtr(first))
	fmt.Println(named())
	v := struct{ A int }{2}
	p := &struct{ A int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), p, isAnonPtr(p))
}
