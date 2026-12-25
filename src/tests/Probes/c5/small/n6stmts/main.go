package main

import (
	"container/heap"
	"container/list"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rect) Area() float64        { return r.W * r.H }
func (r Rect) Perimeter() float64   { return 2 * (r.W + r.H) }
func (c Circle) Area() float64      { return 3 * c.R * c.R }
func (c Circle) Perimeter() float64 { return 6 * c.R }

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	_
	Thursday
)

func (d Weekday) String() string {
	switch d {
	case Sunday, Monday:
		return []string{"Sun", "Mon"}[d]
	}
	return fmt.Sprintf("Day(%d)", int(d))
}

type Perm uint8

const (
	Read Perm = 1 << iota
	Write
	Exec
	All = Read | Write | Exec
)

func (p Perm) Has(q Perm) bool { return p&q != 0 }

type Account struct {
	Owner   string
	Balance float64
	History []Tx
	Limits  map[string]int
	Grid    [3][3]int
	Sub     struct{ N, M int }
}
type Tx struct {
	Kind string
	Amt  float64
}

var ErrFunds = errors.New("insufficient funds")

func (a *Account) Withdraw(x float64) (left float64, err error) {
	defer func() { a.History = append(a.History, Tx{"w", x}); left = a.Balance }()
	if x > a.Balance {
		return 0, fmt.Errorf("withdraw %.2f: %w", x, ErrFunds)
	}
	a.Balance -= x
	return
}

type Bank struct {
	accts map[string]*Account
	list  []Account
	*Logger
}
type Logger struct {
	prefix string
	lines  []string
}

func (l *Logger) Logf(f string, args ...any) { l.lines = append(l.lines, l.prefix+fmt.Sprintf(f, args...)) }

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

type Tree struct {
	L, R *Tree
	V    int
}

func (t *Tree) Insert(v int) *Tree {
	if t == nil {
		return &Tree{nil, nil, v}
	}
	if v < t.V {
		t.L = t.L.Insert(v)
	} else {
		t.R = t.R.Insert(v)
	}
	return t
}
func (t *Tree) Walk(f func(int)) {
	if t != nil {
		t.L.Walk(f)
		f(t.V)
		t.R.Walk(f)
	}
}
func fib() func() int {
	a, b := 0, 1
	return func() int { defer func() { a, b = b, a+b }(); return a }
}
func divmod(a, b int) (q, r int, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("caught: %v", e)
		}
	}()
	q = a / b
	r = a % b
	return
}
func variadic(pre string, xs ...int) string { return fmt.Sprint(pre, len(xs), xs) }

type opFunc func(float64, float64) (float64, error)

