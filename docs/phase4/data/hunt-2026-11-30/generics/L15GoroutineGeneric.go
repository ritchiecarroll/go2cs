package main

import (
	"fmt"
	"sort"
	"sync"
)

func Worker[T any](wg *sync.WaitGroup, mu *sync.Mutex, out *[]T, v T) {
	defer wg.Done()
	mu.Lock()
	*out = append(*out, v)
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var out []int
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go Worker(&wg, &mu, &out, i*i)
	}
	wg.Wait()
	sort.Ints(out)
	fmt.Println(out)
}
