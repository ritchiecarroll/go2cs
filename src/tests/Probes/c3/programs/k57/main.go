package main

import "fmt"

type fooer interface{ foo() int }
type myint int

func (m myint) foo() int { return int(m) }

func kind[T any](i any) string {
	switch x := i.(type) {
	case T:
		return fmt.Sprint("T ", x)
	case []T:
		return fmt.Sprint("[]T ", len(x))
	case map[string]T:
		return fmt.Sprint("map ", len(x))
	case *T:
		return fmt.Sprint("*T ", *x)
	case func(T) T:
		return "func"
	}
	return "other"
}

func pairs[K comparable, V any](m map[K]V) int {
	type entry struct {
		k K
		v V
	}
	var es []entry
	for k, v := range m {
		es = append(es, entry{k, v})
	}
	return len(es)
}

func count[T any](xs []T) int {
	type node struct {
		v    T
		next *node
	}
	var head *node
	for _, x := range xs {
		head = &node{x, head}
	}
	n := 0
	for ; head != nil; head = head.next {
		n++
	}
	return n
}

func main() {
	n := 7
	fmt.Println(kind[int](1), kind[int]([]int{1}), kind[int](map[string]int{"a": 1}), kind[int](&n), kind[int](func(i int) int { return i }), kind[int]("s"))
	fmt.Println(pairs(map[string]int{"a": 1}), count([]string{"a", "b"}))
	var f fooer = myint(3)
	fmt.Println(kind[fooer](f), kind[myint](f))
}
