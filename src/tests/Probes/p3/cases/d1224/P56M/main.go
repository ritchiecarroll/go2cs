package main

import "fmt"

var pkgv any = struct{ A int }{0}

func a() {
	_, ok := pkgv.(struct{ A int })
	fmt.Println(ok)
}

func b() {
	type local struct{ A int }
	fmt.Printf("%T\n", local{1})
}

func main() {
	a()
	b()
	fmt.Printf("%T\n", struct{ A int }{2})
}
