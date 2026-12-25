package main

import "fmt"

type T struct{ n int }

func (t T) a(m map[string]int) int               { return len(m) }
func (t T) b(m map[string]int, n int) int        { return len(m) + n }
func (t T) c(n int, m map[string][]int)          { fmt.Println(len(m) + n) }
func (t T) d(m map[string]int, k string) (int, bool) { v, ok := m[k]; return v, ok }
func (t T) e(arr [2]int, m map[string]int) int   { return len(m) + len(arr) }

func main() {
	m := map[string]int{"a": 1}
	fmt.Println(T.a(T{}, m))
	fmt.Println(T.b(T{}, m, 1))
	T.c(T{}, 1, nil)
	fmt.Println(T.d(T{}, m, "a"))
	fmt.Println(T.e(T{}, [2]int{}, m))
	f := T.e
	fmt.Println(f(T{}, [2]int{}, m))
	var g func(T, [2]int, map[string]int) int = T.e
	fmt.Println(g(T{}, [2]int{}, m))
}
