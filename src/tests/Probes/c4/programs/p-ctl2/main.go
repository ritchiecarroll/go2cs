package main

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"os"
	"slices"
	"strings"
)

func p(a ...any) { fmt.Println(a...) }
func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func gotoClosure() {
	var fs []func() int
	var ps []*int
	i := 0
L:
	x := i
	y := i * 10
	fs = append(fs, func() int { x++; return x })
	ps = append(ps, &y)
	i++
	if i < 3 {
		goto L
	}
	for j, f := range fs {
		fmt.Print(f(), f(), *ps[j], " ")
	}
	p()
}
func gotoZero() {
	n := 0
top:
	var acc []int
	var c int
	acc = append(acc, n)
	c++
	n++
	if n < 3 {
		goto top
	}
	p("gotozero", acc, c)
}
func loopZero() {
	for i := range 3 {
		var s []int
		var m map[string]int
		var arr [3]int
		var st struct{ a, b int }
		var str string
		s = append(s, i)
		arr[i]++
		st.a++
		str += "x"
		p(s, m == nil, arr, st, str)
		if m == nil {
			m = map[string]int{}
		}
		m["a"]++
	}
}
func contClosure() {
	var fs []func() int
	for i := 0; i < 10; i++ {
		fs = append(fs, func() int { return i })
		if i%2 == 0 {
			i += 2
			continue
		}
		i++
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	p()
outer:
	for i := 0; i < 6; i++ {
		inc := func() { i++ }
		for j := 0; ; j++ {
			if j == 1 {
				inc()
				continue outer
			}
			if i > 4 {
				break outer
			}
		}
	}
	for i, n := 0, 5; i < n; i++ {
		defer func() { fmt.Print("<", i, n, ">") }()
		n--
	}
}
func rangeAssign() {
	var i int
	var s string
	for i = range 5 {
	}
	p(i)
	for i, s = range []string{"a", "b"} {
	}
	p(i, s)
	var a [2]int
	m := map[string]int{}
	for a[1], m["k"] = range []int{7, 8, 9} {
	}
	p(a, m)
	type T struct{ i, v int }
	var t T
	for t.i, t.v = range [3]int{4, 5, 6} {
	}
	p(t)
	for i = range []int{} {
	}
	p(i)
	var r rune
	for i, r = range "xyz" {
		if i == 1 {
			break
		}
	}
	p(i, r)
	for i = 0; i < 3; i++ {
	}
	p(i)
	var k string
	for k = range maps.All(map[string]int{"z": 1}) {
	}
	p(k)
}
func rangeMod() {
	s := []int{1, 2, 3}
	for i, v := range s {
		s = s[:1]
		if i > 1 {
			s = nil
		}
		fmt.Print(i, v, " ")
	}
	p(len(s))
	str := "abc"
	for i, c := range str {
		str = "zzzzzz"
		fmt.Print(i, string(c))
	}
	p()
	arr := [3]int{1, 2, 3}
	pa := &arr
	for i, v := range pa {
		pa = &[3]int{9, 9, 9}
		arr[2] = 7
		fmt.Print(i, v, " ")
	}
	p()
	q := []int{0}
	for i := 0; i < len(q) && i < 5; i++ {
		q = append(q, i)
	}
	p(q)
	type S struct{ a [2]int }
	ss := []S{{}, {}}
	for _, x := range ss {
		x.a[0] = 5
	}
	for i := range ss {
		ss[i].a[1] = 6
	}
	p(ss)
	aa := [2][2]int{}
	for i, r := range aa {
		r[0] = 1
		aa[i][1] = 2
	}
	p(aa)
}

type T struct{ n int }

func (t T) Get() int   { return t.n }
func (t *T) Inc() int  { t.n++; return t.n }
func sw() {
	f := func(x any) string {
		switch x {
		case 1, "a":
			return "1a"
		case nil:
			return "nil"
		case T{3}:
			return "T3"
		case 2.0:
			return "f2"
		case errors.ErrUnsupported:
			return "eu"
		}
		return "none"
	}
	p(f(1), f("a"), f(nil), f(T{3}), f(2), f(2.0), f(errors.ErrUnsupported), f([2]int{}), f(int8(1)))
	switch x := 5; true {
	case x > 5:
		p(">5")
	case x > 4:
		p(">4")
		fallthrough
	case false:
		p("false")
	}
	switch {
	}
	switch p("tag"); {
	default:
		p("dflt")
	}
	switch s := "go"; s + "x" {
	case "go" + "x":
		p("gox")
	}
	switch [2]int{1, 2} {
	case [2]int{1, 2}:
		p("arr")
	}
	switch c := 'b'; {
	case 'a' <= c && c <= 'z':
		p("lower")
	}
	switch b := byte(200); b {
	case 200:
		p("200")
	}
	switch u := uint64(1 << 63); u {
	case 1 << 63:
		p("big")
	}
	switch f := 0.1 + 0.2; f {
	case 0.3:
		p("no?")
	default:
		p("neq")
	}
	x := 1
	switch x {
	case 1:
		x := 2
		x++
		p("shadow", x)
	}
	p(x)
	for i := range 5 {
		switch {
		case i == 1:
			continue
		case i == 3:
			break
		default:
			fmt.Print(i)
		}
		fmt.Print(".")
	}
	p()
}

type myE struct{}

func (*myE) Error() string { return "myE" }
func retTyped() error { var e *myE; return e }
func retDeferPanic() (int, string) {
	defer func() { recover() }()
	defer func() { panic("x") }()
	return 5, "set"
}
func retPanicArg() (a int, b string) {
	defer func() { recover() }()
	f := func() string { panic("x") }
	a = 3
	return 7, f()
}
func retPanicUnnamed() (int, string) {
	defer func() { recover() }()
	f := func() string { panic("x") }
	return 7, f()
}
func retSwap() (a, b int) { a, b = 1, 2; return b, a }
func retShadow() (n int, err error) {
	{
		n, err := 5, errors.New("inner")
		_ = n
		_ = err
	}
	if n, err := 6, errors.New("i2"); err != nil {
		return n, nil
	}
	return
}
func retDeferClosure() (s []int) {
	defer func() { s = append(s, 99) }()
	s = []int{1}
	return append(s, 2)
}
func deferArgs() {
	s := []int{1, 2}
	arr := [2]int{1, 2}
	m := map[string]int{"a": 1}
	t := T{1}
	pt := &t
	defer p("deferred", s, arr, m, t, pt.n, pt.Get(), len(s))
	defer fmt.Println("mv", pt.Get())
	defer func(a [2]int, s []int) { p("lit", a, s) }(arr, s)
	g := pt.Get
	inc := pt.Inc
	s[0], arr[0], m["a"], t.n = 9, 9, 9, 9
	p(g(), inc(), t.n)
	s = append(s, 3)
}
func deferLoopRecover() (out []string) {
	for i := range 3 {
		defer func() {
			if r := recover(); r != nil {
				out = append(out, fmt.Sprint(i, r))
				if i > 0 {
					panic(fmt.Sprint("p", i))
				}
			}
		}()
	}
	panic("start")
}
func deferModify() (err error) {
	f, e := os.Open("/dev/null")
	if e != nil {
		return e
	}
	defer func() { err = errors.Join(err, f.Close(), errors.New("closed")) }()
	return errors.New("orig")
}
func nilMethodValue() {
	try("nil ptr mv value recv", func() any { var t *T; f := t.Get; return f != nil })
	try("nil ptr mv ptr recv", func() any { var t *T; f := t.Inc; return f != nil })
	try("nil iface mv", func() any { var e error; f := e.Error; return f != nil })
	try("nil defer mv", func() any { var t *T; defer t.Get(); return 1 })
}
func closures() {
	x := 1
	inc := func() int { x++; return x }
	p(x, inc(), x, inc())
	a := []func(){}
	for _, s := range []string{"a", "b"} {
		a = append(a, func() { fmt.Print(s); s += "!" })
	}
	for _, f := range a {
		f()
		f()
	}
	p()
	acc := func() func(int) int { t := 0; return func(d int) int { t += d; return t } }
	a1, a2 := acc(), acc()
	a1(1)
	a2(10)
	p(a1(1), a2(10))
	arr := [2]int{1, 2}
	f := func() { arr[0]++ }
	f()
	b := arr
	f()
	p(arr, b)
	st := T{1}
	g := func() T { st.n++; return st }
	p(g(), g(), st)
	if y := 3; y > 2 {
		h := func() { y *= 2 }
		h()
		p(y)
	} else if z := y; z > 0 {
		p(z)
	}
	var fib func(int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	p(fib(15))
}
func seq2(n int) iter.Seq2[int, string] {
	return func(y func(int, string) bool) {
		for i := range n {
			if !y(i, strings.Repeat("*", i)) {
				return
			}
		}
	}
}
func rof() (res string, err error) {
	defer func() { res += "|d" }()
	for i, s := range seq2(5) {
		for j := range seq2(5) {
			if j == i {
				break
			}
			if i == 3 {
				res = s
				err = errors.New("found")
				return
			}
		}
	}
	return "none", nil
}
func rofClosure() {
	var fs []func() int
	for i := range seq2(3) {
		fs = append(fs, func() int { i++; return i })
	}
	for _, f := range fs {
		fmt.Print(f(), f(), " ")
	}
	p()
	total := 0
	for i := range seq2(5) {
		if i == 1 {
			continue
		}
		total += i
	}
	p(total)
	for range seq2(2) {
		fmt.Print("r")
	}
	p()
	for i, v := range slices.Backward([]int{1, 2, 3}) {
		fmt.Print(i, v, " ")
	}
	for c := range slices.Chunk([]int{1, 2, 3, 4, 5}, 2) {
		fmt.Print(c, len(c), cap(c))
	}
	for s := range strings.SplitSeq("a,b,c", ",") {
		fmt.Print(s)
	}
	for l := range strings.Lines("x\ny") {
		fmt.Printf("%q", l)
	}
	p()
	func() {
		for i := range seq2(3) {
			defer func() { fmt.Print("rd", i, " ") }()
		}
		fmt.Print("body ")
	}()
	p()
	x := func() int {
		for i := range seq2(9) {
			switch {
			case i == 4:
				return i
			}
			select {
			default:
			}
		}
		return -1
	}()
	p(x)
}
func shortCircuit() {
	t := func(s string, b bool) bool { fmt.Print(s); return b }
	p(t("a", false) && t("b", true), t("c", true) || t("d", true), !t("e", false) && (t("f", false) || t("g", true)))
	var pt *T
	p(pt != nil && pt.n > 0, pt == nil || pt.n > 0)
}
func multiAssign() {
	a := []int{0, 1, 2}
	i := 0
	i, a[i] = 2, 9
	p(i, a)
	a[0], a[1], a[2] = a[2], a[0], a[1]
	p(a)
	type N struct {
		next *N
		v    int
	}
	var head *N
	for i := range 3 {
		head = &N{head, i}
	}
	var prev *N
	for cur := head; cur != nil; {
		cur.next, prev, cur = prev, cur, cur.next
	}
	for n := prev; n != nil; n = n.next {
		fmt.Print(n.v)
	}
	p()
	try("partial assign", func() any {
		var m map[string]int
		x := 0
		func() { defer func() { recover() }(); x, m["a"] = 5, 1 }()
		return x
	})
	try("idx order", func() any {
		b := []int{1}
		x := 1
		func() { defer func() { recover() }(); x, b[3] = 5, 1 }()
		return x
	})
	x, y := 1, 2
	{
		x, y := y, x
		p(x, y)
	}
	x, z := y, x
	p(x, y, z)
}
func constLoop() {
	const n = 3
	for i := n - 1; i >= 0; i-- {
		fmt.Print(i)
	}
	for u := uint(3); u < 4; u-- {
		fmt.Print(u)
	}
	for b := byte(254); b != 1; b++ {
		fmt.Print(b, " ")
	}
	for f := 0.0; f < 0.5; f += 0.1 {
		fmt.Print(f, " ")
	}
	p()
}

func main() {
	gotoClosure()
	gotoZero()
	loopZero()
	contClosure()
	p()
	rangeAssign()
	rangeMod()
	sw()
	e := retTyped()
	p(e == nil, e != nil, e)
	p(retDeferPanic())
	p(retPanicArg())
	p(retPanicUnnamed())
	p(retSwap())
	p(retShadow())
	p(retDeferClosure())
	deferArgs()
	try("deferLoopRecover", func() any { return deferLoopRecover() })
	p(deferModify())
	nilMethodValue()
	closures()
	p(rof())
	rofClosure()
	shortCircuit()
	multiAssign()
	constLoop()
}
