package main

import "fmt"

// 1. local named type in a generic function, fields named like the parameters
func f1[K comparable, V any](k K, v V) string {
	type entry struct {
		K K
		V V
	}
	e := entry{K: k, V: v}
	p := &e
	p.K = k
	return fmt.Sprint(e.K, e.V, p.V)
}

// 2. field named like a parameter the struct binds through another field
func f2[K comparable](k K) string {
	s := struct {
		K int
		x K
	}{K: 1, x: k}
	s.K++
	return fmt.Sprint(s.K, s.x)
}

// 3. field named like a parameter the struct does not use
func f3[K comparable, V any](v V) string {
	s := struct {
		K int
		V V
	}{2, v}
	return fmt.Sprint(s.K, s.V)
}

// 4. the parameter is reached only through another local named type
func f4[K comparable](k K) string {
	type inner struct{ x K }
	type outer struct {
		K  int
		in inner
	}
	o := outer{K: 3, in: inner{k}}
	return fmt.Sprint(o.K, o.in.x)
}

// 5. nested anonymous struct in a package-level generic type
type Tree[K comparable] struct {
	node struct {
		K    K
		left int
	}
}

// 6. defined type over an instantiation
type Pair[K comparable, V any] struct {
	K K
	V V
}
type SP Pair[string, int]

// 7. array field: the value-clone stamp
func f7[K comparable](k K) string {
	a := struct {
		K K
		A [2]int
	}{K: k}
	b := a
	b.A[0] = 9
	return fmt.Sprint(a.K, a.A, b.A)
}

// 8. field names printed
func f8[K comparable, V any](k K, v V) string {
	return fmt.Sprintf("%+v", struct {
		K K
		V V
	}{k, v})
}

func main() {
	fmt.Println(f1("a", 1), f2("b"), f3[string]("c"), f4("d"))
	var t Tree[string]
	t.node.K = "t"
	fmt.Println(t.node.K, t.node.left)
	sp := SP{K: "s", V: 1}
	p := Pair[string, int](sp)
	fmt.Println(sp.K, p.V)
	fmt.Println(f7("e"), f8("f", 2))
	fmt.Printf("%+v\n", Pair[string, int]{"g", 3})
}
