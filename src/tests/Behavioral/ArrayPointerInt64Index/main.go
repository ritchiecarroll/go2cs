package main

import "fmt"

type grid [5]int
type id int64

type holder struct{ cells *[5]int }

// An array reached through a pointer takes an int64 index, as the array itself does.
func main() {
	a := [5]int{1, 2, 3, 4, 5}
	p := &a
	g := &grid{1, 2, 3, 4, 5}
	h := holder{p}
	var i64 int64 = 2
	var named id = 1
	var u64 uint64 = 3
	var i32 int32 = 1
	var up uintptr = 4

	fmt.Println(p[i64], p[u64], p[i32], p[up], p[named], p[i64+1])
	fmt.Println(a[i64], g[i64], g[named], h.cells[i64], (*p)[i64], (&a)[i64])

	p[i64] = 7
	p[u64]++
	p[named] += 2
	g[i64] = 9
	h.cells[i64-2] = 6
	q := &p[i64]
	*q += 1
	fmt.Println(a, *g, p[i64:], p[:u64])

	nested := &[2][3]int{{1, 2, 3}, {4, 5, 6}}
	nested[i64-1][i64] = 8
	fmt.Println(nested[i64-1][i64], *nested, get(nested, 1), first[int64](p, 2))

	defer func() { fmt.Println(recover()) }()
	i64 = 9
	fmt.Println(p[i64])
}

func get(p *[2][3]int, row int64) [3]int { return p[row] }

func first[I int64 | int32](p *[5]int, i I) int { return p[i] }
