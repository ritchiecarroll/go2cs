package main

import (
	"fmt"
	"sort"
	"sync"
)

func ParMap[T, R any](xs []T, f func(T) R) []R {
	out := make([]R, len(xs))
	var wg sync.WaitGroup
	for i, x := range xs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = f(x)
		}()
	}
	wg.Wait()
	return out
}

func Merge[T any](a, b <-chan T) []T {
	var r []T
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			r = append(r, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			r = append(r, v)
		}
	}
	return r
}

func gen[T any](vs ...T) <-chan T {
	c := make(chan T)
	go func() {
		for _, v := range vs {
			c <- v
		}
		close(c)
	}()
	return c
}

func main() {
	fmt.Println(ParMap([]int{1, 2, 3, 4}, func(i int) string { return fmt.Sprint(i * i) }))
	m := Merge(gen(1, 3, 5), gen(2, 4))
	sort.Ints(m)
	fmt.Println(m)
}
