// GotoLoopVariables guards the variables between a label and a goto back to it. Go makes them anew on every pass, so each
// function literal, defer, goroutine and method value keeps those of its own pass. C# makes the captured variables of a
// block once, and the goto does not enter the block again. A variable declared ahead of the label stays one variable.
package main

import (
	"errors"
	"fmt"
	"sync"
)

type cell struct{ n int }

func (c cell) get() int  { return c.n }
func (c *cell) inc() int { c.n++; return c.n }
func calls(fs []func() int) (out []int) {
	for _, f := range fs {
		out = append(out, f())
	}
	return
}

func simple() []int {
	var fs []func() int
	i := 0
again:
	x := i
	fs = append(fs, func() int { return x })
	i++
	if i < 3 {
		goto again
	}
	return calls(fs)
}

func onLabel() []int {
	var fs []func() int
	i := 0
again:
	fs = append(fs, func() int { return i })
next:
	x := i * 10
	fs = append(fs, func() int { x++; return x })
	i++
	if i == 1 {
		goto next
	}
	if i < 3 {
		goto again
	}
	x += 100
	return append(calls(fs), x)
}

func labelled() (out []int) {
	var fs []func() int
	i := 0
L:
	x, y := i, i+1
	var z = [2]int{x, y}
	p := &y
	fs = append(fs, func() int { *p += 10; z[0]++; return x*100 + y*10 + z[0] })
	if i++; i < 3 {
		goto L
	}
	fs = append(fs, func() int { return x + *p })
	return calls(append(fs, fs...))
}

func nestedLabels() []int {
	var fs []func() int
	i, j := 0, 0
A:
	x := i
	fs = append(fs, func() int { return x })
B:
	y := j
	fs = append(fs, func() int { x++; return x*10 + y })
	j++
	if j%3 != 0 {
		goto B
	}
	i++
	if i < 3 {
		goto A
	}
	return calls(fs)
}

// outer is assigned on each pass and captured: every literal sees the last value.
func outerShared() []int {
	var fs []func() int
	var p *cell
	outer, i := 0, 0
again:
	outer = i * 7
	p = &cell{i}
	x := i
	fs = append(fs, func() int { return outer*100 + p.n*10 + x })
	i++
	if i < 3 {
		goto again
	}
	return calls(fs)
}

func outerOnly() []int {
	var fs []func() int
	var p *cell
	i := 0
again:
	p = &cell{i}
	fs = append(fs, func() int { return p.n })
	i++
	if i < 3 {
		goto again
	}
	return calls(fs)
}

func forwardIn() []int {
	var fs []func() int
	i := 0
	if i == 0 {
		goto M
	}
L:
	i++
M:
	i += 2
	x := i
	fs = append(fs, func() int { return x })
	if i < 9 {
		goto L
	}
	if i > 100 {
		goto end
	}
	i = 50
end:
	return append(calls(fs), i, x)
}

func inner(n int) (out []int) {
	var fs []func() int
	for k := range n {
		i := 0
	again:
		x := k*10 + i
		fs = append(fs, func() int { return x })
		if i++; i < 2 {
			goto again
		}
		if k == 1 {
			continue
		}
		out = append(out, x)
	}
	switch n {
	case 2:
		i := 0
	retry:
		x := i
		fs = append(fs, func() int { return x })
		if i++; i < 2 {
			goto retry
		}
		if i == 9 {
			break
		}
		out = append(out, -1)
	}
	select {
	default:
		i := 0
	sel:
		x := i
		fs = append(fs, func() int { return x })
		if i++; i < 2 {
			goto sel
		}
	}
	return append(out, calls(fs)...)
}

func methodValue() []int {
	var fs []func() int
	i := 0
again:
	c := cell{i}
	fs = append(fs, c.get, c.inc)
	c.n += 5
	i++
	if i < 3 {
		goto again
	}
	return calls(append(fs, fs...))
}

type runner interface{ get() int }

func outerMethods() []int {
	var fs []func() int
	var c cell
	var r runner
	pc := &cell{}
	i := 0
again:
	c.n = i
	r = cell{i * 2}
	fs = append(fs, c.get, r.get, pc.get)
	g := c.get
	pc.n++
	if i == 1 {
		goto skip
	}
	fs = append(fs, c.get)
	fs = append(fs, pc.get)
skip:
	i++
	if i < 3 {
		goto again
	}
	return calls(append(fs, g))
}

func labelledMethod() []int {
	var fs []func() int
	c := cell{}
	i := 0
again:
	fs = append(fs, c.get)
	if h := c.get; i%2 == 0 {
		fs = append(fs, h)
	}
	c.n += 3
	if i++; i < 3 {
		goto again
	}
	return calls(fs)
}

