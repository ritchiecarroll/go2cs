package main

import (
	"errors"
	"fmt"
	"iter"
	"runtime"
	"slices"
	"sync"
)

func p(a ...any) { fmt.Println(a...) }

type T struct{ n int }

func (t T) V()  { p("V", t.n) }
func (t *T) P() { p("P", t.n) }
func (t *T) Chain(s string) *T { p("chain", s); return t }

func deferOrder() {
	for i := 0; i < 3; i++ {
		defer p("d", i)
	}
	x := 1
	defer p("x at defer", x)
	defer func() { p("x closure", x) }()
	x = 2
	t := T{1}
	defer t.V()
	defer t.P()
	defer t.Chain("a").Chain("b").Chain("c")
	t.n = 5
	f := func() { p("f1") }
	defer f()
	f = func() { p("f2") }
	defer f()
}
func named() (r int, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("rec: %v", e)
			r *= 2
		}
	}()
	r = 21
	panic("boom")
}
func retOverride() (r int) {
	defer func() { r++ }()
	defer func() { r *= 10 }()
	return 5
}
func retUnnamed() int {
	r := 5
	defer func() { r = 100 }()
	return r
}
func retPtr() *T {
	t := &T{1}
	defer func() { t.n = 9 }()
	return t
}
func helper() any { return recover() }
func nestedRec() (s string) {
	defer func() {
		r := recover()
		s += fmt.Sprint("outer:", r)
	}()
	defer func() {
		func() {
			s += fmt.Sprint("inner:", recover(), ";")
		}()
	}()
	defer func() { s += fmt.Sprint("helper:", helper(), ";") }()
	panic("A")
}
func directRec() (s string) {
	defer func() { s = fmt.Sprint("after ", recover()) }()
	defer recover()
	panic("B")
}
func helperDefer() (s string) {
	defer func() { s = fmt.Sprint("left ", recover()) }()
	defer helper()
	panic("C")
}
func repanic() (s string) {
	defer func() { s += fmt.Sprint("3:", recover()) }()
	defer func() {
		r := recover()
		s += fmt.Sprint("2:", r, ";")
		panic(fmt.Sprint("re-", r))
	}()
	defer func() { panic("second") }()
	panic("first")
}
func recoverThenContinue() (l []int) {
	for i := range 4 {
		func() {
			defer func() {
				if recover() != nil {
					l = append(l, -i)
				}
			}()
			if i%2 == 1 {
				panic(i)
			}
			l = append(l, i)
		}()
	}
	return
}
func panicNil() {
	defer func() {
		r := recover()
		p("panicnil", r, fmt.Sprintf("%T", r))
		_, ok := r.(*runtime.PanicNilError)
		p(ok)
	}()
	panic(nil)
}
func nilFuncDefer() {
	defer func() { p("nilfunc rec:", recover()) }()
	var f func()
	defer f()
	p("after nil defer")
}
func deferInLoopClosure() {
	var fs []func()
	for i := 0; i < 3; i++ {
		fs = append(fs, func() { fmt.Print(i, " ") })
		i := i * 10
		defer func() { fmt.Print("D", i, " ") }()
	}
	for _, f := range fs {
		f()
	}
}
func loopVars() {
	var fs []func() int
	for i := 0; i < 6; i++ {
		fs = append(fs, func() int { i += 10; return i })
		if i%2 == 0 {
			i++
		}
	}
	for _, f := range fs {
		fmt.Print(f(), ",", f(), " ")
	}
	p()
	var ps []*int
	for i := range 3 {
		ps = append(ps, &i)
	}
	p(*ps[0], *ps[1], *ps[2])
	var pp []*int
	for i, j := 0, 10; i < j; i, j = i+1, j-3 {
		pp = append(pp, &i, &j)
	}
	for _, x := range pp {
		fmt.Print(*x, " ")
	}
	p()
	var k int
	var ks []*int
	for k = 0; k < 3; k++ {
		ks = append(ks, &k)
	}
	p(*ks[0], k)
	for i := 0; i < 3; i++ {
		defer func() { fmt.Print("[", i, "]") }()
		i := i + 100
		_ = i
	}
}
func labels() {
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			switch {
			case j == 1:
				continue outer
			case i == 2:
				break outer
			}
			fmt.Print(i, j, " ")
		}
	}
	p()
