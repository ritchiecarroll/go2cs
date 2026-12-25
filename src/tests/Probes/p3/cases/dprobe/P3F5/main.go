// An interface that is not nil but holds a nil pointer, map, slice or func: Go calls the method.
package main

import "fmt"

type closer interface {
	Close() error
	Reset()
}

type T struct{ id string }

func (t *T) Close() error {
	if t == nil {
		fmt.Println("  close nil T")
		return nil
	}
	fmt.Println("  close", t.id)
	return nil
}
func (t *T) Reset() {
	if t == nil {
		fmt.Println("  reset nil T")
		return
	}
	fmt.Println("  reset", t.id)
}

type M map[string]int

func (m M) Close() error { fmt.Println("  close M", len(m)); return nil }
func (m M) Reset()       { fmt.Println("  reset M", len(m)) }

type L []int

func (l L) Close() error { fmt.Println("  close L", len(l)); return nil }
func (l L) Reset()       { fmt.Println("  reset L", len(l)) }

type F func()

func (f F) Close() error { fmt.Println("  close F", f == nil); return nil }
func (f F) Reset()       { fmt.Println("  reset F", f == nil) }

type C chan int

func (c C) Close() error { fmt.Println("  close C", c == nil); return nil }
func (c C) Reset()       { fmt.Println("  reset C", c == nil) }

var done = make(chan bool)

type S struct{ id string }

func (s *S) Close() error { fmt.Println("  spawned close", s == nil); done <- true; return nil }
func (s *S) Reset()       { fmt.Println("  spawned reset", s == nil); done <- true }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked:", r)
		} else {
			fmt.Println(name, "returned")
		}
	}()
	f()
}

func each(name string, c closer) {
	run(name+" defer result", func() {
		fmt.Println("  nil:", c == nil)
		defer c.Close()
		fmt.Println("  committed")
	})
	run(name+" defer", func() {
		defer c.Reset()
		fmt.Println("  committed")
	})
	run(name+" method value", func() {
		f := c.Close
		fmt.Println("  bound")
		f()
	})
	run(name+" discarded", func() {
		_ = c.Close
		_ = c.Reset
		fmt.Println("  bound")
	})
}

func main() {
	var p *T
	var m M
	var l L
	var f F
	var ch C
	each("pointer", p)
	each("map", m)
	each("slice", l)
	each("func", f)
	each("chan", ch)

	var s *S
	var c closer = s
	run("go result", func() {
		go c.Close()
		fmt.Println("  spawned")
		<-done
	})
	run("go", func() {
		go c.Reset()
		fmt.Println("  spawned")
		<-done
	})
}
