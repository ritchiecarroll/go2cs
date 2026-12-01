package main

import (
	"fmt"
	"sync"
)

type Stop func(error)

var wg sync.WaitGroup

func two() (int, func(error)) { return 4, nil }

func useNamed(n int, s Stop) {
	defer wg.Done()
	fmt.Println("named", n, s == nil)
}

func main() {
	wg.Add(1)
	go useNamed(two())
	wg.Wait()
}
