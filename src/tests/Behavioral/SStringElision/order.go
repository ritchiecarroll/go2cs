// The order in which a view and a write run, where the statements do not show it: a break or a continue with a return below
// it, a `:=` that stores in a variable that is there already, the close of a channel, the labels of a switch and the
// values of a select.
package main

import "fmt"

func (r *reader) change() []byte { r.buf[0] = 'X'; return []byte("zzz") }

func fig() *reader { return &reader{[]byte("fig")} }

func order() {
	yes := make(chan int, 1)
	yes <- 1
	fmt.Println("break", breakLoop(fig(), true, true), breakSwitch(fig(), 1, true), breakType(fig(), 1, true),
		breakSelect(fig(), yes, true), breakLabel(fig(), 1, true))
	fmt.Println("continue", continueLoop(fig(), true, true), continueLabel(fig(), true))
	fmt.Println(declareArray())
	fmt.Println(declareStruct())
	fmt.Println("close", closes(fig()))
	fmt.Println("labels", labelWrites(fig(), "no"), labelWritesInPlace(fig()), defaultFirst(fig(), 1))
	fmt.Println("select", selectValues(fig()))
}

func breakLoop(r *reader, c, d bool) bool {
	b := r.buf
	s := string(b)
	for i := 0; i < 3; i++ {
		if c {
			r.next()
			if d {
				break
			}
			return false
		}
	}
	return s == "fig"
}

func breakSwitch(r *reader, k int, c bool) bool {
	b := r.buf
	s := string(b)
	switch k {
	case 1:
		if c {
			r.next()
			break
		}
		return false
	default:
		return false
	}
	return s == "fig"
}

func breakType(r *reader, v any, d bool) bool {
	b := r.buf
	s := string(b)
	switch v.(type) {
	case int:
		r.next()
		if d {
			break
		}
		return false
	case string:
		return false
	}
	return s == "fig"
}

func breakSelect(r *reader, c chan int, d bool) bool {
	b := r.buf
	s := string(b)
	select {
	case <-c:
		r.next()
		if d {
			break
		}
		return false
	}
	return s == "fig"
}

func breakLabel(r *reader, k int, d bool) bool {
	b := r.buf
	s := string(b)
outer:
	for {
		switch k {
		case 1:
			r.next()
			if d {
				break outer
			}
			return false
		default:
			return false
		}
	}
	return s == "fig"
}

func continueLoop(r *reader, c, d bool) (n int) {
	b := r.buf
	s := string(b)
	for i := 0; i < 3; i++ {
		if s == "fig" {
			n++
		}
		if c {
			r.next()
			if d {
				continue
			}
			return -1
		}
	}
	return n
}

func continueLabel(r *reader, d bool) (n int) {
	b := r.buf
	s := string(b)
outer:
	for i := 0; i < 3; i++ {
		if s == "fig" {
			n++
		}
		for j := 0; j < 2; j++ {
			if i < 9 {
				r.next()
				if d {
					continue outer
				}
				return -1
			}
		}
	}
	return n
}

// a is there already, so := stores in it; n is new
func declareArray() (string, bool, string) {
	a := [3]byte{'f', 'i', 'g'}
	b := a[:]
	s := string(b)
	a, n := [3]byte{'x', 'y', 'z'}, 1
	return fmt.Sprint("array ", n), s == "fig", string(b)
}

func declareStruct() (string, bool, string) {
	h := struct{ in [3]byte }{[3]byte{'f', 'i', 'g'}}
	b := h.in[:]
	s := string(b)
	h, n := struct{ in [3]byte }{[3]byte{'x', 'y', 'z'}}, 2
	return fmt.Sprint("struct ", n), s == "fig", string(b)
}

// the close lets the goroutine write, and only then
func closes(r *reader) bool {
	b := r.buf
	ready, done := make(chan int), make(chan int, 1)
	go func() {
		<-ready
		r.buf[0] = 'X'
		done <- 1
	}()
	s := string(b)
	close(ready)
	for len(done) == 0 {
	}
	return s == "fig"
}

// the tag is compared with a second label after the first one wrote
func labelWrites(r *reader, t string) string {
	b := r.buf
	s := string(b)
	switch s {
	case t:
		return "t"
	case string(r.change()):
		return "changed"
	case "fig":
		return "fig"
	}
	return "none"
}

func labelWritesInPlace(r *reader) string {
	switch string(r.buf) {
	case string(r.change()):
		return "changed"
	case "fig":
		return "fig"
	}
	return "none"
}

// every label runs before the default clause, wherever that stands
func defaultFirst(r *reader, k int) bool {
	b := r.buf
	s := string(b)
	switch k {
	default:
		return s == "fig"
	case r.zero() + 7:
		return false
	}
}

// every value of a select is worked out before it waits
func selectValues(r *reader) bool {
	b := r.buf
	never, c := make(chan int), make(chan bool, 1)
	s := string(b)
	select {
	case never <- r.zero():
	case c <- s == "fig":
	}
	return <-c
}
