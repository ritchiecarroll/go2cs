// Review probe: structs declared in a generic function that carries the companion, in the forms of the must-fix.
package main

import "fmt"

func made[V any]() any {
	var z V
	s := make([]struct{ a [2]V }, 1)
	return fmt.Sprint(z, len(s), len(s[0].a))
}

func newed[V any]() any {
	var z V
	p := new(struct {
		a [2]V
		n int
	})
	p.n = len(p.a)
	return fmt.Sprint(z, p.n)
}

func namedLocal[V any](one V) any {
	type cell struct {
		a [2]V
		v V
	}
	var z V
	c := cell{v: one}
	cs := []cell{{a: [2]V{one}}, {}}
	return fmt.Sprint(z, c.v, len(c.a), cs[0].a[0], len(cs))
}

func inClosure[V any](one V) any {
	var z V
	f := func() any {
		var s struct {
			a [2]V
			v V
		}
		s.v = one
		s.a[0] = one
		return fmt.Sprint(s.v, s.a[0], len(s.a))
	}
	return fmt.Sprint(z, f())
}

func twoParams[K comparable, V any](k K, one V) any {
	var zk K
	var zv V
	var s struct {
		ks [2]K
		vs [2]V
	}
	s.ks[0], s.vs[0] = k, one
	return fmt.Sprint(zk, zv, s.ks[0], s.vs[0], len(s.ks), len(s.vs))
}

func main() {
	fmt.Println(made[[3]int](), made[int](), made[string]())
	fmt.Println(newed[string](), newed[int]())
	fmt.Println(namedLocal([3]int{1, 2, 3}), namedLocal(7), namedLocal("s"))
	fmt.Println(inClosure([3]int{1, 2, 3}), inClosure(7))
	fmt.Println(twoParams("k", [3]int{1, 2, 3}), twoParams([2]int{4, 5}, 7), twoParams(1, 2))
}
