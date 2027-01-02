// Each range or for-clause variable below is written after a closure captured it, in the same iteration. The file is go1.26,
// so every iteration has its own variable: each closure sees its own iteration's variable, with the write.
package main

import (
	"fmt"
	"slices"
	"sync"
)

type T struct{ n int }

type Counter struct{ n int }

func (c *Counter) inc() { c.n++ }

func structWrite() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	fmt.Println("struct written after capture:", fs[0](), fs[1]())
}

func sliceAppend() {
	var fs []func() int
	for _, s := range [][]int{{1}, {2}} {
		fs = append(fs, func() int { return len(s) })
		s = append(s, 9)
	}
	fmt.Println("slice appended after capture:", fs[0](), fs[1]())
}

func mapReassign() {
	var fs []func() int
	for _, m := range []map[string]int{{"a": 1}, {"a": 2}} {
		fs = append(fs, func() int { return m["a"] })
		m = map[string]int{"a": m["a"] + 100}
	}
	fmt.Println("map reassigned after capture:", fs[0](), fs[1]())
}

func pointerReassign() {
	var fs []func() int
	for _, p := range []*T{{1}, {2}} {
		fs = append(fs, func() int { return p.n })
		p = &T{p.n + 20}
	}
	fmt.Println("pointer reassigned after capture:", fs[0](), fs[1]())
}

func interfaceReassign() {
	var fs []func() any
	for _, x := range []any{1, "b"} {
		fs = append(fs, func() any { return x })
		x = fmt.Sprint(x, "!")
	}
	fmt.Println("interface reassigned after capture:", fs[0](), fs[1]())
}

func methodAfter() {
	var fs []func() int
	for _, c := range []Counter{{1}, {5}} {
		fs = append(fs, func() int { return c.n })
		c.inc()
	}
	fmt.Println("pointer method after capture:", fs[0](), fs[1]())
}

func addressStored() {
	var fs []func() int
	var ps []*T
	for _, t := range []T{{1}, {2}} {
		ps = append(ps, &t)
		fs = append(fs, func() int { return t.n })
	}
	ps[0].n = 9
	*ps[1] = T{8}
	fmt.Println("address stored, written through:", fs[0](), fs[1]())
}

func keyWrite() {
	var fs []func() string
	for k := range []T{{1}, {2}} {
		fs = append(fs, func() string { return fmt.Sprint(k) })
		k *= 10
	}
	fmt.Println("index written after capture:", fs[0](), fs[1]())
}

func deferred() {
	for _, t := range []T{{1}, {2}} {
		defer func() { fmt.Print(t.n, " ") }()
		t.n += 100
	}
	fmt.Print("deferred closures: ")
}

func goroutine() {
	out := make([]int, 2)
	for i, t := range []T{{1}, {2}} {
		var wg sync.WaitGroup
		start := make(chan struct{})
		wg.Add(1)
		go func() {
			<-start
			out[i] = t.n
			wg.Done()
		}()
		t.n += 30
		close(start)
		wg.Wait()
	}
	fmt.Println("goroutine:", out[0], out[1])
}

func closureWrites() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		bump := func() { t.n += 5 }
		fs = append(fs, func() int { return t.n })
		bump()
	}
	fmt.Println("another closure writes:", fs[0](), fs[1]())
}

func rangeFunc() {
	var fs []func() int
	// Named, so the loop stays a lowered loop, which this row tests.
	items := slices.All([]T{{1}, {2}})
	for _, t := range items {
		fs = append(fs, func() int { return t.n })
		t.n += 40
	}
	fmt.Println("range over func:", fs[0](), fs[1]())
}

func channel() {
	ch := make(chan T, 2)
	ch <- T{1}
	ch <- T{2}
	close(ch)
	var fs []func() int
	for t := range ch {
		fs = append(fs, func() int { return t.n })
		t.n += 50
	}
	fmt.Println("range over channel:", fs[0](), fs[1]())
}

// A for-clause variable is per iteration too: the next iteration starts from this one's final value.
func clauseWrite() {
	var fs []func() int
	for t := (T{0}); t.n < 30; t.n++ {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	fmt.Println("for clause written after capture:", fs[0](), fs[1](), fs[2]())
}

func clauseSlice() {
	var fs []func() int
	for s := []int{1}; len(s) < 4; s = append(s, 0) {
		fs = append(fs, func() int { return len(s) })
		s = append(s, 7)
	}
	fmt.Println("for clause slice appended after capture:", fs[0](), fs[1]())
}

// Near misses: the closure is created after the write, or nothing writes; each closure keeps its own copy.
func writeBefore() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		t.n += 10
		fs = append(fs, func() int { return t.n })
	}
	fmt.Println("written before capture:", fs[0](), fs[1]())
}

