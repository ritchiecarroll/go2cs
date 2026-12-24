// A constraint whose only type term is a type literal without a tilde, embedded as it stands: interface{ []byte }.
package main

import "fmt"

type Bytes interface{ []byte }
type Table interface{ map[string]int }
type Callback interface{ func(int) int }
type Queue interface{ chan int }
type Quad interface{ [4]int }
type Point interface{ struct{ X, Y int } }
type Nested interface{ Bytes }
type Of[E any] interface{ []E }
type TableOf[K comparable, V any] interface{ map[K]V }
type Either interface{ map[string]int | map[string]string }

func length(b []byte) int { return len(b) }

func bytesOf[T Bytes](t T) int {
	t[0] = 'x'
	return length(t) + len(t)
}

func zero[T Bytes]() bool {
	var t T
	return t == nil && length(t) == 0
}

func nested[T Nested](t T) string { return string(t) }

func table[T Table](t T) int {
	t["n"]++
	total := 0
	for _, v := range t {
		total += v
	}
	return total + len(t)
}

func queue[T Queue](q T) int {
	q <- 7
	return <-q
}

func quad[T Quad](a T) int { return a[1] + len(a) }

func point[T Point](p T) string { return fmt.Sprint(p) }

func elements[S Of[E], E any](s S) []E { return append(s, s...) }

func keys[M TableOf[K, V], K comparable, V any](m M, k K) (V, bool) { v, ok := m[k]; return v, ok }

func either[M Either](m M) int { return len(m) }

func main() {
	b := []byte("abc")
	fmt.Println(bytesOf(b), string(b), zero[[]byte](), nested([]byte("nested")))
	fmt.Println(table(map[string]int{"a": 1, "b": 2}))
	fmt.Println(queue(make(chan int, 1)), quad([4]int{1, 2}))
	fmt.Println(point(struct{ X, Y int }{3, 4}))
	fmt.Println(elements([]string{"e"}), either(map[string]string{"a": "b"}))
	fmt.Println(keys(map[string]bool{"k": true}, "k"))
}
