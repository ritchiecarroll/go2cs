package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

type (
	ID     = string
	Scores map[ID][]int
	Pred   func(int) bool
	Stage  func(<-chan int) <-chan int
	Pair   struct{ A, B int }
	Table  [3]Pair
	Tree   struct {
		Val  int
		Kids []Tree
		Meta map[string]*Tree
	}
	Logger interface{ Log(string, ...any) }
	Svc    struct {
		Logger
		Name  string
		hooks map[string][]func(*Svc) error
		conf  struct {
			retry int
			delay time.Duration
			addr  [2]struct {
				host string
				port int
			}
		}
		last *Pair
		err  error
	}
	stdLog struct {
		pre string
		n   *int
	}
)

func (l stdLog) Log(f string, a ...any) { *l.n++; fmt.Printf(l.pre+f+"\n", a...) }
func (p Pred) Not() Pred                { return func(i int) bool { return !p(i) } }
func (p Pred) And(q ...Pred) Pred {
	return func(i int) bool {
		for _, f := range append([]Pred{p}, q...) {
			if !f(i) {
				return false
			}
		}
		return true
	}
}
func (t Tree) Sum() (s int) {
	s = t.Val
	for _, k := range t.Kids {
		s += k.Sum()
	}
	return
}
func (t *Tree) Grow(v int) *Tree {
	t.Kids = append(t.Kids, Tree{Val: v})
	return &t.Kids[len(t.Kids)-1]
}
func (t *Table) Swap(i, j int)  { t[i], t[j] = t[j], t[i] }
func (p *Pair) Swap()           { p.A, p.B = p.B, p.A }
func (p Pair) Both() (int, int) { return p.A, p.B }
func add(a, b int) int          { return a + b }
func sumAll(xs ...int) (t int) {
	for _, x := range xs {
		t += x
	}
	return
}
func two() (int, error) { return 2, nil }
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func minmax(xs []int) (lo, hi int, err error) {
	if len(xs) == 0 {
		err = errors.New("empty")
		return
	}
	lo, hi = xs[0], xs[0]
	for _, x := range xs[1:] {
		switch {
		case x < lo:
			lo = x
		case x > hi:
			hi = x
		}
	}
	return
}
func counter() (inc func(...int) int, get func() int, reset func()) {
	n := 0
	inc = func(by ...int) int {
		if len(by) == 0 {
			by = []int{1}
		}
		n += sumAll(by...)
		return n
	}
	get = func() int { return n }
	return inc, get, func() { n = 0 }
}
func pipeline(src []int, stages ...Stage) (out []int) {
	c := make(chan int, len(src))
	for _, v := range src {
		c <- v
	}
	close(c)
	var cur <-chan int = c
	for _, s := range stages {
		cur = s(cur)
	}
	for v := range cur {
		out = append(out, v)
	}
	return
}
func mapStage(f func(int) int) Stage {
	return func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for v := range in {
				out <- f(v)
			}
		}()
		return out
	}
}
func filterStage(p Pred) Stage {
	return func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for v := range in {
				if p(v) {
					out <- v
				}
			}
		}()
		return out
	}
}
func cleanup(log *[]string) (err error) {
	defer func() { *log = append(*log, "last") }()
	for _, n := range []string{"a", "b"} {
		defer func(s string) {
			*log = append(*log, s)
			if s == "a" && err == nil {
				err = fmt.Errorf("from defer %s", s)
			}
		}(n)
	}
	*log = append(*log, "body")
	return nil
}
func (s *Svc) On(ev string, f func(*Svc) error) { s.hooks[ev] = append(s.hooks[ev], f) }
func (s *Svc) Fire(ev string) (n int) {
	for i, h := range s.hooks[ev] {
		if s.err = h(s); s.err != nil {
			s.Log("%s[%d]: %v", ev, i, s.err)
			continue
		}
		n++
	}
	return
}

func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int, uint8:
		return fmt.Sprintf("int-ish %v", x)
	case []int:
		return fmt.Sprintf("ints %d", len(x))
	case [2]string:
		return x[0] + x[1]
	case map[string]int:
		return fmt.Sprint("map ", x["k"])
	case func() string:
		return x()
	case error:
		return "err " + x.Error()
	case fmt.Stringer:
		return "str " + x.String()
	case *Pair:
		x.Swap()
		return fmt.Sprint(*x)
	case Pair:
		x.A = 100
		return fmt.Sprint(x)
	case chan int:
		return fmt.Sprint("chan ", cap(x))
	case struct{ N int }:
		return fmt.Sprint("anon ", x.N)
	}
	return fmt.Sprintf("other %T", v)
}

