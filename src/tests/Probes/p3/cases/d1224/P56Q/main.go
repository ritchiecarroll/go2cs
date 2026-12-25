package main

import "fmt"

var first any = []struct{ A int }{{0}}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonSlice(v any) bool {
	_, ok := v.([]struct{ A int })
	return ok
}

func named() {
	type local struct{ A int }
	fmt.Printf("%T %v\n", local{1}, isAnon(local{1}))
}

func main() {
	fmt.Println(isAnonSlice(first))
	named()
	v := struct{ A int }{2}
	fmt.Printf("%T %v\n", v, isAnon(v))
	w := []struct{ A int }{{3}}
	fmt.Printf("%T %v\n", w, isAnonSlice(w))
}
