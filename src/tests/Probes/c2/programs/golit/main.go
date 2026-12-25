package main

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"sync"
)

func run(n int) (out []string) {
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	add := func(s string) { mu.Lock(); defer mu.Unlock(); out = append(out, s) }
	pr, pw := io.Pipe()
	wg.Add(1)
	go func() (retErr error) {
		defer wg.Done()
		defer func() {
			if retErr != nil {
				add(retErr.Error())
			}
		}()
		b, err := io.ReadAll(pr)
		if err != nil {
			pr.CloseWithError(err)
			return err
		}
		if n > 1 {
			return fmt.Errorf("n %d %s", n, b)
		}
		return nil
	}()
	pw.Write([]byte("x"))
	pw.Close()
	wg.Wait()

	wg.Add(5)
	go func() error { defer wg.Done(); add("a"); return errors.New("e") }()
	wait(&wg, 4)
	go func(k int) (int, error) { defer wg.Done(); add(fmt.Sprint(k)); return k, nil }(n)
	wait(&wg, 3)
	go func() int { defer wg.Done(); add("i"); return 1 }()
	wait(&wg, 2)
	go func(a, b string) string {
		add(a + b)
		wg.Done()
		return a
	}("p", "q")
	wait(&wg, 1)
	go func(v ...int) int { defer wg.Done(); add(fmt.Sprint(v)); return len(v) }(1, 2)
	wg.Wait()
	done := make(chan struct{})
	go func() (err error) {
		defer close(done)
		if n > 2 {
			err = errors.New("late")
			return
		}
		add("end")
		return nil
	}()
	<-done
	defer func() error { add("deferred"); return nil }()
	return out
}

var gate = make(chan int, 1)

func wait(wg *sync.WaitGroup, n int) {}

func main() {
	for n := 1; n < 4; n++ {
		out := run(n) // the goroutines of the first group end in any order
		sort.Strings(out)
		fmt.Println(out)
	}
}
