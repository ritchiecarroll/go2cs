package main

import "fmt"

func run(f func() string) string { return f() }

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func named() {
	fmt.Println(run(func() string {
		type local struct{ A int }
		return fmt.Sprintf("%T", local{1})
	}))
}

func arg(v struct{ B int }) string { return fmt.Sprintf("%T", v) }

func named2() {
	type local2 struct{ B int }
	fmt.Println(arg(struct{ B int }(local2{1})), arg(local2{2}))
}

func main() {
	named()
	named2()
	v := struct{ A int }{2}
	w := struct{ B int }{3}
	fmt.Printf("%T %v %T %v\n", v, isAnon(v), w, arg(w))
}
