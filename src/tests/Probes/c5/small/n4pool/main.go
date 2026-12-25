package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Job struct {
	ID   int
	Data string
}
type Result struct {
	Job Job
	Out string
	Err error
}

func worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-jobs:
			if !ok {
				return
			}
			r := Result{Job: j, Out: strings.ToUpper(j.Data)}
			if j.ID%4 == 0 {
				r.Err = fmt.Errorf("job %d failed", j.ID)
			}
			results <- r
		}
	}
}

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs ...T) (s T) {
	for _, x := range xs {
		s += x
	}
	return
}
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	var out S
	for _, e := range s {
		if keep(e) {
			out = append(out, e)
		}
	}
	return out
}
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	for _, x := range xs {
		init = f(init, x)
	}
	return init
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

type Pair[K cmp.Ordered, V any] struct {
	Key K
	Val V
}

func SortedPairs[M ~map[K]V, K cmp.Ordered, V any](m M) []Pair[K, V] {
	out := make([]Pair[K, V], 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, Pair[K, V]{k, m[k]})
	}
	return out
}

type Node[T cmp.Ordered] struct {
	Val         T
	Left, Right *Node[T]
}

func (n *Node[T]) Insert(v T) *Node[T] {
	if n == nil {
		return &Node[T]{Val: v}
	}
	if v < n.Val {
		n.Left = n.Left.Insert(v)
	} else {
		n.Right = n.Right.Insert(v)
	}
	return n
}
func (n *Node[T]) All(yield func(T) bool) bool {
	return n == nil || n.Left.All(yield) && yield(n.Val) && n.Right.All(yield)
}

type Money int64
type Cache[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func (c *Cache[K, V]) GetOr(k K, make_ func() V) V {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.data[k]; ok {
		return v
	}
	if c.data == nil {
		c.data = map[K]V{}
	}
	c.data[k] = make_()
	return c.data[k]
}

type ctxKey string

func main() {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), ctxKey("u"), "ann"))
	jobs, results := make(chan Job), make(chan Result, 4)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, &wg)
	}
	go func() {
		for i := range 9 {
			jobs <- Job{i, fmt.Sprintf("item%d", i)}
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()
	var all []Result
	for r := range results {
		all = append(all, r)
	}
	cancel()
	slices.SortFunc(all, func(a, b Result) int { return cmp.Compare(a.Job.ID, b.Job.ID) })
	for _, r := range all {
		fmt.Println(r.Job.ID, r.Out, r.Err)
	}
	fmt.Println(ctx.Err(), ctx.Value(ctxKey("u")), context.Cause(ctx))
	tctx, c2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer c2()
	select {
	case <-tctx.Done():
		fmt.Println(tctx.Err(), errors.Is(tctx.Err(), context.DeadlineExceeded))
	case <-time.After(5 * time.Second):
		fmt.Println("late")
	}
	var n atomic.Int64
	var mu sync.Mutex
	counts := map[string]int{}
	var once sync.Once
	var w2 sync.WaitGroup
	for i := 0; i < 50; i++ {
		w2.Add(1)
		go func() {
			defer w2.Done()
			once.Do(func() { fmt.Println("once") })
			n.Add(int64(i))
			mu.Lock()
			counts[[]string{"even", "odd"}[i%2]]++
			mu.Unlock()
		}()
	}
	w2.Wait()
	fmt.Println(n.Load(), counts)
	tests := []struct {
		name string
		in   []int
		want int
	}{{"empty", nil, 0}, {"one", []int{5}, 5}, {"many", []int{1, 2, 3}, 6}, {name: "wrong", in: []int{1}, want: 2}}
	for _, tt := range tests {
		if got := Sum(tt.in...); got != tt.want {
			fmt.Printf("%s: Sum(%v) = %d, want %d\n", tt.name, tt.in, got, tt.want)
		}
	}
	fmt.Println(Sum(1.5, 2.5), Sum(Money(5), 7), Sum[float64](), Map([]int{1, 2, 3}, func(i int) string { return strings.Repeat("*", i) }))
	evens := Filter([]int{1, 2, 3, 4}, func(i int) bool { return i%2 == 0 })
	fmt.Println(evens, Reduce(evens, "", func(a string, i int) string { return a + fmt.Sprint(i) }))
	var st Stack[Pair[string, int]]
	st.Push(Pair[string, int]{"a", 1})
	st.Push(Pair[string, int]{Key: "b"})
	v, ok := st.Pop()
	fmt.Printf("%v %+v %T %v\n", v, v, v, ok)
	st.Pop()
	fmt.Println(st.Pop())
	fmt.Println(SortedPairs(map[string]Money{"z": 1, "b": 2}))
	var root *Node[string]
	for _, s := range strings.Fields("the quick brown fox jumps") {
		root = root.Insert(s)
	}
	root.All(func(s string) bool { fmt.Print(s, " "); return s != "quick" })
	fmt.Println()
	var c Cache[string, []int]
	fmt.Println(c.GetOr("k", func() []int { return []int{1} }), c.GetOr("k", func() []int { return nil }), max(3, 1, 2), min(2.5, 1))
	idx, found := slices.BinarySearch([]string{"a", "c"}, "b")
	fmt.Println(idx, found, slices.Contains(evens, 4) == true)
	tick := time.NewTicker(2 * time.Millisecond)
	for i := 0; i < 3; i++ {
		<-tick.C
	}
	tick.Stop()
	defer fmt.Println("not printed")
	os.Exit(3)
}
