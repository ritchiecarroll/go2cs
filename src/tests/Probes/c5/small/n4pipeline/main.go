package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Result[T any] struct {
	Val T
	Err error
}

func Map[A, B any](ctx context.Context, in <-chan A, n int, f func(context.Context, A) (B, error)) <-chan Result[B] {
	out := make(chan Result[B])
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			for a := range in {
				b, err := f(ctx, a)
				select {
				case out <- Result[B]{b, err}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

func From[T any](xs ...T) <-chan T {
	c := make(chan T, len(xs))
	for _, x := range xs {
		c <- x
	}
	close(c)
	return c
}

type Ordered[K cmp.Ordered, V any] struct {
	m map[K]V
}

func (o *Ordered[K, V]) Set(k K, v V) {
	if o.m == nil {
		o.m = make(map[K]V)
	}
	o.m[k] = v
}

func (o *Ordered[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range slices.Sorted(maps.Keys(o.m)) {
			if !yield(k, o.m[k]) {
				return
			}
		}
	}
}

func Group[T any, K cmp.Ordered](xs iter.Seq[T], key func(T) K) *Ordered[K, []T] {
	var o Ordered[K, []T]
	for x := range xs {
		k := key(x)
		o.Set(k, append(o.m[k], x))
	}
	return &o
}

type retry struct {
	tries atomic.Int32
	limit int32
}

func (r *retry) do(f func() error) (n int32, err error) {
	defer func() { fmt.Println("tries", n, err) }()
	for {
		n = r.tries.Add(1)
		if err = f(); err == nil || n >= r.limit {
			return n, err
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var got []string
	var errs []error
	for r := range Map(ctx, From("one", "two", "three", "four", "five"), 3, func(_ context.Context, s string) (string, error) {
		if strings.HasPrefix(s, "f") {
			return "", fmt.Errorf("bad %s", s)
		}
		return strings.ToUpper(s), nil
	}) {
		if r.Err != nil {
			errs = append(errs, r.Err)
			continue
		}
		got = append(got, r.Val)
	}
	slices.Sort(got)
	slices.SortFunc(errs, func(a, b error) int { return cmp.Compare(a.Error(), b.Error()) })
	fmt.Println(got, errors.Join(errs...))
	for k, v := range Group(slices.Values(strings.Fields("the quick brown fox jumps over the lazy dog")), func(s string) int { return len(s) }).All() {
		if k > 4 {
			break
		}
		fmt.Println(k, v)
	}
	r := &retry{limit: 3}
	k := 0
	r.do(func() error {
		if k++; k < 3 {
			return errors.New("again")
		}
		return nil
	})
	(&retry{limit: 2}).do(func() error { return context.Canceled })
	next, stop := iter.Pull2(Group(slices.Values([]int{1, 2, 3, 4}), func(i int) string { return []string{"even", "odd"}[i%2] }).All())
	defer stop()
	a, b, ok := next()
	fmt.Println(a, b, ok)
	c2, cancel2 := context.WithCancelCause(ctx)
	cancel2(errors.New("why"))
	<-c2.Done()
	fmt.Println(c2.Err(), context.Cause(c2))
}