func readOnly() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
	}
	fmt.Println("read only:", fs[0](), fs[1]())
}

// The loops below sit inside a func literal. The literal declares the loop variable, so it does not capture it: the
// closures inside the loop body do, exactly as in a function body.
func inLiteral() {
	var fs []func() int
	func() {
		for _, t := range []T{{1}, {2}} {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	fmt.Println("in a literal:", fs[0](), fs[1]())
}

func inGoroutine() {
	var fs []func() int
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, t := range []T{{1}, {2}} {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
	}()
	wg.Wait()
	fmt.Println("in a goroutine:", fs[0](), fs[1]())
}

func inLiteralClosureWrites() {
	var fs []func() int
	func() {
		for _, t := range []T{{1}, {2}} {
			add := func() { t.n += 10 }
			add()
			fs = append(fs, func() int { return t.n })
		}
	}()
	fmt.Println("in a literal, another closure writes:", fs[0](), fs[1]())
}

func inLiteralDeferred() {
	func() {
		for _, t := range []T{{1}, {2}} {
			defer func() { fmt.Print(t.n, " ") }()
			t.n += 10
		}
		fmt.Print("in a literal, deferred closures: ")
	}()
	fmt.Println()
}

// Controls in a literal: two three-clause loops over a struct (one with two clause variables, one whose condition and
// post read the variable), a write before the capture, and a variable that is not a loop variable, written after the
// capture.
func inLiteralControls() {
	var fs []func() int
	var gs []func() int
	var h func() int
	func() {
		for i, t := 0, (T{1}); i < 2; i++ {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
		for t := (T{0}); t.n < 30; t.n++ {
			fs = append(fs, func() int { return t.n })
			t.n += 10
		}
		for _, t := range []T{{1}, {2}} {
			t.n += 10
			gs = append(gs, func() int { return t.n })
		}
		x := T{1}
		h = func() int { return x.n }
		x.n = 5
	}()
	fmt.Println("in a literal, controls:", fs[0](), fs[1](), fs[2](), fs[3](), fs[4](), gs[0](), gs[1](), h())
}

// A for-clause struct variable changed through a pointer method, or through a field while the post is such a call,
// carries the change into the next pass: the closure keeps its own iteration's variable.
func (c Counter) get() int { return c.n }

func clauseMethodWrite() {
	var fs []func() int
	for c := (Counter{0}); c.n < 3; {
		fs = append(fs, func() int { return c.n })
		c.inc()
	}
	fmt.Println("for clause written by a method:", len(fs), fs[0](), fs[1](), fs[2]())
}

func clauseMethodPost() {
	var fs []func() int
	for c := (Counter{0}); c.get() < 30; c.inc() {
		fs = append(fs, func() int { return c.n })
		c.n += 10
	}
	fmt.Println("for clause field write, method post:", len(fs), fs[0](), fs[1](), fs[2]())
}

func clauseMethodDefer() {
	func() {
		for c := (Counter{0}); c.n < 2; {
			defer func() { fmt.Print(c.n, " ") }()
			c.inc()
		}
		fmt.Print("for clause written by a method, deferred: ")
	}()
	fmt.Println()
}

// The method's receiver can sit deeper in the variable: two value fields, or parentheses.
type counterPair struct{ in Counter }

type nested struct {
	mid counterPair
}

func clauseDeepMethod() {
	var fs []func() int
	for t := (nested{}); t.mid.in.n < 3; {
		fs = append(fs, func() int { return t.mid.in.n })
		t.mid.in.inc()
		(t.mid).in.inc()
	}
	fmt.Println("for clause written by a deep method:", len(fs), fs[0](), fs[1]())
}

func clauseParenMethod() {
	var fs []func() int
	for c := (Counter{0}); c.n < 2; {
		fs = append(fs, func() int { return c.n })
		(c).inc()
	}
	fmt.Println("for clause written through parentheses:", len(fs), fs[0](), fs[1]())
}

func main() {
	structWrite()
	sliceAppend()
	mapReassign()
	pointerReassign()
	interfaceReassign()
	methodAfter()
	addressStored()
	keyWrite()
	deferred()
	fmt.Println()
	goroutine()
	closureWrites()
	rangeFunc()
	channel()
	clauseWrite()
	clauseSlice()
	writeBefore()
	readOnly()
	inLiteral()
	inGoroutine()
	inLiteralClosureWrites()
	inLiteralDeferred()
	inLiteralControls()
	clauseMethodWrite()
	clauseMethodPost()
	clauseMethodDefer()
	clauseDeepMethod()
	clauseParenMethod()
}
