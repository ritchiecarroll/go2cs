package main

import (
	"fmt"
	"os"
	"sync"
)

type codeErr struct{ code int }

func (e *codeErr) Error() string { return fmt.Sprintf("code %d", e.code) }

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			r := recover()
			fmt.Println("inner recovered:", r)
			panic(&codeErr{42})
		}()
		var s []int
		_ = s[3]
	}()
	wg.Wait()
	fmt.Fprintln(os.Stderr, "unreached")
}
