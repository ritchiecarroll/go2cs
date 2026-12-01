package main

import (
	"fmt"
	"sync"
)

func main() {
	defer func() { fmt.Println("recovered?", recover()) }()
	var mu sync.RWMutex
	mu.RLock()
	mu.RUnlock()
	fmt.Println("before")
	mu.RUnlock()
	fmt.Println("unreached")
}
