package tr

import (
	"fmt"
	"strings"
	"sync"
)

var (
	mu  sync.Mutex
	log []string
)

// T notes that name got v.
func T[V any](name string, v V) V {
	mu.Lock()
	defer mu.Unlock()
	log = append(log, name)
	return v
}

func Id[V any](v V) V { return v }

func Two(v int) (int, int) { return v, v + 1 }

func Err(v int) (int, error) { return v, nil }

func Go(f func() int) chan int {
	c := make(chan int)
	go func() { c <- f() }()
	return c
}

func Chan(v int) chan int {
	c := make(chan int, 1)
	c <- v
	return c
}

// Peek reads a value of Chan and puts it back.
func Peek(c chan int) int {
	v := <-c
	c <- v
	return v
}

// S is a struct with methods of both kinds.
type S struct {
	A int
	B []int
}

func (s S) Get() int { return s.A }

func (s *S) Ptr() int { return s.A + len(s.B) }

func (s S) String() string { return strings.Repeat("x", (s.A%7+7)%7) }

func Dump() {
	for i := 0; i < len(log); i += 12 {
		fmt.Println(strings.Join(log[i:min(i+12, len(log))], " "))
	}
}