sw:
	switch x := 5; {
	case x > 3:
		for {
			break sw
		}
		p("unreach")
	default:
		p("def")
	}
	i := 0
loop:
	if i < 3 {
		fmt.Print("g", i, " ")
		i++
		goto loop
	}
	p()
	for i := 0; i < 5; i++ {
		switch i {
		case 0:
			fmt.Print("zero ")
			fallthrough
		case 1:
			fmt.Print("one ")
			if i == 1 {
				break
			}
			fallthrough
		case 2, 7:
			fmt.Print("two ")
		default:
			fmt.Print("def ")
		case 4:
			fmt.Print("four ")
			fallthrough
		case 9:
			fmt.Print("nine")
		}
	}
	p()
sel:
	for {
		select {
		default:
			break sel
		}
	}
	{
		p("block", i)
	}
	n := 0
	for n < 10 {
		n++
		if n == 5 {
			goto done
		}
	}
done:
	p("done", n)
}
func call(s string, v int) int { fmt.Print(s, " "); return v }
func evalOrder() {
	a := []int{call("a", 1), call("b", 2)}
	a[call("i", 0)], a[call("j", 1)] = call("x", 5), call("y", 6)
	p(a)
	switch call("tag", 2) {
	case call("c1", 1), call("c2", 2), call("c3", 3):
		p("hit")
	case call("c4", 4):
	}
	if call("l", 0) == 1 && call("r", 1) == 1 || call("o", 1) == 1 {
		p("ok")
	}
	i := 0
	i, a[i] = 1, 77
	p(i, a)
	x, y := 1, 2
	x, y = y, x+y
	p(x, y)
	m := map[int]int{}
	m[call("k", 1)] += call("v", 3)
	p(m)
	b := []int{1, 2, 3}
	for i, v := range b {
		b = append(b, v)
		b[2] = 50
		if i == 0 {
			b[1] = 99
		}
		fmt.Print(v, " ")
	}
	p(b)
	ar := [3]int{1, 2, 3}
	for i, v := range ar {
		ar[2] = 50
		fmt.Print(i, v, " ")
	}
	for i, v := range &ar {
		ar[2] = 60
		fmt.Print(i, v, " ")
	}
	p()
	for i, r := range "aé\xff世" {
		fmt.Print(i, ":", r, " ")
	}
	p()
}

