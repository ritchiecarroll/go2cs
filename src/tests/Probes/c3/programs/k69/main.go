package main

import "fmt"

func a() any { return struct{ X, Y int }{1, 2} }
func b() any { return struct{ X, Y int }{1, 2} }
func n() any { return struct{ x int }{1} }
func o() any { return struct{ In struct{ N int } }{struct{ N int }{3}} }
func p() any { return struct{ In struct{ N int } }{struct{ N int }{3}} }
func t() any { return struct{ X int `k:"v"` }{1} }
func u() any { return struct{ X int }{1} }
func f() any { return struct{ F func() }{} }

type holder struct{ v any }

func main() {
	fmt.Println(a() == b(), a() != b(), a() == any(struct{ X, Y int }{1, 2}), a() == struct{ X, Y int }{1, 3})
	fmt.Println(n() == any(struct{ x int }{1}), o() == p(), t() == u())
	m := map[any]string{a(): "a"}
	m[b()] = "b"
	fmt.Println(len(m), m[struct{ X, Y int }{1, 2}])
	seen := map[holder]bool{{a()}: true}
	fmt.Println(seen[holder{b()}], holder{a()} == holder{b()}, [1]any{a()} == [1]any{b()})
	switch a() {
	case b():
		fmt.Println("same")
	default:
		fmt.Println("other")
	}
	defer func() { fmt.Println(recover()) }()
	fmt.Println(f() == any(struct{ F func() }{}))
}
