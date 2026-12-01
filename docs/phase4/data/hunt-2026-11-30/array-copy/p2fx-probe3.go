package main

import (
	"fmt"
	"os"
)

type Counter struct {
	hits [2]int
}

func (c *Counter) String() string { c.hits[0]++; return "counter" }

func gen[T ~[2]int](t T) any {
	x := any(t)
	t[0] = 9
	return x
}

type St struct{ a [2]int }

// sig writes to standard output and then reports that the spawned call has finished.
type sig struct{ done chan bool }

func (s sig) Write(p []byte) (int, error) {
	n, err := os.Stdout.Write(p)
	s.done <- true
	return n, err
}

func main() {
	c := &Counter{}
	fmt.Println(c, c.hits)
	fmt.Fprintln(os.Stdout, c, c.hits)
	fmt.Printf("%s %v\n", c, c.hits)
	s := fmt.Sprint(c, c.hits)
	fmt.Println(s)

	b := [2]int{1, 2}
	done := make(chan bool)
	go fmt.Fprintln(sig{done}, "go", b)
	b[1] = 30
	<-done
	b[1] = 2
	fmt.Println(gen(b))
	st := St{b}
	sw := any(st)
	st.a[0] = 7
	switch v := sw.(type) {
	case St:
		fmt.Println(v)
	}
	if any(b) == any([2]int{1, 2}) {
		fmt.Println("eq")
	}
	const label = "x"
	fmt.Println(label, b, st, len(b), string(rune(65)), b[0], st.a, &st, []any{b})
}
