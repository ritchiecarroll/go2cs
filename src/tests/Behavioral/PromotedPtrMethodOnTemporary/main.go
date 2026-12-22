package main

import "fmt"

// A pointer-receiver method promoted through an embedded pointer is in the outer struct's value set, so Go calls it on a
// value that is not a variable: a call's result, a map element, a type assertion, a received value, a literal.

type node struct{ name string }

func (n *node) kind() string { return "node" }

type one struct{ *node }
type two struct{ one }
type three struct{ *two }
type valued struct{ mid }
type mid struct{ *under }
type under struct{ node }
type holder struct{ o one }

func (n *node) rename(s string) *node { n.name = s; return n }
func mkh() holder                     { return holder{mk()} }
func mkv() valued                     { return valued{mid{&under{node{"u"}}}} }

func mk() one { return one{&node{"a"}} }

func main() {
	fmt.Println(mk().kind())
	m := map[string]one{"a": mk()}
	fmt.Println(m["a"].kind())
	var x any = mk()
	fmt.Println(x.(one).kind())
	for _, o := range []one{mk()} {
		fmt.Println(o.kind())
	}
	ch := make(chan one, 1)
	ch <- mk()
	fmt.Println((<-ch).kind())
	fmt.Println(one{&node{}}.kind())
	fmt.Println(two{mk()}.kind(), three{&two{mk()}}.kind(), mkh().o.kind(), (mk()).kind(), one(mk()).kind(), mkv().kind())
	fmt.Println(mk().rename("r").name, mkv().rename("v").name, m["a"].rename("in map").name, m["a"].name)
	fmt.Println([1]one{mk()}[0].kind(), func() one { return mk() }().kind())
	defer mk().kind()
	f := mk().kind
	fmt.Println(f())
}