func (o opFunc) run(a, b float64) string {
	v, err := o(a, b)
	if err != nil {
		return "err " + err.Error()
	}
	return fmt.Sprintf("%.3g", v)
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{2}, &Rect{1, 1}}
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
		if r, ok := s.(Rect); ok {
			fmt.Print("rect ", r.W, " ")
		}
	}
	fmt.Println(total, shapes[0], shapes[1] == Circle{2}, shapes[0] == Shape(Rect{3, 4}))
	fmt.Println(Monday, Thursday, Weekday(9), []Weekday{0, 1}, map[Weekday]int{Monday: 1}, Tuesday+1)
	fmt.Printf("%v %d %s %x %q %+v\n", Monday, Monday, Tuesday, Monday, Monday, struct{ D Weekday }{Monday})
	p := Read | Exec
	p &^= Read
	fmt.Println(p, p.Has(Write), All, All.Has(p), ^Read, Perm(All<<1))
	b := Bank{accts: map[string]*Account{}, Logger: &Logger{prefix: "> "}}
	b.accts["ann"] = &Account{Owner: "ann", Balance: 100, Limits: map[string]int{}}
	b.accts["ann"].Limits["day"] += 50
	b.accts["ann"].Limits["day"]--
	b.accts["ann"].Grid[1][2]++
	b.accts["ann"].Grid[1][2] *= 7
	b.accts["ann"].Sub.N += 3
	b.accts["ann"].Balance *= 1.05
	b.list = append(b.list, *b.accts["ann"], Account{})
	b.list[0].Balance++
	b.list[0].Grid[0][0] = 5
	b.list[0].Limits["week"]++
	b.list[1].Sub.M--
	b.list[1].History = append(b.list[1].History, Tx{"d", 1})
	b.list[1].History[0].Amt += 0.5
	for i := range b.list {
		b.list[i].Owner += "!"
	}
	for _, a := range b.list {
		a.Owner = "lost"
	}
	left, err := b.accts["ann"].Withdraw(500)
	fmt.Println(left, err, errors.Is(err, ErrFunds))
	left, err = b.accts["ann"].Withdraw(5)
	b.Logf("%s has %.2f", b.accts["ann"].Owner, left)
	b.Logger.Logf("done")
	fmt.Println(*b.accts["ann"], b.list, b.lines, err)
	h := &IntHeap{5, 2, 8}
	heap.Init(h)
	heap.Push(h, 3)
	(*h)[0]--
	for h.Len() > 0 {
		fmt.Print(heap.Pop(h), " ")
	}
	l := list.New()
	e4 := l.PushBack(4)
	l.InsertBefore(3, e4)
	l.PushFront("x")
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Print(e.Value, " ")
	}
	var root *Tree
	for _, v := range []int{5, 2, 8, 1, 9} {
		root = root.Insert(v)
	}
	var vals []int
	root.Walk(func(v int) { vals = append(vals, v) })
	fmt.Println(vals)
	f := fib()
	for i := 0; i < 10; i++ {
		fmt.Print(f(), " ")
	}
	fmt.Println(divmod(7, 2))
	fmt.Println(divmod(7, 0))
	fmt.Println(variadic("a"), variadic("b", 1, 2), variadic("c", vals[1:3]...))
	ops := map[string]opFunc{
		"+": func(a, b float64) (float64, error) { return a + b, nil },
		"/": func(a, b float64) (float64, error) {
			if b == 0 {
				return 0, errors.New("div by zero")
			}
			return a / b, nil
		},
	}
	names := make([]string, 0)
	for k := range ops {
		names = append(names, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, k := range names {
		fmt.Print(k, ops[k].run(1, 3), ops[k].run(1, 0), ";")
	}
	fmt.Println()
outer:
	for i := 0; ; i++ {
		for j := range 5 {
			switch {
			case i*j == 6:
				break outer
			case j > i:
				continue outer
			case i == 2:
				fallthrough
			case false:
				fmt.Print(i, j, " ")
			default:
				fmt.Print(".")
			}
		}
	}
	fmt.Println()
	matrix := make([][]float64, 3)
	for i := range matrix {
		matrix[i] = make([]float64, 3)
		for j := range matrix[i] {
			matrix[i][j] = float64(i*j) / 2
		}
	}
	matrix[1][1], matrix[2][2] = matrix[2][2], matrix[1][1]
	matrix[0][0]++
	fmt.Println(matrix, len(matrix[0]))
	board := [3][3]string{{"X", "O"}, {}, {2: "X"}}
	for _, row := range board {
		fmt.Printf("%q|%s\n", row, strings.Join(row[:], ","))
	}
	graph := map[string][]string{"a": {"b", "c"}, "b": {"d"}, "c": {"d"}}
	graph["d"] = append(graph["d"], "a")
	seen := map[string]bool{}
	var order []string
	var visit func(string)
	visit = func(n string) {
		if seen[n] {
			return
		}
		seen[n] = true
		for _, m := range graph[n] {
			visit(m)
		}
		order = append(order, n)
	}
	visit("a")
	fmt.Println(order, len(seen))
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { i *= 10; return i })
	}
	fmt.Println(fs[0](), fs[1](), fs[2](), fs[2]())
	x := 5
	ptr := &x
	*ptr++
	*ptr *= 2
	pp := &ptr
	**pp -= 1
	if x := x * 2; x > 20 {
		fmt.Println("big", x)
	} else if y := x + 1; y > 0 {
		fmt.Println("small", x, y)
	}
	fmt.Println(x, *ptr == x)
	area := Rect.Area
	per := shapes[0].Perimeter
	fmt.Println(area(Rect{2, 2}), per())
	set := map[[2]int]struct{}{{1, 2}: {}}
	if _, ok := set[[2]int{1, 2}]; ok {
		fmt.Println("in", len(set))
	}
	var e error
	fmt.Println(e == nil, e)
	var iface any = 3
	switch v := iface.(type) {
	case int, int64:
		fmt.Printf("%T %v\n", v, v)
	case nil:
		fmt.Println("nil")
	}
	if s, ok := iface.(string); !ok {
		fmt.Printf("%q %t\n", s, ok)
	}
	r := rand.New(rand.NewSource(42))
	fmt.Println(r.Intn(100), r.Intn(100), r.Perm(5), r.Float64())
	var hex uint32 = 0xDEADBEEF
	fmt.Println(hex>>16, hex&0xff, 1_000_000, 0b101, 0o17, 'a', "\u00e9", `raw\n`, hex<<4)
	fmt.Fprintln(os.Stderr, "bye")
	defer fmt.Println("deferred 1")
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recover:", r)
			os.Exit(2)
		}
	}()
	var arr []int
	_ = arr[5]
}