func Count(n int, tag string) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer p("cleanup", tag)
		for i := range n {
			if !yield(i) {
				p("stopped", tag, i)
				return
			}
		}
		p("exhausted", tag)
	}
}
func Bad(yield func(int) bool) {
	yield(1)
	yield(2)
	yield(3)
}
func rangeRet() (r int) {
	defer p("rangeRet deferred")
	for i := range Count(5, "ret") {
		defer p("in-loop defer", i)
		if i == 2 {
			return i * 100
		}
	}
	return -1
}
func rangeNest() string {
o:
	for i := range Count(3, "O") {
		for j := range Count(3, "I") {
			if j == 1 {
				continue o
			}
			if i == 1 {
				break o
			}
			if i == 5 {
				return "x"
			}
			p("body", i, j)
		}
	}
	return "end"
}
func rangePanic() {
	defer func() { p("rp:", recover()) }()
	for i := range Count(3, "P") {
		if i == 1 {
			panic("in body")
		}
	}
}
func rangeBad() {
	defer func() { r := recover(); p("bad:", r, fmt.Sprintf("%T", r)) }()
	for i := range Bad {
		p("bad", i)
		break
	}
}
func rangeSwallow() {
	defer func() { r := recover(); p("swallow:", r) }()
	it := func(yield func(int) bool) {
		defer func() { p("it rec", recover()) }()
		yield(1)
	}
	for range it {
		panic("body")
	}
	p("after swallow")
}
func rangeGoto() {
	for i := range Count(3, "G") {
		if i == 1 {
			goto out
		}
	}
	p("no")
out:
	p("out")
}
func pull() {
	next, stop := iter.Pull(Count(3, "pull"))
	a, ok := next()
	p(a, ok)
	stop()
	a, ok = next()
	p(a, ok)
	stop()
	next, stop = iter.Pull(Count(1, "pull2"))
	p(next())
	p(next())
	p(next())
	stop()
	p(slices.Collect(Count(3, "coll")))
	n2, s2 := iter.Pull2(slices.All([]string{"q"}))
	p(n2())
	p(n2())
	s2()
}
func goexit() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { p("goexit rec:", recover()) }()
		func() {
			defer p("inner deferred")
			runtime.Goexit()
		}()
		p("never")
	}()
	wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { p("2nd", recover()) }()
		defer runtime.Goexit()
		defer func() { p("1st", recover()) }()
		panic("P")
	}()
	wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { p("ge3", recover()) }()
		defer runtime.Goexit()
		panic("Q")
	}()
	wg.Wait()
}

type myErr struct{ s string }

func (m *myErr) Error() string { return m.s }
func errWrap() (err error) {
	defer func() {
		if r := recover(); r != nil {
			var re runtime.Error
			e, ok := r.(error)
			p("is runtime:", ok && errors.As(e, &re), e)
			err = errors.Join(e, &myErr{"x"})
		}
	}()
	var a []int
	i := 5
	return fmt.Errorf("%d", a[i])
}
func shadow() (err error) {
	if _, err := fmt.Sscanf("x", "%d", new(int)); err != nil {
		p("inner err")
	}
	if true {
		x, err := 1, errors.New("shadow")
		_, _ = x, err
	}
	return
}
func variadic(xs ...int) { p(len(xs), xs == nil, xs) }
func multi() (int, string, error) { return 1, "a", nil }
func take(a int, b string, c error) { p(a, b, c) }
func takeAny(a ...any)              { p(len(a), a) }

func main() {
	deferOrder()
	p(named())
	p(retOverride(), retUnnamed(), retPtr().n)
	p(nestedRec())
	p(directRec())
	p(helperDefer())
	p(repanic())
	p(recoverThenContinue())
	panicNil()
	nilFuncDefer()
	deferInLoopClosure()
	p()
	loopVars()
	p()
	labels()
	evalOrder()
	p(rangeRet())
	p(rangeNest())
	rangePanic()
	rangeBad()
	rangeSwallow()
	rangeGoto()
	pull()
	goexit()
	e := errWrap()
	var me *myErr
	p(errors.As(e, &me), shadow())
	variadic()
	variadic(nil...)
	variadic([]int{}...)
	variadic(1, 2)
	take(multi())
	takeAny(multi())
	takeAny(nil)
	takeAny(nil...)
	takeAny([]any{1, 2}...)
	takeAny([]any{1, 2})
	takeAny([]int{1, 2})
	p(recover())
	fact := func() func(int) int {
		var f func(int) int
		f = func(n int) int {
			if n < 2 {
				return 1
			}
			return n * f(n-1)
		}
		return f
	}()
	p(fact(10))
	for i := range int8(3) {
		fmt.Printf("%T%d ", i, i)
	}
	for i := range uint8(2) {
		fmt.Printf("%T%d ", i, i)
	}
	var np *[3]int
	for i := range np {
		fmt.Print(i)
	}
	p(len(np))
	for range -5 {
		p("no")
	}
	n := 3
	for i := range n {
		n = 10
		fmt.Print(i)
	}
	p()
}