func (c cell) show()   { fmt.Print("show ", c.n, "; ") }
func (c *cell) pshow() { fmt.Print("pshow ", c.n, "; ") }

func outerDefers() {
	var wg sync.WaitGroup
	var c cell
	p := &c
	i := 0
again:
	c.n = i
	defer c.show()
	p = &cell{i + 10}
	defer p.pshow()
	defer p.show()
	f := c.get
	defer func(n int) { fmt.Print("lit ", n, f(), c.n, "; ") }(i)
	wg.Add(1)
	go wg.Done()
	if i++; i < 3 {
		goto again
	}
	wg.Wait()
	c.n = 50
}

func inLoop() []int {
	var fs []func() int
	for i := 0; i < 2; i++ {
		k := 0
		var last int
	again:
		last = i*10 + k
		i := i
		fs = append(fs, func() int { return last*100 + i })
		if k++; k < 2 {
			goto again
		}
	}
	for i := 0; i < 6; i++ {
	redo:
		i++
		fs = append(fs, func() int { return i })
		if i%3 != 0 {
			goto redo
		}
	}
	return calls(fs)
}

func deferred() (err error) {
	i := 0
again:
	x := i
	c := cell{i}
	defer fmt.Print("args ", x, "; ")
	defer c.inc()
	defer func() { fmt.Print("defer ", x, c.n, "; "); err = errors.Join(err, fmt.Errorf("e%d", x)) }()
	i++
	if i < 3 {
		goto again
	}
	return nil
}

func routines() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	sum, i := 0, 0
spawn:
	n := i
	wg.Add(1)
	go func() {
		defer wg.Done()
		mu.Lock()
		sum = sum*1 + 1<<(4*n)
		mu.Unlock()
	}()
	i++
	if i < 5 {
		goto spawn
	}
	wg.Wait()
	return sum
}

func inLiteral() []int {
	var fs []func() int
	func() {
		i := 0
	again:
		s := []int{i}
		add := func() int { s = append(s, len(s)); return len(s)*10 + s[0] }
		fs = append(fs, add)
		i++
		if i < 3 {
			goto again
		}
		add()
	}()
	return calls(append(fs, fs[0]))
}

func loopLabel() []int {
	var fs []func() int
	i := 0
L:
	for k := 0; k < 3; k++ {
		if k == 1 {
			continue L
		}
		if i > 5 {
			break L
		}
		i++
	}
	x := i
	fs = append(fs, func() int { return x })
	if i < 6 {
		goto L
	}
	return calls(fs)
}

func uncaptured() int {
	i := 0
again:
	x := i
	i++
	if i < 3 {
		goto again
	}
	return x
}

func rangeFunc(seq func(func(int) bool)) []int {
	var fs []func() int
	i := 0
again:
	x := i
	for v := range seq {
		if v > 1 {
			break
		}
		fs = append(fs, func() int { return x*10 + v })
	}
	if i++; i < 2 {
		goto again
	}
	return calls(fs)
}

func gen[T any](vs []T) (out []T) {
	var fs []func() T
	i := 0
again:
	v := vs[i]
	fs = append(fs, func() T { return v })
	if i++; i < len(vs) {
		goto again
	}
	for _, f := range fs {
		out = append(out, f())
	}
	return
}

type worker struct {
	*cell
	mu *sync.Mutex
	wg *sync.WaitGroup
	o  *[]int
}

func (w worker) run(k int) { w.mu.Lock(); *w.o = append(*w.o, w.n*10+k); w.mu.Unlock(); w.wg.Done() }

// goMethods starts a goroutine on a method whose receiver changes on every pass.
func goMethods() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var out []int
	w := worker{&cell{}, &mu, &wg, &out}
	i := 0
again:
	w.cell = &cell{n: i}
	wg.Add(1)
	go w.run(i)
	if i++; i < 6 {
		goto again
	}
	wg.Wait()
	s := 0
	for _, v := range out {
		s += v
	}
	fmt.Println(len(out), s)
}

func main() {
	fmt.Println(simple())
	fmt.Println(onLabel())
	fmt.Println(labelled())
	fmt.Println(nestedLabels())
	fmt.Println(outerShared())
	fmt.Println(outerOnly())
	fmt.Println(forwardIn())
	fmt.Println(inner(2))
	fmt.Println(methodValue())
	fmt.Println(deferred())
	fmt.Println(outerMethods())
	fmt.Println(labelledMethod())
	outerDefers()
	fmt.Println()
	fmt.Println(inLoop())
	goMethods()
	fmt.Println(routines())
	fmt.Println(inLiteral())
	fmt.Println(loopLabel())
	fmt.Println(uncaptured())
	fmt.Println(rangeFunc(func(y func(int) bool) { _ = y(0) && y(1) && y(2) }))
	fmt.Println(gen([]string{"a", "b"}))
	labeledScopes()
}
