package main

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, "=>", recover()) }()
	f()
}

type Point struct{ x, y int }

func count(n int, log *[]string) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() { *log = append(*log, "cleanup") }()
		for i := 0; i < n; i++ {
			if !yield(i) {
				*log = append(*log, fmt.Sprint("stopped", i))
				return
			}
		}
		*log = append(*log, "exhausted")
	}
}

func pairs(ss ...string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, s := range ss {
			if !yield(i, s) {
				return
			}
		}
	}
}

func bad(yield func(int) bool) {
	yield(1)
	yield(2)
}
func swallow(yield func(int) bool) {
	defer func() { fmt.Println("iter recovered", recover()) }()
	yield(1)
}
func none(yield func() bool) {
	for yield() {
	}
}

func find(log *[]string) (r int, err error) {
	defer func() { r += 100 }()
	for i := range count(10, log) {
		defer func() { *log = append(*log, fmt.Sprint("d", i)) }()
		if i == 2 {
			return i, errors.New("found")
		}
	}
	return -1, nil
}

func nested(log *[]string) string {
outer:
	for i := range count(3, log) {
		for j := range count(3, log) {
			switch {
			case i == 0 && j == 1:
				continue outer
			case i == 1 && j == 0:
				continue
			case i == 1 && j == 1:
				break outer
			}
			*log = append(*log, fmt.Sprint(i, j))
		}
	}
	return "end"
}

func gotoIt(log *[]string) int {
	n := 0
again:
	for i := range count(3, log) {
		n++
		if i == 1 && n < 5 {
			goto again
		}
	}
	return n
}

func deep(log *[]string) int {
	for i := range count(3, log) {
		for j := range count(3, log) {
			for k := range count(3, log) {
				if i+j+k == 3 {
					return i*100 + j*10 + k
				}
			}
		}
	}
	return -1
}

type Tree[T any] struct {
	l, r *Tree[T]
	v    T
}

func (t *Tree[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) { t.push(yield) }
}
func (t *Tree[T]) push(yield func(T) bool) bool {
	return t == nil || t.l.push(yield) && yield(t.v) && t.r.push(yield)
}

func filter[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if f(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	x := []int{1, 2, 3}
	i := 0
	i, x[i] = 1, 2
	fmt.Println(i, x)
	try("spec1", func() { k := 3; x[1], x[k] = 4, 5 })
	fmt.Println(x)
	var p *Point
	try("spec2", func() { x[2], p.x = 6, 7 })
	fmt.Println(x)
	bal, tot := 100, 0
	var nm map[string]int
	try("nil map", func() { bal, nm["a"] = 50, 50 })
	try("late idx", func() { k := 7; tot, x[k] = 9, 9 })
	arr := [2]int{}
	try("arr", func() { k := 2; arr[0], arr[k] = 1, 1 })
	fmt.Println(bal, tot, arr)
	pt := &Point{}
	pt.x, pt.y = pt.y+1, pt.x+2
	fmt.Println(*pt)

	var log []string
	show := func(n string) { fmt.Println(n, strings.Join(log, ",")); log = nil }
	fmt.Println(find(&log))
	show("find")
	fmt.Println(nested(&log))
	show("nested")
	fmt.Println(gotoIt(&log))
	show("goto")
	fmt.Println(deep(&log))
	show("deep")
	try("bad", func() {
		for v := range bad {
			fmt.Println("v", v)
			break
		}
	})
	try("bad ok", func() {
		for v := range bad {
			fmt.Println("v", v)
		}
	})
	try("panic in body", func() {
		for v := range count(3, &log) {
			if v == 1 {
				panic("body")
			}
		}
	})
	show("panic")
	try("swallow", func() {
		for range swallow {
			panic("lost?")
		}
		fmt.Println("after swallow")
	})
	n := 0
	for range none {
		if n++; n == 4 {
			break
		}
	}
	fmt.Println(n)
	for i, s := range pairs("a", "b", "c") {
		if i == 1 {
			continue
		}
		fmt.Print(i, s, " ")
	}
	fmt.Println()
	var fs []func() int
	for v := range count(3, &log) {
		fs = append(fs, func() int { v *= 2; return v })
	}
	for _, f := range fs {
		fmt.Print(f(), f(), " ")
	}
	fmt.Println()
	log = nil
	next, stop := iter.Pull(count(3, &log))
	fmt.Println(next())
	fmt.Println(next())
	stop()
	fmt.Println(next())
	show("pull")
	n2, s2 := iter.Pull2(pairs("z"))
	fmt.Println(n2())
	fmt.Println(n2())
	s2()
	t := &Tree[int]{&Tree[int]{nil, nil, 1}, &Tree[int]{nil, nil, 5}, 3}
	fmt.Println(slices.Collect(t.All()), slices.Collect(filter(t.All(), func(i int) bool { return i > 1 })))
	for v := range t.All() {
		if v == 3 {
			break
		}
		fmt.Println("tree", v)
	}
	fmt.Println(slices.Sorted(maps.Keys(map[string]int{"b": 1, "a": 2})), slices.Collect(maps.Values(map[int]string{1: "o"})))
	for c := range slices.Chunk([]int{1, 2, 3, 4, 5}, 2) {
		fmt.Print(c, len(c), cap(c), " ")
	}
	fmt.Println()
	for s := range strings.SplitSeq("a,b,c", ",") {
		fmt.Print(s, ";")
	}
	for i, v := range slices.Backward([]string{"x", "y"}) {
		fmt.Print(i, v, ";")
	}
	fmt.Println()
	var e int
	for e = range count(5, &log) {
		if e == 3 {
			break
		}
	}
	fmt.Println(e)
	var nilseq iter.Seq[int]
	try("nil seq", func() {
		for range nilseq {
		}
	})
	func() {
		for i := range count(2, &log) {
			defer fmt.Println("deferred in loop", i)
		}
		fmt.Println("loop done")
	}()
	for i := range 3 {
		defer func() { fmt.Print("m", i, " ") }()
	}
	var u8 uint8 = 3
	for i := range u8 {
		fmt.Printf("%T%v ", i, i)
	}
	const c = 2
	for i := range c {
		fmt.Printf("%T%v ", i, i)
	}
	for i := range len(x) {
		i++
		fmt.Print(i, " ")
	}
	fmt.Println()
}
