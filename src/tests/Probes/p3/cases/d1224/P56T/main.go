package main

import "fmt"

type Named struct{ A int }

var first any = &struct{ A int }{0}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isAnonPtr(v any) bool {
	_, ok := v.(*struct{ A int })
	return ok
}

func named() {
	fmt.Printf("%T\n", Named{1})
}

func main() {
	fmt.Println(isAnonPtr(first))
	named()
	v := struct{ A int }{2}
	fmt.Printf("%T %v\n", v, isAnon(v))
}
