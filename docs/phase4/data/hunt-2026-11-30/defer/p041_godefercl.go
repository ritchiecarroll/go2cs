package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var got []int
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			got = append(got, i)
		}()
	}
	wg.Wait()
	sort.Ints(got)
	fmt.Println(got)
	results := make([]int, 4)
	for i, v := range []int{10, 20, 30, 40} {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = v * 2
		}(i)
	}
	wg.Wait()
	fmt.Println(results)
	var order []string
	func() {
		for _, s := range []string{"a", "b", "c"} {
			defer func() { order = append(order, s) }()
		}
	}()
	fmt.Println(order)
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range 3 {
			ch <- i
		}
	}()
	sum := 0
	for v := range ch {
		sum += v
	}
	fmt.Println(sum)
	var once sync.Once
	for range 3 {
		once.Do(func() { fmt.Println("once") })
	}
}
