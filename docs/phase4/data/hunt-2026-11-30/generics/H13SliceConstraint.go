package main

import "fmt"

type Names []string

func (n Names) Join() string {
	s := ""
	for _, x := range n {
		s += x + ","
	}
	return s
}

func Clone[S ~[]E, E any](s S) S {
	return append(S(nil), s...)
}

func Rev[S ~[]E, E any](s S) S {
	r := make(S, len(s))
	for i, v := range s {
		r[len(s)-1-i] = v
	}
	return r
}

func Keys[M ~map[K]V, K comparable, V any](m M) int { return len(m) }

type Ages map[string]int

func main() {
	n := Names{"a", "b", "c"}
	c := Clone(n)
	c[0] = "z"
	fmt.Println(n, c, Rev(n).Join())
	fmt.Printf("%T %T\n", c, Rev([]int{1}))
	fmt.Println(Keys(Ages{"x": 1, "y": 2}))
	var e Names
	fmt.Println(Clone(e) == nil, len(Rev(e)))
}
