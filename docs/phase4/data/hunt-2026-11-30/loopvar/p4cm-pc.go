package main

import "fmt"

type Counter struct{ v int64 }

func (c *Counter) Add(d int64) { c.v += d }
func (c *Counter) Load() int64 { return c.v }

type stats struct {
	hits Counter
	n    int
}

type server struct {
	st   stats
	hits Counter
}

// v1: a deferred closure reads through a two-field chain; the body calls a pointer method on it.
func v1() {
	var s server
	defer func() { fmt.Println("v1", s.st.hits.Load()) }()
	s.st.hits.Add(1)
}

// v2: a goroutine's closure calls the pointer method through a two-field chain; the function reads after.
func v2() {
	var s server
	done := make(chan bool)
	go func() {
		s.st.hits.Add(1)
		done <- true
	}()
	<-done
	fmt.Println("v2", s.st.hits.Load(), s.st.hits.v)
}

// v3: control, one field.
func v3() {
	var s server
	done := make(chan bool)
	go func() {
		s.hits.Add(1)
		done <- true
	}()
	<-done
	fmt.Println("v3", s.hits.Load())
}

// v4: control, a plain field write through two fields in a closure.
func v4() {
	var s server
	f := func() { s.st.n = 5 }
	f()
	fmt.Println("v4", s.st.n)
}

// v5: a closure calls the method through two fields; no goroutine.
func v5() {
	var s server
	bump := func() { s.st.hits.Add(2) }
	bump()
	bump()
	fmt.Println("v5", s.st.hits.Load())
}

// v6: the method is called after the closure is made, closure reads a plain field two levels down.
func v6() {
	var s server
	get := func() int64 { return s.st.hits.v }
	s.st.hits.Add(7)
	fmt.Println("v6", get())
}

func main() {
	v1()
	v2()
	v3()
	v4()
	v5()
	v6()
}
