package main

import (
	"errors"
	"fmt"
	"iter"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
)

type T struct {
	n    int
	next *T
}

func frames(skip int) string {
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(skip+1, pcs)])
	var out []string
	for {
		f, more := fr.Next()
		n := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if strings.HasPrefix(n, "main.") {
			n = fmt.Sprintf("%s:%d", n, f.Line)
		}
		out = append(out, n)
		if !more {
			break
		}
	}
	return strings.Join(out, " ")
}

func printed() string {
	var out []string
	ls := strings.Split(string(debug.Stack()), "\n")
	for i, l := range ls {
		if i == 0 || l == "" || strings.HasPrefix(l, "\t") {
			continue
		}
		if k := strings.LastIndex(l, "("); k > 0 {
			l = l[:k]
		}
		if strings.HasPrefix(l, "main.") && i+1 < len(ls) {
			p := ls[i+1]
			p = p[strings.LastIndex(p, ":"):]
			if k := strings.Index(p, " "); k > 0 {
				p = p[:k]
			}
			l += p
		}
		out = append(out, l)
	}
	return strings.Join(out, " ")
}

func show(what string, r any) {
	fmt.Println(what, r)
	fmt.Println("  C", frames(2))
	fmt.Println("  S", printed())
}

func (t *T) walk(d int) int {
	if d == 0 {
		a := []int{1}
		return a[t.n]
	}
	return t.walk(d - 1)
}
func (t T) val(m map[int]string) { m[t.n] = "x" }

func recur(d int) (r any) {
	defer func() {
		if r = recover(); r != nil && d < 2 {
			show(fmt.Sprint("recur ", d), r)
		}
		if d == 1 {
			panic(fmt.Sprint("again ", r))
		}
	}()
	if d == 3 {
		return (&T{n: 5}).walk(2)
	}
	return recur(d + 1)
}

func repanic() {
	defer func() { show("outer", recover()) }()
	defer func() {
		r := recover()
		show("inner", r)
		panic(r)
	}()
	T{}.val(nil)
}

func norecover() {
	defer func() { recover() }()
	defer func() { show("not recovered yet", "-") }()
	var x any = 1.5
	_ = x.(fmt.Stringer)
}

func deferPanics() {
	defer func() { show("second panic", recover()) }()
	defer func() {
		var s []int
		_ = s[3]
	}()
	panic("first")
}

func after() {
	func() {
		defer func() { recover() }()
		var c chan int
		close(c)
	}()
	show("after recovery", nil)
	defer func() { show("normal defer", recover()) }()
}

func generic[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

func inGeneric() {
	defer func() { show("generic", recover()) }()
	generic(nil, "k", 1)
}

func inSort() {
	defer func() {
		r := recover()
		fmt.Println("sort", r)
		fmt.Println("  S", strings.Contains(printed(), "main.inSort.func2"))
	}()
	sort.Slice([]int{3, 2, 1}, func(i, j int) bool { return []int{}[i] > j })
}

func inSlices() {
	defer func() {
		r := recover()
		fmt.Println("slices", r)
		fmt.Println("  C", strings.Contains(frames(1), "main.inSlices.func2"))
	}()
	slices.SortFunc([]int{3, 2, 1}, func(i, j int) int { return []int{}[i] - j })
}

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func inRange() {
	defer func() {
		r := recover()
		fmt.Println("range", r)
		fmt.Println("  S", strings.Contains(printed(), "main.inRange"))
	}()
	for i := range seq(3) {
		_ = []int{1}[i+1]
	}
}

func helper(r any) {
	if r != nil {
		show("helper", r)
	}
}

func viaHelper() {
	defer func() { helper(recover()) }()
	var e error = errors.New("e")
	_ = e.(interface{ Is(error) bool })
}

func method() {
	t := &T{}
	defer t.rec()
	t.next.n++
}

func (t *T) rec() { show("method", recover()) }

func send() {
	c := make(chan int, 1)
	defer func() { show("send", recover()) }()
	close(c)
	c <- 1
}

func safe(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v at %s", r, frames(2))
		}
	}()
	f()
	return nil
}

func main() {
	recurTop()
	repanic()
	norecover()
	deferPanics()
	after()
	inGeneric()
	inSort()
	inSlices()
	inRange()
	viaHelper()
	method()
	send()
	fmt.Println(safe(func() { _ = make([]int, (&T{n: -1}).n) }))
	fmt.Println(safe(func() { panic(errors.New("own")) }))
	var once sync.Once
	fmt.Println(safe(func() { once.Do(func() { _ = "abc"[(&T{n: 9}).n] }) }))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		repanic()
	}()
	wg.Wait()
	wg.Go(func() { method() })
	wg.Wait()
	fmt.Println(safe(func() {}))
}

func recurTop() {
	defer func() { show("top", recover()) }()
	recur(0)
}
