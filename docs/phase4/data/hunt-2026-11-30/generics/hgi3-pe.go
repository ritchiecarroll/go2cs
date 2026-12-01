package main

import "fmt"

func pairs[K comparable, V any](k K, v V) []struct {
	Key K
	Val V
} {
	return []struct {
		Key K
		Val V
	}{{k, v}}
}

// fields named like the type parameters
func named[K comparable, V any](k K, v V) struct {
	K K
	V V
} {
	return struct {
		K K
		V V
	}{k, v}
}

func first[K comparable, V any](e struct {
	Key K
	Val V
}) K {
	return e.Key
}

func plain(e struct {
	Key string
	Val int
}) string {
	return e.Key
}

type Box[T any] struct{ items []T }

func (b *Box[T]) Each() []struct {
	I int
	X T
} {
	var out []struct {
		I int
		X T
	}
	for i, x := range b.items {
		out = append(out, struct {
			I int
			X T
		}{i, x})
	}
	return out
}

func main() {
	r := pairs("a", 1)
	fmt.Println("inferred", r[0].Key, r[0].Val, len(r))
	for _, e := range pairs("b", 2) {
		fmt.Println("range", e.Key, e.Val)
	}
	n := named("c", 3)
	fmt.Println("named like params", n.K, n.V)
	n.V = 4
	fmt.Println("write", n.V)
	e := r[0]
	e.Val++
	fmt.Println("copy", e, r[0])
	fmt.Println("to generic", first(r[0]))
	fmt.Println("to plain", plain(r[0]))
	var spelled struct {
		Key string
		Val int
	} = r[0]
	fmt.Println("spelled", spelled.Key)
	var sl []struct {
		Key string
		Val int
	} = pairs("d", 5)
	fmt.Println("spelled slice", sl[0].Val)
	m := map[string]struct {
		Key string
		Val int
	}{"k": r[0]}
	fmt.Println("map value", m["k"].Val)
	b := &Box[string]{[]string{"x", "y"}}
	for _, it := range b.Each() {
		fmt.Println("method", it.I, it.X)
	}
	fmt.Println("equal", r[0] == pairs("a", 1)[0], fmt.Sprintf("%v %+v", r[0], n))
}
