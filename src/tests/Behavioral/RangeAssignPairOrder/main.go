package main

import "fmt"

type rec struct{ n int }

// Go assigns `for i, x[i] = range y` as `i, x[i] = key, value`: the index is read before i is stored, so each value
// goes to the index the previous iteration left. A range over a function is the
// exception: the Go compiler stores its key first.
func main() {
	a := make([]int, 3)
	i := 9
	for i, a[i%3] = range []int{10, 20, 30} {
		fmt.Println(i, a)
	}
	x := []int{100, 200}
	n := 0
	for n, x[n] = range []int{7, 8} {
		fmt.Println(n, x)
	}
	m := map[int]string{}
	k := 5
	for k, m[k] = range []string{"a", "b"} {
	}
	fmt.Println(k, len(m), m[5], m[0], m[1])
	p := &rec{1}
	q := []*rec{p, {2}, {3}}
	for i, p.n = range []int{4, 5} {
		p = q[i+1]
	}
	fmt.Println(q[0].n, q[1].n, q[2].n)
	var arr [3]int
	j := 0
	for j, arr[j] = range [3]int{1, 2, 3} {
	}
	fmt.Println(j, arr)
	for j, arr[j] = range map[int]int{1: 9} {
	}
	fmt.Println(j, arr)
	j = 2
	for j, arr[j] = range func(yield func(int, int) bool) { _ = yield(0, 50) && yield(1, 60) } {
	}
	fmt.Println(j, arr)
	bs := make([]rune, 3)
	j = 2
	for j, bs[j] = range "xy" {
	}
	fmt.Println(j, bs)
	targetsWithCalls()
}

type node struct {
	n    int
	next *node
}

type box struct {
	i  int
	xs []int
}

func init() {
	// The value's target runs a call that reads the key's variable.
	i := 2
	xs := make([]int, 3)
	at := func() int { return i }
	for i, xs[at()] = range []int{7, 8, 9} {
	}
	fmt.Println(i, xs)
	// The key is a field.
	b := &box{i: 1, xs: make([]int, 3)}
	for b.i, b.xs[b.i] = range []int{4, 5, 6} {
	}
	fmt.Println(b.i, b.xs)
	// The key is a pointer the value is stored through.
	p := &node{n: 1}
	first := p
	q := &node{n: 2}
	for p, p.n = range map[*node]int{q: 9} {
	}
	fmt.Println(first.n, q.n, p == q)
	// The key is an array and the value goes into it.
	var k [2]int
	for k, k[0] = range map[[2]int]int{{1, 2}: 5} {
	}
	fmt.Println(k)
	// The two targets are one variable: the value wins.
	for i, i = range []int{40} {
	}
	fmt.Println(i)
	// Nested index, and a slice of slices.
	grid := [][]int{make([]int, 2), make([]int, 2)}
	idx := []int{1, 0}
	i = 0
	for i, grid[idx[i]][i] = range []int{3, 4} {
	}
	fmt.Println(i, grid)
	// A stored closure sees the key after the assignment.
	var fs []func() int
	i = 1
	ys := make([]int, 2)
	for i, ys[i] = range []int{1, 2} {
		fs = append(fs, func() int { return i })
		if ys[0] == 1 {
			continue
		}
	}
	fmt.Println(fs[0](), ys)
}
