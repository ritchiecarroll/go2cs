package main

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"time"

	"seqsheet/lib"
)

type row [3]int
type Shape interface{ All() iter.Seq[int] }
type sq struct{ n int }

func (s sq) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range s.n {
			if !yield(i * i) {
				return
			}
		}
	}
}

type emb struct {
	sq
	*lib.List[string]
}

func walk(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if n == 0 {
			return
		}
		t := 0
		for v := range walk(n - 1) {
			t += v
		}
		if !yield(n + t) {
			return
		}
	}
}
func first[T any](s iter.Seq[T]) (v T, ok bool) {
	for v := range s {
		return v, true
	}
	return
}
func sum(n int) (total int, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("sum: %v", e)
		}
	}()
	for x := range (sq{n}).All() {
		defer func() { total += x }()
		if x > 8 {
			panic("big " + strconv.Itoa(x))
		}
	}
	return total, nil
}
func timeout(d time.Duration) iter.Seq[time.Duration] {
	return func(yield func(time.Duration) bool) {
		for ; d > 0; d /= 2 {
			if !yield(d) {
				return
			}
		}
	}
}

func main() {
	p := fmt.Println
	var l lib.List[string]
	for _, s := range []string{"a", "b", "c"} {
		l.Push(s)
	}
	for s := range l.All() {
		if s == "b" {
			l.Push("late")
			continue
		}
		p(s)
	}
	for i, n := range l.Nodes() {
		n.Val += strconv.Itoa(i)
		if i == 1 {
			n.Next = nil
		}
	}
	p(slices.Collect(l.All()))
	m := lib.Matrix{{1, 2, 3}, {4, 5, 6}}
	for range 2 {
		for i, r := range m.Rows() {
			r[2] = 9
			p(i, r, row(r))
		}
	}
	for c := range m.Cells() {
		m[1][2] = 60
		fmt.Print(c, " ")
	}
	p(m)
	for k := range (lib.Set{"z": {}, "y": {}}).Sorted() {
		p(k)
	}
	for w := range lib.Windows("héllo", 3) {
		fmt.Printf("%q ", w)
	}
	buf := []byte("one\ntwo\n\nsix")
	for i, b := range lib.Lines(buf) {
		if len(b) > 0 {
			b[0] = 'X'
		}
		_ = append(b, '!')
		p(i, string(b))
	}
	p(string(buf))
	for e := range lib.Errs(io.EOF, nil, errors.New("x")) {
		p(e == nil, e == io.EOF, e)
	}
	for k, v := range lib.Pairs([]string{"a", "b"}, []error{io.EOF}) {
		p(k, v, v == nil)
	}
	for k, v := range lib.Pairs([]int{1, 2}, []*int{nil}) {
		p(k, v == nil)
	}
	for range lib.Empty() {
		p("never")
	}
	for v := range lib.Once(struct{ A, B int }{1, 2}) {
		v.A = 5
		p(v)
	}
	n := 0
	for u := range lib.Unsigned(250) {
		u++
		n += int(u)
	}
	p(n)
	var sh Shape = sq{3}
	for v := range sh.All() {
		p("iface", v)
	}
	e := emb{sq{2}, &l}
	for v := range e.sq.All() {
		p("emb", v)
	}
	for v := range walk(4) {
		p("walk", v)
	}
	p(first(l.All()))
	p(first(lib.Empty()))
	p(sum(3))
	p(sum(5))
	f := (*lib.Matrix).Cells
	for v := range f(&m) {
		p("expr", v)
		break
	}
	g := sq.All
	for v := range g(sq{2}) {
		p("expr2", v)
	}
	for d := range timeout(4) {
		p(d)
	}
	var wg sync.WaitGroup
	res := make([]int, 4)
	for i := range (sq{4}).All() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range (sq{i + 1}).All() {
				if i < 4 {
					res[i] += j + 1
				}
			}
		}()
	}
	wg.Wait()
	p(res)
	ch := make(chan int)
	go func() {
		for v := range (sq{5}).All() {
			ch <- v
		}
		close(ch)
	}()
	for v := range ch {
		fmt.Print(v, ",")
	}
	p()
	for v := range reflect.ValueOf(sq{3}.All()).Seq() {
		p("refl", v)
	}
	a, b := sq{2}.All(), sq{2}.All()
	p(reflect.ValueOf(a).IsNil(), a != nil, b != nil, fmt.Sprintf("%T", a), reflect.TypeOf(a) == reflect.TypeOf(b))
	mm := map[int]string{1: "a", 2: "b", 3: "c"}
	for k := range maps.Keys(mm) {
		delete(mm, k)
	}
	p(len(mm))
	maps.Insert(mm, maps.All(map[int]string{7: "q"}))
	p(mm, slices.Collect(maps.Values(mm)), slices.Sorted(sq{4}.All()))
	for c := range slices.Chunk([]int{1, 2, 3, 4, 5}, 2) {
		c = append(c, 99)
		fmt.Print(c, cap(c) >= 3, " ")
	}
	p()
	func() {
		defer func() { p(recover()) }()
		for range slices.Chunk([]int{1}, 0) {
		}
	}()
	func() {
		defer func() { p(recover()) }()
		var np *lib.List[int]
		for range np.All() {
		}
	}()
	next, stop := iter.Pull2(l.Nodes())
	i, nd, ok := next()
	p(i, nd.Val, ok)
	stop()
	i, nd, ok = next()
	p(i, nd, ok)
outer:
	for i := range (sq{4}).All() {
		for j := range (sq{4}).All() {
			switch {
			case j > i:
				continue outer
			case i == 4:
				break outer
			}
			p(i, j)
		}
	}
	var x int
	var arr [2]int
	for x = range (sq{3}).All() {
	}
	for arr[1] = range (sq{3}).All() {
	}
	p(x, arr)
}
