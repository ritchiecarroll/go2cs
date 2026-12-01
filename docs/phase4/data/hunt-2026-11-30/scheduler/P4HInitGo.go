package main

import (
	"fmt"
	"sync"
	"time"
)

var ready = make(chan string, 4)

var started = launch("var-init")

var once sync.Once

func launch(tag string) bool {
	go func() { ready <- tag }()
	return true
}

func init() {
	go func() {
		time.Sleep(time.Millisecond)
		ready <- "init-goroutine"
	}()
	done := make(chan bool)
	go func() { done <- true }()
	<-done // blocking in init on a goroutine
	once.Do(func() { ready <- "init-once" })
}

func main() {
	got := map[string]bool{}
	for i := 0; i < 3; i++ {
		got[<-ready] = true
	}
	fmt.Println(started, got["var-init"], got["init-goroutine"], got["init-once"])
}
