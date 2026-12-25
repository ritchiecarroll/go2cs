package main

import (
	"fmt"
	"sync"
)

func use(p *[]string) int { *p = append(*p, "u"); return len(*p) }
func loop(xs ...int) (out []func() int) {
	for i := range 3 {
		out = append(out, func() int { return len(xs)*10 + i })
		xs = append(xs, i)
	}
	return
}
func deferred(xs ...any) {
	defer func() { fmt.Println("deferred", xs) }()
	defer fmt.Println("args", xs)
	xs = append(xs, "x")
	xs, n := nil, len(xs)
	xs = append(xs, n)
}
func routine(xs ...int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); xs = append(xs, 1); xs[0]++ }()
	wg.Wait()
	xs[0] += 10
	fmt.Println(xs)
}
func gen[T any](xs ...T) (int, []T) {
	f := func() []T { xs = append(xs, xs[0]); return xs }
	xs, ys := f(), f()
	f()
	return len(xs), ys
}

type T struct{ n int }

func (t *T) m(pre string, xs ...*T) {
	f := func() int { return xs[0].n }
	xs, a := []*T{t}, f()
	xs[0].n++
	fmt.Println(pre, a, f(), t.n)
}
func nested(xs ...int) {
	func() {
		func(ys ...int) {
			g := func() { xs, ys = ys, xs }
			g()
			ys, k := append(ys, 7), len(xs)
			g()
			fmt.Println(xs, ys, k)
		}(append(xs, 8)...)
	}()
	fmt.Println(xs)
}
func slicep(xs ...[2]int) {
	f := func() int { return xs[0][0] }
	p := &xs[0]
	p[0] = 5
	xs, a := [][2]int{{8, 8}}, f()
	fmt.Println(xs, a, *p, f())
}
func ranged(xs ...int) {
	fs := []func(){}
	for i := range xs {
		fs = append(fs, func() { xs[i] *= 2 })
	}
	for _, f := range fs {
		f()
	}
	xs, xs2 := xs[:1], xs
	fmt.Println(xs, xs2)
	if true {
		xs := append(xs, 3)
		h := func() { xs = nil }
		h()
		fmt.Println(xs == nil)
	}
	fmt.Println(xs)
}
func spread(xs ...int) {
	f := func(v int) { xs[0] = v }
	xs, n := append([]int(nil), xs...), len(xs)
	f(100)
	fmt.Println(xs, n)
}

func main() {
	for _, f := range loop(1, 2) {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	deferred(1, "b", nil)
	routine(3)
	fmt.Println(gen("a", "b"))
	fmt.Println(gen(T{1}))
	(&T{5}).m("m", &T{2})
	nested(1, 2)
	slicep([2]int{1, 2})
	ranged(1, 2, 3)
	s := []int{1, 2}
	spread(s...)
	fmt.Println(s)
}
