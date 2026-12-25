// Review probe 2: parenthesized targets in the forms the first probe left out.
package main

import (
	"errors"
	"fmt"
)

type pair struct{ a, b int }

type outer struct {
	in  pair
	arr [3]int
	p   *pair
	m   map[string]int
}

type counter struct{ n int }

func (c *counter) bump() { (c.n)++; (*c).n += 10; ((c)).n-- }
func (c *counter) reset() { (*c) = counter{n: 1} }
func (c counter) local() int { (c.n) *= 3; return c.n }

func swapOf[T any](x, y *T) { (*x), (*y) = (*y), (*x) }

func set[S ~[]E, E any](s S, i int, v E) { (s)[i] = v; ((s))[(i)] = v }

func two() (int, error) { return 5, errors.New("e") }

var gx, gy = 1, 2
var garr [4]int
var gp = &pair{3, 4}

func main() {
	// 1: deref kept inside further parentheses
	p := &pair{1, 2}
	(*(p)).a, (*(p)).b = (*(p)).b, (*(p)).a
	fmt.Println("01", *p)
	(*p).a, (*p).b = (*p).b, (*p).a
	fmt.Println("02", *p)
	arr := [3]int{1, 2, 3}
	pa := &arr
	(*(pa))[0], (*(pa))[2] = (*(pa))[2], (*(pa))[0]
	fmt.Println("03", arr)
	((arr))[((1))], (arr[(2)]) = (arr[(2)]), ((arr))[((1))]
	fmt.Println("04", arr)
	pp := &p
	*(*(pp)) = pair{7, 8}
	(**pp).a, ((*pp)).b = ((*pp)).b, (**pp).a
	fmt.Println("05", *p)

	// 2: nested fields and elements
	o := outer{in: pair{1, 2}, arr: [3]int{4, 5, 6}, p: &pair{7, 8}, m: map[string]int{"k": 9}}
	((o).in).a, (o.in.b) = (o.in.b), ((o).in).a
	(o.arr)[0], ((o).arr[2]) = o.arr[2], o.arr[0]
	(o.p).a, (*o.p).b = (*o.p).b, (o.p).a
	(o.m)["k"], (o.m["z"]) = o.m["z"], o.m["k"]
	fmt.Println("06", o.in, o.arr, *o.p, o.m)
	po := &o
	(po.in), (po.p) = pair{10, 11}, (&pair{12, 13})
	((po).arr[1])++
	(po.m["k"]) += 5
	fmt.Println("07", o.in, o.arr, *o.p, o.m)

	// 3: methods and generics
	c := counter{}
	c.bump()
	fmt.Println("08", c, c.local(), c)
	c.reset()
	fmt.Println("09", c)
	s1, s2 := "x", "y"
	swapOf(&s1, &s2)
	fs := []float64{1, 2}
	set(fs, 1, 2.5)
	fmt.Println("10", s1, s2, fs)

	// 4: package-level targets
	(gx), (gy) = (gy), (gx)
	(garr[gx]), (garr)[gy] = 5, 6
	(gp.a), (*gp).b = (*gp).b, (gp.a)
	(*gp) = pair{gp.b, gp.a}
	fmt.Println("11", gx, gy, garr, *gp)

	// 5: statements that hold an assignment
	var n int
	var err error
	if (n), (err) = two(); (err) != nil {
		fmt.Println("12", n, err)
	}
	switch (n) = n * 2; n {
	case 10:
		fmt.Println("13 ten")
	}
	i, j := 0, 9
outer:
	for (i), (j) = 1, 8; i < j; (i), (j) = i+1, j-1 {
		if i == 3 {
			break outer
		}
	}
	fmt.Println("14", i, j)
	func() {
		defer func() { (n), (i) = (i), (n); fmt.Println("15", n, i) }()
		(n)++
	}()
	done := make(chan int, 1)
	go func() { (n) = 77; done <- 1 }()
	<-done
	fmt.Println("16", n)

	// 6: a swap of three, and a target read on the right through another name
	a, b, d := 1, 2, 3
	(a), (b), (d) = (b), (d), (a)
	q := &a
	(*q), (a) = a+1, (*q)+10
	fmt.Println("17", a, b, d)
	xs := []int{1, 2, 3}
	k := 0
	(k), (xs[k]) = 2, 9
	fmt.Println("18", k, xs)
	(xs[k]), (k) = 7, 0
	fmt.Println("19", k, xs)

	// 7: string, interface, func and channel targets
	var any1, any2 any = 1, "s"
	(any1), (any2) = (any2), (any1)
	f1, f2 := func() int { return 1 }, func() int { return 2 }
	(f1), (f2) = (f2), (f1)
	c1, c2 := make(chan int, 1), make(chan int, 2)
	(c1), (c2) = (c2), (c1)
	fmt.Println("20", any1, any2, f1(), f2(), cap(c1), cap(c2))

	// 8: range with element and field targets through a pointer
	var acc pair
	pacc := &acc
	for (pacc.a), ((*pacc).b) = range []int{4, 5} {
	}
	for (arr[0]) = range 3 {
	}
	var key string
	for (key), (o.arr[0]) = range map[string]int{"q": 42} {
	}
	fmt.Println("21", acc, arr, key, o.arr)
}
