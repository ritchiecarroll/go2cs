package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type S struct {
	v   any
	n   int
	ok  bool
	err error
	f   func(int) int
	m   map[string]*S
	ch  chan int
}
type RW interface {
	io.Reader
	io.Writer
}
type rw struct {
	io.Reader
	w strings.Builder
}

func (r *rw) Write(b []byte) (int, error) { return r.w.Write(b) }

type Logger struct {
	io.Writer
	pre string
}

func (l Logger) Logf(f string, a ...any) { fmt.Fprintf(l, l.pre+f+"\n", a...) }

func open(n int) (*S, error) {
	if n > 2 {
		return nil, fmt.Errorf("open %d", n)
	}
	return &S{n: n}, nil
}
func chain(n int) (s string, err error) {
	if a, err := open(n); err != nil {
		return "a", err
	} else if b, err := open(a.n + 1); err != nil {
		return "b", err
	} else if c, err := open(b.n + 1); err == nil {
		s = fmt.Sprint(a.n, b.n, c.n)
	} else {
		s = "c"
	}
	return
}
func wrapv(a ...any) string     { return fmt.Sprintln(append([]any{"w"}, a...)...) }
func fwd(a ...any) string       { return wrapv(a...) + wrapv(a) }
func adder(a int) func(int) func(int) int {
	return func(b int) func(int) int { return func(c int) int { a += b + c; return a } }
}

type Celsius float64
type Temp interface{ ~float64 }
type Visitor func(any) Visitor
type Mode uint

const (
	Read Mode = 1 << iota
	Write
	Exec
)

func (m Mode) Has(x Mode) bool { return m&x == x }
func (m *Mode) Set(x Mode)     { *m |= x }
func (m *Mode) Clear(x Mode)   { *m &^= x }
func (m Mode) String() string {
	var p []string
	for i, n := range []string{"r", "w", "x"} {
		if m&(1<<i) != 0 {
			p = append(p, n)
		}
	}
	return strings.Join(p, "|")
}

type Money int64

func (m Money) String() string { return fmt.Sprintf("$%d.%02d", int64(m)/100, int64(m)%100) }

type Stack []int

func (s *Stack) Push(v int) { *s = append(*s, v) }
func (s *Stack) Pop() int {
	o := *s
	v := o[len(o)-1]
	*s = o[:len(o)-1]
	return v
}
func (s Stack) Top() int { return s[len(s)-1] }

type Set map[string]bool

func (s Set) Add(k ...string) Set {
	for _, x := range k {
		s[x] = true
	}
	return s
}

type errString string

func (e errString) Error() string { return string(e) }

const ErrConst = errString("const err")

func main() {
	var s S
	m := map[string]int{"a": 1}
	s.n, s.ok = m["a"]
	fmt.Println(s.n, s.ok)
	s.n, s.ok = m["b"]
	fmt.Println(s.n, s.ok)
	s.v = "str"
	var str string
	str, s.ok = s.v.(string)
	fmt.Println(str, s.ok)
	s.n, s.ok = s.v.(int)
	fmt.Println(s.n, s.ok)
	s.ch = make(chan int, 1)
	s.ch <- 5
	s.n, s.ok = <-s.ch
	close(s.ch)
	fmt.Println(s.n, s.ok)
	m["z"], s.ok = <-s.ch
	fmt.Println(m, s.ok)
	s.f = func(i int) int { return i + s.n }
	fmt.Println(s.f(1), (s.f)(2), [2]func(int) int{s.f, nil}[0](3))
	for n := range 4 {
		fmt.Print(fmt.Sprint(chain(n)), "; ")
	}
	fmt.Println()
	fmt.Print(fwd(1, "a", nil), fwd(), wrapv(nil), wrapv([]any{1, 2}...), wrapv([]any{1, 2}))
	a := adder(1)(2)
	fmt.Println(a(3), a(3), adder(1)(1)(1))
	r := &rw{Reader: strings.NewReader("data")}
	var x RW = r
	n, err := io.Copy(x, x)
	fmt.Println(n, err, r.w.String())
	var sb strings.Builder
	Logger{&sb, "> "}.Logf("%d-%s", 1, "z")
	Logger{Writer: &sb}.Logf("plain")
	fmt.Printf("%q\n", sb.String())
	md := Read | Exec
	md.Set(Write)
	md.Clear(Read)
	fmt.Println(md, md.Has(Write|Exec), md.Has(Read), Mode(0) == 0, ^md&7)
	fmt.Printf("%v %d %s|%v\n", md, md, Mode(7), []Mode{1, 2})
	fmt.Println(Money(12345), Money(5)+Money(10), []Money{1}, map[string]Money{"a": 250}, struct{ M Money }{7})
	var st Stack
	st.Push(1)
	st.Push(2)
	st.Push(3)
	fmt.Println(st.Pop(), st.Top(), st, len(st))
	fmt.Println(Set{}.Add("b", "a"), Set{}.Add()["q"], len(Set(nil)))
	var e error = ErrConst
	fmt.Println(e == ErrConst, errors.Is(fmt.Errorf("x: %w", e), ErrConst), e == errString("const err"), errors.Is(e, errString("no")))
	var v Visitor
	cnt := 0
	v = func(any) Visitor { cnt++; if cnt > 2 { return nil }; return v }
	for w := v; w != nil; w = w(nil) {
	}
	fmt.Println(cnt)
	func(a, b int, rest ...string) { fmt.Println(a+b, rest, len(rest), rest == nil) }(1, 2)
	func(f func(int, ...string)) { f(1, "x") }(func(i int, s ...string) { fmt.Println(i, s) })
	pf := (*Stack).Push
	pf(&st, 9)
	pt := Stack.Top
	fmt.Println(pt(st), (*Stack).Pop(&st))
	var p1, p2 *S
	var i1, i2 any = p1, p2
	var nilany any
	fmt.Println(i1 == i2, i1 == nil, i1 == nilany, p1 == nil, i1.(*S) == nil)
	type key struct {
		a string
		b any
	}
	km := map[key]int{{"a", 1}: 1, {"a", int8(1)}: 2, {"a", "1"}: 3, {"a", nil}: 4, {"a", key{"b", 1.5}}: 5}
	fmt.Println(len(km), km[key{"a", 1}], km[key{"a", int8(1)}], km[key{"a", nil}], km[key{"a", key{"b", 1.5}}], km[key{"a", float32(1)}])
	var arr [5]int
	for i := range arr {
		arr[i] = i * i
	}
	sl := arr[1:4]
	sl[0] = 100
	sl = append(sl, 200)
	sl = append(sl, 300)
	sl[1] = -1
	fmt.Println(arr, sl, len(sl))
	b := []byte("hello")
	copy(b[1:], "EY")
	b = append(b, " wörld"...)
	fmt.Println(string(b), len(b), strings.Count("cheese", "e"), strings.Count("abc", ""))
	lbl := 0
outer:
	for i := range 5 {
		for j := range 5 {
			if j == i {
				continue outer
			}
			if i+j > 5 {
				break outer
			}
			lbl += i * j
		}
	}
	fmt.Println(lbl)
	if f, ok := any(Celsius(1.5)).(interface{ String() string }); ok {
		fmt.Println(f)
	} else {
		fmt.Println("no stringer", f == nil, Celsius(37.5), float64(Celsius(1))/3)
	}
}
