// Package-variable initialization guard: an initializer that waits for goroutines building
// values of this package's own types.
//
// A table loaded in parallel at package initialization: each goroutine builds an entry, a
// struct type declared here, and sends it back; the initializer waits for all of them. Go
// runs this before init and main. The goroutines touch the package's types, so the
// converted program must not run the initializer while it holds a lock those goroutines
// need (the module initializer).
package main

import (
	"fmt"
	"sort"
	"sync"
)

type entry struct {
	key   string
	value int
}

var table = load([]string{"a", "bb", "ccc"})

func load(keys []string) map[string]int {
	var wg sync.WaitGroup
	results := make(chan entry, len(keys))
	for _, k := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- entry{key: k, value: len(k) * 10}
		}()
	}
	wg.Wait()
	close(results)
	m := map[string]int{}
	for e := range results {
		m[e.key] = e.value
	}
	fmt.Println("init var table", len(m))
	return m
}

func main() {
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, table[k])
	}
}