func main() {
	even := Pred(func(i int) bool { return i%2 == 0 })
	big := Pred(func(i int) bool { return i > 2 })
	fmt.Println(even.Not()(3), even.And(big, big.Not().Not())(4), even.And()(1))
	fmt.Println(add(Pair{1, 2}.Both()), sumAll(minmaxInts()...), must(two())+1)
	fmt.Println(minmax([]int{3, 1, 2}))
	fmt.Println(minmax(nil))
	inc, get, reset := counter()
	inc()
	inc(2, 3)
	fmt.Print(get(), " ")
	reset()
	fmt.Println(get(), inc(7))
	fmt.Println(pipeline([]int{1, 2, 3, 4, 5}, mapStage(func(i int) int { return i * i }), filterStage(even.Not()), mapStage(func(i int) int { return -i })))
	var log []string
	fmt.Println(cleanup(&log), log)
	root := Tree{Val: 1, Meta: map[string]*Tree{}}
	k := root.Grow(2)
	k.Grow(3).Val *= 10
	root.Kids[0].Kids[0].Val++
	root.Meta["k"] = &root.Kids[0]
	root.Meta["k"].Val--
	dup := root
	dup.Kids[0].Val += 100
	dup.Val = 0
	fmt.Println(root.Sum(), dup.Sum(), root.Meta["k"].Val, len(root.Meta["k"].Kids))
	t := Table{{1, 2}, {3, 4}}
	t.Swap(0, 2)
	t[1].Swap()
	u := t
	u[1].A++
	pt := &u[2]
	pt.B *= 5
	fmt.Println(t, u, t == u, t[1] == Pair{4, 3})
	sc := Scores{"a": {1, 2}}
	sc["a"][0] += 5
	sc["b"] = append(sc["b"], sc["a"]...)
	sc["b"][1]--
	if v, ok := sc["b"]; ok && len(v) > 1 {
		fmt.Println(v, len(sc["none"]), sc)
	}
	calls := 0
	svc := &Svc{Logger: stdLog{"> ", &calls}, Name: "s", hooks: map[string][]func(*Svc) error{}}
	svc.conf.addr[1].port += 8080
	svc.conf.addr[0].host = "h"
	svc.conf.delay = time.Duration(svc.conf.retry+2) * time.Second
	svc.On("start", func(s *Svc) error { s.last = &Pair{B: 1}; return nil })
	svc.On("start", func(s *Svc) error { return fmt.Errorf("%s: %w", s.Name, os.ErrPermission) })
	fmt.Println(svc.Fire("start"), errors.Is(svc.err, os.ErrPermission), calls, svc.conf, *svc.last, svc.Fire("none"))
	p := &Pair{1, 2}
	for _, v := range []any{nil, 3, uint8(4), int64(5), []int{1}, [2]string{"x", "y"}, map[string]int{"k": 1}, func() string { return "called" }, os.ErrExist, time.Minute, p, *p, make(chan int, 3), struct{ N int }{9}, struct{ M int }{9}, 'r', 1.5, (*Pair)(nil) == nil, &svc.Name == nil} {
		fmt.Print(describe(v), "; ")
	}
	fmt.Println(*p)
	for i, j := 0, 5; i < j; i, j = i+1, j-2 {
		fmt.Print(i, j, " ")
	}
	var grid [3][4]struct {
		seen bool
		n    int
	}
	grid[1][2].n = 5
	grid[1][2].seen = !grid[0][0].seen
	for i := range grid {
		for j := range grid[i] {
			c := &grid[i][j]
			c.n += i * j
		}
	}
	fmt.Println(grid[1][2], grid[2][3].n, len(grid[0]))
	cfgs := []struct {
		name string
		opts map[string]any
		f    func(int) (int, error)
	}{
		{"a", map[string]any{"x": 1, "y": []string{"q"}}, func(i int) (int, error) { return i, nil }},
		{name: "b", f: func(i int) (int, error) { return 0, fmt.Errorf("bad %d", i) }},
		{name: "c"},
	}
	for i, c := range cfgs {
		if c.f == nil {
			fmt.Println(c.name, "nil f", c.opts == nil, len(c.opts))
			break
		}
		v, err := c.f(i)
		x, _ := c.opts["x"].(int)
		_, isS := c.opts["y"].([]string)
		fmt.Println(c.name, v, err, x, isS)
	}
	ch := make(chan chan string, 1)
	go func() { r := <-ch; r <- "reply"; close(r) }()
	reply := make(chan string)
	ch <- reply
	msg, ok := <-reply
	_, ok2 := <-reply
	fmt.Println(msg, ok, ok2)
	s := strings.Split("d,a,c,b", ",")
	slices.SortFunc(s, func(a, b string) int { return -strings.Compare(a, b) })
	s[0], s[len(s)-1] = strings.ToUpper(s[0]), s[len(s)-1]+"!"
	fmt.Println(s, slices.Contains(s, "c"), strings.Join(s[1:3], "+"))
	arrs := map[string][3]int{"z": {1, 2, 3}}
	z := arrs["z"]
	z[0] = 50
	fmt.Println(arrs["z"][0], z[0], arrs["none"][2])
	type node struct {
		v    int
		next *node
	}
	var head *node
	for i := range 4 {
		head = &node{i, head}
	}
	var prev *node
	for head != nil {
		head.next, prev, head = prev, head, head.next
	}
	for n := prev; n != nil; n = n.next {
		fmt.Print(n.v, " ")
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				err, _ := r.(error)
				fmt.Println("must:", err)
			}
		}()
		must(0, errors.New("x"))
	}()
	b := []byte("abc")
	for i, c := range b {
		b[i] = c - 'a' + 'A'
	}
	b = append(b, "def"...)
	fmt.Println(string(b), b[1:2], strings.Compare("a", "b"))
	w := 0
loop:
	for {
		select {
		case <-time.After(time.Millisecond):
			w++
			if w == 3 {
				break loop
			}
		}
	}
	fmt.Println("w", w)
}
func minmaxInts() []int { lo, hi, _ := minmax([]int{4, 9}); return []int{lo, hi} }
