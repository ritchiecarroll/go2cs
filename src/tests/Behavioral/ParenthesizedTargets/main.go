// Program ParenthesizedTargets assigns to targets that stand in parentheses. Go reads the parentheses as grouping
// alone, so each line prints what its twin without them prints: a parallel assignment reads every operand before it
// stores, and a panic on the right stores nothing.
package main

import "fmt"

type node struct {
	val  int
	next *node
	arr  [3]int
	tags map[string]int
}

func swap(a, b *int) { (*a), (*b) = (*b), (*a) }

func swapPlain(a, b *int) { *a, *b = *b, *a }

func swapAny[T any](a, b *T) { (*a), (*b) = *b, *a }

func pair() (int, int) { return 7, 8 }

// try reports the panic f ends with.
func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked:", r)
		}
	}()
	f()
}

func variables() {
	p, y := new(int), 2
	*p = 1
	(*p), y = y, (*p)
	fmt.Println("deref", *p, y)

	q, z := new(int), 2
	*q = 1
	*q, z = z, *q
	fmt.Println("plain", *q, z)

	(*p), y = y, *p
	fmt.Println("deref target", *p, y)
	y, (*p) = (*p), y
	fmt.Println("deref second", *p, y)
	(**&p), (*q) = (*q), (**&p)
	pp := &p
	(**pp), (*q) = (*q), (**pp)
	(*q), z = z+10, (**pp)
	fmt.Println("two levels", *p, *q, z)

	a, b, c := 1, 2, 3
	(a), (b) = (b), (a)
	fmt.Println("names", a, b)
	(a), b, (c) = c, (a), b
	fmt.Println("three", a, b, c)
	(a), (_) = b, c
	(_), b = pair()
	fmt.Println("blank", a, b)
	(a), (*p) = pair()
	fmt.Println("results", a, *p)
	a, b = 1, 1
	for range 5 {
		(a), b = b, (a)+b
	}
	fmt.Println("fibonacci", a, b)
}

func elements() {
	s := []int{1, 2, 3, 4}
	i := 0
	(s[0]), (s[1]) = s[1], s[0]
	fmt.Println("slice", s)
	(i), (s[i]) = 2, 9
	fmt.Println("index first", i, s)
	(s)[i], ((s)[3]) = (s)[3], s[i]
	fmt.Println("operand", s)
	p := &s[1]
	(*p), s[i] = s[i], (*p)+20
	fmt.Println("alias", s)

	arr := [3]int{1, 2, 3}
	pa := &arr
	(arr[0]), (arr[2]) = arr[2], arr[0]
	((*pa)[1]), (pa[2]) = pa[2], (*pa)[1]
	fmt.Println("array", arr)

	m := map[string]int{"a": 1, "b": 2}
	(m["a"]), (m["b"]) = m["b"], m["a"]
	(m["c"]), i = i, (m["a"])
	(m)["d"], (m["e"]) = 4, 5
	fmt.Println("map", m, i)

	grid := [][]int{{1, 2}, {3, 4}}
	(grid[0][1]), (grid[1])[0] = grid[1][0], grid[0][1]
	(grid[0]), (grid[1]) = grid[1], grid[0]
	fmt.Println("nested", grid)
}

func fields() {
	n := node{val: 1, tags: map[string]int{}}
	n.next = &node{val: 2}
	(n.val), (n.next.val) = n.next.val, n.val
	y := 6
	(n.val), y = y, (n.val)
	(*n.next).val, y = y, (*n.next).val
	fmt.Println("field", n.val, n.next.val, y)
	var r struct{ f, g int }
	r.f, r.g = 1, 2
	(r.f), (r.g) = (r.g), (r.f)
	fmt.Println("two fields", r)
	(n).arr[0], ((n.arr)[1]) = 5, n.val
	(n.arr[1]), (n.arr[0]) = n.arr[0], n.arr[1]
	(n.tags["x"]), (n.tags)["y"] = n.arr[0], n.arr[1]
	fmt.Println("field parts", n.arr, n.tags)

	pn := &n
	(pn.val), ((*pn).next) = 10, &node{val: pn.val}
	(*pn).val, (pn.next.val) = (*pn).next.val, (pn.val)
	fmt.Println("pointer", pn.val, pn.next.val)

	// The list reverses in place: each target's operand is read before the assignment.
	var head *node
	for v := 1; v <= 3; v++ {
		head = &node{val: v, next: head}
	}
	var prev *node
	for cur := head; cur != nil; {
		(cur.next), (prev), (cur) = prev, cur, cur.next
	}
	for cur := prev; cur != nil; (cur) = cur.next {
		fmt.Print(cur.val, " ")
	}
	fmt.Println("reversed")
}

func panics() {
	a, i, zero := []int{1, 2}, 9, 0
	var e any = "text"
	var none *int
	p, y := new(int), 2

	try("index", func() { (*p), y = 5, a[i] })
	fmt.Println(*p, y)
	try("nil pointer", func() { (*p), y = 5, *none })
	fmt.Println(*p, y)
	try("assertion", func() { (*p), (y) = 5, e.(int) })
	fmt.Println(*p, y)
	try("division", func() { (y), (*p) = 5, 7/zero })
	fmt.Println(*p, y)
	try("index value", func() { (*p), y = 5, y/a[zero*i]/zero })
	fmt.Println(*p, y)
	try("plain", func() { *p, y = 5, a[i] })
	fmt.Println(*p, y)
}

func single() {
	x, s, m, n := 1, []int{1, 2}, map[string]int{}, node{}
	p := &x
	var f8 uint8 = 250
	var text string
	var err error
	(x) = 2
	(*p) += 3
	(x)++
	(*p)--
	(f8) += 10
	(f8)++
	(s[1]) <<= 3
	(s)[0] = 7
	(m["k"])++
	(m["k"]) += 2
	(n.val) -= 4
	(n.arr[2]) |= 6
	(text) += "ab"
	(s) = append(s, (x))
	(err) = fmt.Errorf("e%d", x)
	fmt.Println("single", x, f8, s, m, n.val, n.arr, text, err)

	v, ok := 0, false
	(v), (ok) = m["k"]
	fmt.Println("comma ok", v, ok)
	var e any = 5
	(s[0]), (ok) = e.(int)
	fmt.Println("assertion", s, ok)
}

func loops() {
	k, v, s := 0, 0, []int{4, 5, 6}
	var n node
	for (k), (v) = range s {
	}
	fmt.Println("range", k, v)
	for (n.val), (n.arr[1]) = range s {
	}
	for (s[0]) = range 3 {
	}
	fmt.Println("range targets", n.val, n.arr, s)
	for (k) = range func(yield func(int) bool) { _ = yield(8) && yield(9) } {
	}
	fmt.Println("range func", k)

	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	ok := false
	select {
	case (k) = <-ch:
	}
	select {
	case (s[1]), (ok) = <-ch:
	}
	(v), (ok) = <-ch
	fmt.Println("receive", k, s, v, ok)
}

func closures() {
	a, b := 1, 2
	pa := &a
	flip := func() { (a), (b) = b, a }
	flip()
	fmt.Println("closure", a, b, *pa)
	func() {
		defer func() { (a), (b) = b, a }()
	}()
	fmt.Println("defer", a, b, *pa)
}

func main() {
	variables()
	elements()
	fields()
	panics()
	single()
	loops()
	closures()

	x, y := 1, 2
	swap(&x, &y)
	swapPlain(&x, &y)
	swapAny(&x, &y)
	s, t := "s", "t"
	swapAny(&s, &t)
	fmt.Println("swaps", x, y, s, t)
}
