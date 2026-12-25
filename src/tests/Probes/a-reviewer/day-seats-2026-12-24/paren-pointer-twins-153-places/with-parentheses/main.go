// A variable in parentheses, where the variable holds a pointer or has a type parameter's type.
package main

import (
	"fmt"
	"sort"
	"strings"
)

type box struct {
	n    int
	next *box
	arr  [3]int
}

func (b box) Val() int        { return b.n }
func (b *box) Inc()           { (b).n++ }
func (b *box) Self() *box     { return (b) }
func (b *box) Next() *box     { return (b).next }
func (b *box) String() string { return fmt.Sprint("box", (b).n) }

type boxPtr *box

type Num interface{ ~int | ~float64 }
type myBool bool
type myChan chan int
type myFunc func(int) int

func alias(p *box) int             { x := (p); x.n++; return p.n }
func ret(p *box) *box              { return (p) }
func named(p *box) (r *box)        { r = (p); return (r) }
func two(p, q *box) (*box, *box)   { return (q), (p) }
func isNil(p *box) bool            { return (p) == nil }
func take(p *box) int              { return p.n }
func takeAll(ps ...*box) (s int)   { for _, p := range ps { s += (p).n }; return }
func id[T any](t T) T              { return (t) }
func neg[T Num](t T) T             { return -(t) }
func not[B ~bool](b B) B           { return !(b) }
func inc[T Num](t T) T             { (t)++; (t) += 1; return t }
func add[T Num](a, b T) T          { return (a) + (b)*(a) - (b) }
func recv[C ~chan int](ch C) int   { return <-(ch) }
func send[C ~chan int](ch C, v int) { (ch) <- v }
func call[F ~func(int) int](f F, x int) int { defer (f)(x); return (f)(x) }
func str[T any](t T) string {
	if s, ok := any((t)).(fmt.Stringer); ok {
		return s.String()
	}
	return "no Stringer"
}
func kindOf[T any](t T) string {
	switch x := any((t)).(type) {
	case *box:
		if x == nil {
			return "*box nil"
		}
		return fmt.Sprint("*box ", x.n)
	case int:
		return fmt.Sprint("int ", x)
	case nil:
		return "nil"
	}
	return "other"
}
func rng[S ~[]int](s S) (sum int)  { for _, v := range (s) { sum += v }; return }
func rngPtr(p *[3]int) (sum int)   { for i := range (p) { sum += (p)[i] }; return }
func each[F ~func(yield func(int) bool)](f F) (s int) { for v := range (f) { s += v }; return }
func deref[T any](p *T) T          { return *(p) }
func set[T any](p *T, v T)         { *(p) = (v) }
func addr(p *box) **box            { return &(p) }
func idx[T any, S ~[]T](s S, i int) T { return (s)[i] }
func same[T comparable](a, b T) bool { return (a) == (b) }
func val[T interface{ Val() int }](t T) int { return (t).Val() }
func conv[T ~int](t T) float64     { return float64((t)) / 2 }
func pair[T any](t T) []T          { return []T{(t), (t)} }
func keyed[K comparable, V any](k K, v V) map[K]V { return map[K]V{(k): (v)} }
func through[T any](t T) T         { return id((t)) }

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func main() {
	show("01 x := (p), a write through x", func() string {
		p := &box{n: 1}
		a := alias(p)
		x := (p)
		x.n += 10
		return fmt.Sprint(a, " ", p.n, " ", x == p)
	})
	show("02 a return, a named result, two results", func() string {
		p, q := &box{n: 1}, &box{n: 2}
		a, b := two(p, q)
		return fmt.Sprint(ret(p) == p, " ", named(p) == p, " ", a == q, " ", b == p)
	})
	show("03 a field and methods", func() string {
		p := &box{n: 1}
		(p).n = 5
		(p).n++
		(p).Inc()
		g := (p).Inc
		g()
		h := (p).Val
		(*box).Inc((p))
		return fmt.Sprint((p).n, " ", (p).Val(), " ", h(), " ", (p).Self() == p, " ", (p).arr[1], " ", (p))
	})
	show("04 a pointer to an array", func() string {
		pa := &[3]int{1, 2, 3}
		(pa)[1] = 7
		s := (pa)[:2]
		return fmt.Sprint((pa)[1], " ", len((pa)), " ", cap((pa)), " ", s, " ", rngPtr((pa)), " ", *(pa))
	})
	show("05 * and & of it", func() string {
		p := &box{n: 1}
		*(p) = box{n: 9}
		pp := &(p)
		(*pp).n++
		**addr((p)) = box{n: 3}
		q := *(p)
		q.n = 100
		return fmt.Sprint((p).n, " ", **(pp), " ", q.n)
	})
	show("06 a comparison beside a composite literal", func() string {
		p := &box{n: 1}
		var z *box
		out := ""
		if (p) == nil || *(p) == (box{n: 1}) {
			out += "first "
		}
		if (z) != nil {
			out += "SECOND "
		}
		return out + fmt.Sprint((p) != nil, " ", (z) == nil, " ", (p) == (z), " ", isNil((z)), " ", nil == (z))
	})
	show("07 composite literals", func() string {
		p, q := &box{n: 1}, &box{n: 2}
		m := map[*box]int{(p): 1, (q): 2}
		l := []*box{(p), (q), 5: (p)}
		s := struct{ P, Q *box }{P: (p), Q: (q)}
		k := map[string]*box{"k": (p)}
		a := [2]*box{(q), (p)}
		n := &box{n: 7, next: (p)}
		return fmt.Sprint(m[p], m[q], len(m), " ", len(l), l[5] == p, l[2] == nil, " ", s.P == p, s.Q == q, " ", k["k"] == p, " ", a[0] == q, " ", n.next == p, n.Next() == p)
	})
	show("08 channels: a send in a select, a receive", func() string {
		p := &box{n: 1}
		ch := make(chan *box, 1)
		select {
		case ch <- (p):
		default:
			return "FULL"
		}
		r := <-ch
		ch <- (p)
		var got *box
		select {
		case got = <-ch:
		}
		return fmt.Sprint(r == p, " ", (got) == p)
	})
	show("09 a label, a closure, a goroutine, a defer", func() string {
		p := &box{n: 0}
		f := func() int { (p).n++; return (p).n }
	L:
		for i := 0; i < 5; i++ {
			if (p) == nil {
				break L
			}
			if f() < 3 {
				continue L
			}
			break
		}
		done := make(chan struct{})
		go func() { defer close(done); (p).Inc() }()
		<-done
		func() { defer (p).Inc(); defer take((p)) }()
		return fmt.Sprint((p).n)
	})
	show("10 a shadowed name, an if's init, a switch", func() string {
		p := &box{n: 1, next: &box{n: 2}}
		out := ""
		{
			p := &box{n: 50}
			out += fmt.Sprint((p).n, " ")
		}
		if p := p.Next(); (p) != nil {
			out += fmt.Sprint((p).n, " ")
		}
		for q := (p); (q) != nil; q = (q).next {
			out += fmt.Sprint("walk", (q).n, " ")
		}
		switch (p) {
		case nil:
			out += "NIL"
		case p.next:
			out += "NEXT"
		case (p):
			out += "itself"
		}
		return out
	})
	show("11 an assignment to it, a swap", func() string {
		p, q := &box{n: 1}, &box{n: 2}
		var r *box
		(r) = (p)
		(p), (q) = (q), (p)
		var b boxPtr = (p)
		c := (*box)((b))
		return fmt.Sprint(r.n, p.n, q.n, " ", (b).n, " ", c == p, " ", any((p)) == any((c)))
	})
	show("12 arguments", func() string {
		p, q := &box{n: 1}, &box{n: 2}
		ps := []*box{p, q}
		sort.Slice(ps, func(i, j int) bool { return take(ps[i]) > take(ps[j]) })
		return fmt.Sprint(take((p)), " ", takeAll((p), (q)), " ", takeAll(ps...), " ", id((p)) == p, " ", take(id((q))), " ", through((p)) == p, " ", strings.Repeat("x", take((q))), " ", ps[0].n, " ", fmt.Sprint((p)))
	})
	show("13 a type parameter's variable: operators", func() string {
		return fmt.Sprint(neg(3), " ", neg(2.5), " ", not(true), " ", not(myBool(false)), " ", inc(4), " ", inc(1.5), " ", add(2, 3), " ", conv(7), " ", same(1, 1), same("a", "b"))
	})
	show("14 a type parameter's variable: a channel, a func, a slice, a string", func() string {
		ch := make(myChan, 2)
		send(ch, 4)
		send(chan int(ch), 5)
		f := myFunc(func(x int) int { return x * 2 })
		return fmt.Sprint(recv(ch), recv(ch), " ", call(f, 4), " ", call(func(x int) int { return x + 1 }, 4), " ", rng([]int{1, 2, 3}), " ", idx([]string{"a", "b"}, 1), " ", each(func(yield func(int) bool) {
			for i := 1; i < 4; i++ {
				if !yield(i) {
					return
				}
			}
		}))
	})
	show("15 a type parameter's variable that is a pointer", func() string {
		p, q := &box{n: 1}, &box{n: 2}
		v := 5
		set(&v, 6)
		set(&p.n, 11)
		var np *box
		return fmt.Sprint(str((p)), " ", str(3), " ", kindOf((p)), " ", kindOf(3), " ", kindOf((np)), " ", deref((p)).n, " ", deref(&v), " ", same(p, p), same(p, q), " ", val((p)), val(*p), " ", len(pair((p))), pair(p)[1] == p, " ", keyed((p), (q))[p] == q, " ", id((p)).n)
	})
	show("16 nested parentheses and a pointer to a pointer", func() string {
		p := &box{n: 1}
		pp := &p
		x := ((p))
		((x)).n++
		return fmt.Sprint(((p)).n, " ", (*(pp)).n, " ", **(pp), " ", ((pp)) == &p)
	})
}
