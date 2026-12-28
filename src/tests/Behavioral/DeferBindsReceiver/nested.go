package main

import "fmt"

// The calls inside the receiver of a defer or go statement run at the statement, on the variables themselves: next(lo.add(1))
// adds to lo and not to a copy of it.

type tally struct{ n int }

func (t *tally) add(x int) int { t.n += x; return t.n }
func (t tally) twice() int     { return 2 * t.n }

type chain struct {
	inner tally
	last  int
}

type row struct {
	at   tally
	list []chain
}

func (c *chain) next(x int) *chain { c.last = x; return c }
func (c *chain) done()             { fmt.Print("done ", c.last, "; ") }

func use(f func(int) int, x int) int { return f(x) }
func bump(a *[2]int) int             { a[0]++; return a[0] }

func nestedReceiverCalls() {
	c := &chain{}

	func() {
		var lo tally
		defer c.next(lo.add(1)).done()
		lo.n++
		fmt.Println("method", lo.n)
	}()
	func() {
		var lo tally
		defer c.next(lo.add(1)).inner.add(lo.add(1))
		lo.n++
		fmt.Println("receiver and argument", lo.n)
	}()
	func() {
		var lo tally
		defer c.next(use(lo.add, 3)).done()
		lo.n++
		fmt.Println("method value", lo.n)
	}()
	func() {
		var arr [2]int
		defer c.next(bump(&arr)).done()
		arr[0]++
		fmt.Println("address", arr)
	}()
	func() {
		lo := tally{n: 1}
		defer c.next(lo.add(1)).next(lo.add(1)).done()
		fmt.Println("twice", lo.n)
	}()
	func() {
		lo := tally{n: 1}
		defer c.next(lo.twice()).done()
		lo.n = 9
		fmt.Println("value method", lo.n)
	}()
	func() {
		lo := chain{}
		defer lo.next(lo.inner.add(4)).done()
		lo.inner.n++
		lo.last++
		fmt.Println("the receiver itself", lo.inner.n, lo.last)
	}()
	func() {
		var lo tally
		for i := 0; i < 2; i++ {
			defer c.next(lo.add(i + 1)).done()
		}
		fmt.Println("loop", lo.n)
	}()

	func() {
		w := row{list: make([]chain, 3)}
		defer w.list[w.at.add(1)].done()
		w.list[1].last = 7
		fmt.Println("index", w.at.n)
	}()
	func(lo tally) {
		defer c.next(lo.add(1)).done()
		fmt.Println("parameter", lo.n)
	}(tally{5})
	func() {
		var lo tally
		f := func() int { return lo.n }
		defer c.next(lo.add(1)).done()
		fmt.Println("captured", f())
	}()

	var lo tally
	ran := make(chan bool)
	go c.next(lo.add(1)).finish(ran)
	<-ran
	fmt.Println("go", lo.n)
}

func (c *chain) finish(ran chan bool) { c.done(); ran <- true }
