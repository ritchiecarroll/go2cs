// Review probe 4: the result reached through a local pointer, a local slice, a goroutine argument, a helper.
package main

import "fmt"

var held []func() string

func hold(f func() string) { held = append(held, f) }

func show(name string, got ...any) {
	line := name + ": " + fmt.Sprint(got...) + " |"
	for _, f := range held {
		line += " " + f()
	}
	held = nil
	fmt.Println(line)
}

type pt struct{ x, y int }

var kept *int

func d01() (n int) {
	p := &n
	hold(func() string { return fmt.Sprint(*p) })
	return 1
}

func d02() (n int) {
	p := &n
	kept = p
	return 2
}

func d03(done chan bool, res chan int) (n int) {
	go func(p *int) { <-done; res <- *p }(&n)
	return 3
}

func d04() (arr [3]int) {
	s := arr[:]
	hold(func() string { return fmt.Sprint(s) })
	return [3]int{4, 5, 6}
}

func d05() (n int) {
	help := func() { hold(func() string { return fmt.Sprint(n) }) }
	help()
	return 5
}

func d06(done chan bool, res chan int) (n int) {
	help := func() { go func() { <-done; res <- n }() }
	help()
	return 6
}

func d07() (p pt) {
	q := &p.y
	hold(func() string { return fmt.Sprint(*q) })
	return pt{7, 8}
}

type node struct {
	get func() int
	ptr *int
}

func d08() (n int, nd *node) {
	return 8, &node{get: func() int { return n }, ptr: &n}
}

func d09() (n int) {
	var rd func() int
	rd = func() int { return n }
	hold(func() string { return fmt.Sprint(rd()) })
	return 9
}

func d10() (n int, m int) {
	fs := []func() int{func() int { return n }, func() int { return m }}
	hold(func() string { return fmt.Sprint(fs[0](), fs[1]()) })
	return 10, 11
}

func main() {
	show("01", d01())
	show("02", d02(), *kept)
	done, res := make(chan bool), make(chan int)
	v := d03(done, res)
	close(done)
	show("03", v, <-res)
	show("04", d04())
	show("05", d05())
	done = make(chan bool)
	v = d06(done, res)
	close(done)
	show("06", v, <-res)
	show("07", d07())
	n8, nd := d08()
	show("08", n8, nd.get(), *nd.ptr)
	show("09", d09())
	show("10", fmt.Sprint(d10()))
}
