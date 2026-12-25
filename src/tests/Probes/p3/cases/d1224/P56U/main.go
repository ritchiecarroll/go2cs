package main

import "fmt"

var first any = map[string]struct{ A int }{"k": {0}}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonMap(v any) bool {
	_, ok := v.(map[string]struct{ A int })
	return ok
}

func named() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func main() {
	fmt.Println(isAnonMap(first))
	named()
	v := struct{ A int }{2}
	fmt.Printf("%T %v\n", v, isAnon(v))
	m := map[string]struct{ A int }{"k": {3}}
	fmt.Printf("%T %v\n", m, isAnonMap(m))
}
