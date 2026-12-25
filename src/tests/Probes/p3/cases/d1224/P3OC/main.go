// Types declared in a function, inside the struct behind the pointer.
package main

import "fmt"

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

type N int

func f1() any { type T int; return &struct{ X T }{1} }
func f2(a any) bool {
	type T int
	_, ok := a.(*struct{ X T })
	return ok
}
func f3() (bool, bool) {
	type T string
	var a any = &struct{ X T }{"s"}
	_, ok := a.(*struct{ X T })
	_, ok2 := f1().(*struct{ X T })
	return ok, ok2
}
func h1() any       { return &struct{ X N }{1} }
func h2(a any) bool { _, ok := a.(*struct{ X N }); return ok }
func h3(a any) bool {
	type N string
	_, ok := a.(*struct{ X N })
	return ok
}
func k1() any {
	type T = int
	return &struct{ X T }{1}
}
func k2(a any) bool { _, ok := a.(*struct{ X int }); return ok }
func k3(a any) bool {
	type T = string
	_, ok := a.(*struct{ X T })
	return ok
}
func s1() any {
	type T struct{ v int }
	return &struct{ X []T }{[]T{{1}}}
}
func s2(a any) bool {
	type T struct{ v int }
	_, ok := a.(*struct{ X []T })
	return ok
}

func main() {
	line(1, f2(f1()), f2(&struct{ X int }{}))
	a, b := f3()
	line(2, a, b)
	line(3, h2(h1()), h3(h1()), h2(&struct{ X N }{2}))
	line(4, k2(k1()), k3(k1()), k3(&struct{ X string }{}))
	line(5, s2(s1()))
}
