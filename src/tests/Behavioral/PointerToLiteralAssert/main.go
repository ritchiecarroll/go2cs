// A pointer to an unnamed struct, asserted in one function and made in another: Go has one type for the two, and the pointer the
// assertion gives is the one that was made. In either order, over two files, in a package variable, a type switch and a type argument.
package main

import "fmt"

func a1(a any) bool { _, ok := a.([]struct{ L [2]int }); return ok }
func a2(a any) bool { _, ok := a.(*struct{ H [2]int }); return ok }
func a3(a any) bool { _, ok := a.(*struct{ I int }); return ok }
func a4(a any) bool { _, ok := a.(*struct{ J int }); return ok }
func a5(a any) bool { _, ok := a.([]*struct{ K int }); return ok }
func a6(a any) bool { _, ok := a.(*struct{ N int }); return ok }

var v1 = []struct{ L [2]int }{{}}
var v2 = &struct{ H [2]int }{}
var v3 = new(struct{ I int })
var v4 struct{ J int }
var v5 = []*struct{ K int }{{1}}
var v6 any = &struct{ N int }{}

func b1(a any) bool { _, ok := a.(*struct{ X int }); return ok }
func b2(a any) bool { _, ok := a.(*struct{ Y []int }); return ok }
func b3(a any) string {
	switch a.(type) {
	case *struct{ Z int }:
		return "z"
	case *struct{ Z string }:
		return "zs"
	case *struct {
		Z int `json:"z"`
	}:
		return "tag"
	}
	return "-"
}

// Pub's type is public in C#.
var Pub = &struct{ X int }{1}

type Holder struct{ F *struct{ Y []int } }

func Make() *struct{ Z int }         { return &struct{ Z int }{} }
func (Holder) M() *struct{ Y []int } { return &struct{ Y []int }{} }

func is[T any](a any) bool { _, ok := a.(T); return ok }

func mk() any { return &struct{ G int }{1} }

func same(a any) bool {
	p := a.(*struct{ N int })
	p.N = 9
	return a == any(p)
}

func forms() {
	fmt.Println(b1(Pub), b2(Holder{&struct{ Y []int }{}}.F), b2(Holder{}.M()), b3(Make()), b3(&struct{ Z string }{}), b3(&struct {
		Z int `json:"z"`
	}{}))
	fmt.Println(is[*struct{ G int }](mk()), is[*struct{ G string }](mk()), is[struct{ G int }](mk()))
	fmt.Println(same(v6), v6.(*struct{ N int }).N)
	m := map[any]int{v6: 1}
	fmt.Println(m[v6.(*struct{ N int })])
}

func main() {
	fmt.Println(a1(v1), a2(v2), a3(v3), a4(&v4), a5(v5), a6(v6))
	forms()
	functions()

	ownTypes()
	unnamedAfterOwnTypes()
}
