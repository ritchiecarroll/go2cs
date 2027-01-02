// Guards what the body of a lowered range-over-func loop reads and writes once it is a lambda: the body of
// `for v := range seq` converts to seq's yield function, so every variable of the enclosing function it touches is a
// capture. The row writes a loop variable, a pointer parameter and a struct parameter, a variable whose address
// escapes, the receiver of a method value, results of a generic function, variables shared with closures made in the
// body, and locals of a function literal; it assigns the yielded values to an index and a field
// (`for a[0], p.b = range seq`), and it panics out of a body into a deferred recover.
//
// Three loops stay on a coroutine and must still run as Go does: one with a defer in its body, one whose body uses a
// channel and one whose body sleeps. A loop that leaves through a label of an enclosing range-over-func loop is
// lowered as the others are (labeledNest; RangeFuncLoweredJumps holds the other jump shapes).
package main

import (
	"errors"
	"fmt"
	"iter"
	"sync"
	"time"
)

type box struct {
	n    int
	seen []int
	seq  iter.Seq[int]
}

type pair struct {
	a, b int
}

func count(n int) iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
	return walk
}

func (b *box) all() iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int) bool) {
		for _, v := range b.seen {
			if !yield(v) {
				return
			}
		}
	}
	return walk
}

func (b box) each(yield func(int) bool) {
	for _, v := range b.seen {
		if !yield(v) {
			return
		}
	}
}

func items[T any](s []T) iter.Seq2[int, T] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int, T) bool) {
		for i, v := range s {
			if !yield(i, v) {
				return
			}
		}
	}
	return walk
}

func loopVarWrite() []int {
	var out []int
	for _, s := range [][]int{{1}, {2, 3}} {
		for v := range count(2) {
			s = append(s, v)
		}
		out = append(out, len(s))
	}
	for _, p := range []pair{{1, 2}, {3, 4}} {
		for v := range count(3) {
			p.a += v
		}
		out = append(out, p.a)
	}
	for i := 0; i < 3; i++ {
		for v := range count(2) {
			i += v
		}
		out = append(out, i)
	}
	return out
}

func pointerParam(p *pair, q pair) int {
	for v := range count(4) {
		p.a += v
		q.b += v
	}
	return p.a + q.b
}

func escaping() int {
	x := 1
	px := &x
	arr := [3]int{1, 2, 3}
	st := pair{1, 2}
	m := map[int]int{}
	for v := range count(4) {
		x += v
		arr[v%3] += v
		st.b += v
		m[v] = v * v
	}
	*px += 100
	return x + arr[0] + arr[1] + arr[2] + st.b + len(m) + m[3]
}

func methodValue(b *box) (int, int, int) {
	t1, t2, t3 := 0, 0, 0
	for v := range b.all() {
		t1 += v
	}
	for v := range b.each {
		t2 += v
	}
	for v := range b.seq {
		t3 += v
	}
	return t1, t2, t3
}

func generic[T any](s []T, stop int) (last T, n int) {
	for i, v := range items(s) {
		if i == stop {
			return
		}
		last = v
		n++
	}
	return
}

func closuresInBody() int {
	var fs []func() int
	total := 0
	for i := range count(3) {
		for j := range count(2) {
			fs = append(fs, func() int { return i*10 + j })
		}
	}
	for _, f := range fs {
		total += f()
	}
	return total
}

func inLiteral() (int, error) {
	f := func(limit int) (int, error) {
		sum := 0
		for v := range count(10) {
			if v == limit {
				return sum, errors.New("limit")
			}
			sum += v
		}
		return sum, nil
	}
	a, err := f(4)
	b, _ := f(99)
	return a + b, err
}

func switchInBody(n int) string {
	out := ""
	for v := range count(n) {
		switch {
		case v == 1:
			continue
		case v == 3:
			break
		case v == 5:
			return out + "!"
		default:
			out += fmt.Sprint(v)
		}
		out += "."
	}
	return out
}

func complexAssign() ([]int, pair) {
	a := make([]int, 2)
	var p pair
	i := 0
	for a[i], p.b = range items([]int{7, 8, 9}) {
		p.a++
	}
	return a, p
}

func labeledNest() int {
	total := 0
outer:
	for i := range count(4) {
		for j := range count(4) {
			if j == 2 {
				continue outer
			}
			if i == 3 {
				break outer
			}
			total += i*10 + j
		}
	}
	return total
}

func keptDefer() (out []int) {
	for v := range count(3) {
		defer func() { out = append(out, v) }()
	}
	return
}

func keptPark() int {
	ch := make(chan int, 1)
	total := 0
	for v := range count(3) {
		ch <- v
		total += <-ch
	}
	var wg sync.WaitGroup
	for v := range count(2) {
		wg.Add(1)
		go func() { defer wg.Done(); total += v * 0 }()
		time.Sleep(time.Millisecond)
	}
	wg.Wait()
	return total
}

func goInBody() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	for v := range count(5) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			total += v
			mu.Unlock()
		}()
	}
	wg.Wait()
	return total
}

func panics() (r any) {
	defer func() { r = recover() }()
	for v := range count(5) {
		if v == 2 {
			panic(fmt.Sprint("boom ", v))
		}
	}
	return nil
}

func empty() int {
	n := 0
	for range count(0) {
		n++
	}
	for range count(3) {
	}
	return n
}

func main() {
	fmt.Println(loopVarWrite())
	p := &pair{1, 2}
	fmt.Println(pointerParam(p, pair{5, 6}), *p)
	fmt.Println(escaping())
	b := &box{seen: []int{1, 2, 3}, seq: count(4)}
	fmt.Println(methodValue(b))
	fmt.Println(generic([]string{"a", "b", "c"}, 2))
	fmt.Println(generic([]float64{1.5}, 9))
	fmt.Println(closuresInBody())
	fmt.Println(inLiteral())
	fmt.Println(switchInBody(4), switchInBody(9))
	fmt.Println(complexAssign())
	fmt.Println(labeledNest())
	fmt.Println(keptDefer())
	fmt.Println(keptPark())
	fmt.Println(goInBody())
	fmt.Println(panics())
	fmt.Println(empty())
	keptPanics()
}
