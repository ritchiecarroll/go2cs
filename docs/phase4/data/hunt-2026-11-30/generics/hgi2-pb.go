package main

import "fmt"

// the same written shape in two generic functions, parameter order differs
func ga[K comparable, V any](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

func gb[V any, K comparable](k K, v V) any {
	s := struct {
		K K
		V V
	}{k, v}
	return s
}

// the same shape in a second function with the same parameter list
func gc[K comparable, V any](k K, v V) int {
	s := []struct {
		K K
		V V
	}{{k, v}}
	return len(s)
}

// a method of a generic type: anonymous struct and a local named type over the receiver's parameters
type OM[K comparable, V any] struct {
	keys []K
	m    map[K]V
}

func (o *OM[K, V]) Items() []struct {
	Key K
	Val V
} {
	out := make([]struct {
		Key K
		Val V
	}, 0, len(o.keys))
	for _, k := range o.keys {
		out = append(out, struct {
			Key K
			Val V
		}{k, o.m[k]})
	}
	return out
}

func (o *OM[K, V]) Count() int {
	type entry struct {
		k K
		v V
	}
	var es []entry
	for _, k := range o.keys {
		es = append(es, entry{k, o.m[k]})
	}
	return len(es)
}

func use[K comparable, V any](e struct {
	K K
	V V
}) K {
	return e.K
}

func main() {
	var xs []struct {
		K string
		V int
	} = ga("a", 1)
	fmt.Println(xs[0].K, xs[0].V, gb("b", 2), gc("c", 3), use(ga("d", 4)[0]))
	o := &OM[string, int]{[]string{"x"}, map[string]int{"x": 5}}
	fmt.Println(o.Items()[0].Key, o.Items()[0].Val, o.Count())
}
