package main

import "fmt"

type box struct{ n int }

func (b *box) Name() string { return fmt.Sprint("box ", b.n) }

type namer interface{ Name() string }

func show(n namer) string { return n.Name() }

func set(p *int) { *(p) = 7 }

func run(v box, a [3]int, f func(int) int, s []int) (r int, err error) {
	q := &(v)
	q.n = 5
	(v).n++
	(v) = box{(v).n + 1}
	(a)[1] = 4
	z := &(a)
	z[2] = 9
	(r) = (f)(2)
	(r)++
	(s)[0] = (r)
	defer func() { (r) += 10 }()
	fmt.Println(v.n, q.n, a, show(&(v)), len((s)), s)
	set(&(r))
	return (r), (err)
}

func main() {
	local := &box{3}
	m := (local)
	m.n++
	fmt.Println(local.n, show((local)))
	fmt.Println(run(box{1}, [3]int{1, 2, 3}, func(i int) int { return (i) * 2 }, []int{0}))
}
