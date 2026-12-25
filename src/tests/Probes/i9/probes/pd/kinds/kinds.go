package kinds

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Exception interface {
	error
	Code() int
}
type Action int
type Func string
type Type []string
type Attribute map[string]Func
type Object struct {
	Type
	Attribute
	Cells [2]Action
	F     func(Action) Func
}
type Task chan int
type Span [3]int
type Math struct{ X, Y float64 }
type Console struct{ Lines []string }
type Enum uint8
type Index struct{ Range }
type Range struct{ Lo, Hi Index2 }
type Index2 int
type Lazy func() int
type Tuple struct {
	A int
	B string
}
type String struct{ s string }
type Delegate interface{ Invoke(int) int }
type HashCode uint64
type IEquatable interface{ Equals(any) bool }
type Array [2][2]String
type Convert func(string) (int, error)
type Buffer struct{ data []byte }
type Nullable struct{ p *int }
type Char rune
type Double float64
type Boolean bool
type Version struct{ Major, Minor int }
type Environment map[Tuple]Version
type Guid [16]byte
type GC struct{}
type Random struct{ seed uint64 }
type DateTime struct{ Version }
type Predicate func(Object) bool

const (
	Low Enum = iota
	High
)

func (e Enum) String() string     { return [...]string{"Low", "High"}[e] }
func (m Math) Abs() float64       { return m.X*m.X + m.Y*m.Y }
func (c *Console) WriteLine(a ...any) { c.Lines = append(c.Lines, fmt.Sprint(a...)) }
func (l Lazy) Value() int         { return l() }
func (l Lazy) Invoke(n int) int   { return l() + n }
func (t Tuple) Equals(o any) bool { u, ok := o.(Tuple); return ok && u == t }
func (s String) String() string   { return "S(" + s.s + ")" }
func (t Type) Len() int           { return len(t) }
func (t Type) Less(i, j int) bool { return t[i] < t[j] }
func (t Type) Swap(i, j int)      { t[i], t[j] = t[j], t[i] }
func (GC) Collect() string        { return "collected" }

type code struct{ n int }

func (c code) Error() string { return fmt.Sprint("code ", c.n) }
func (c code) Code() int     { return c.n }

func Safe(f func() int) (n int, e Exception) {
	defer func() {
		if r := recover(); r != nil {
			e = code{len(fmt.Sprint(r))}
		}
	}()
	return f(), nil
}

func Parse(s string, c Convert) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = -1, fmt.Errorf("caught %v", r)
		}
	}()
	return c(s)
}

func Run() {
	o := Object{Type{"b", "a"}, Attribute{"k": "v"}, [2]Action{1, 2}, func(a Action) Func { return Func(fmt.Sprint("f", int(a))) }}
	sort.Sort(o.Type)
	q := o
	q.Cells[0] = 9
	fmt.Println(o.Type, o.Attribute, o.Cells, q.Cells, o.F(3), o.Len())
	fmt.Println(Safe(func() int { return 3 }))
	n, e := Safe(func() int { var a []int; return a[n0()] })
	fmt.Println(n, e, e.Code())
	var ex Exception
	fmt.Println(errors.As(fmt.Errorf("w: %w", e), &ex), ex.Code())
	t := make(Task, 1)
	t <- 5
	fmt.Println(<-t, Span{1, 2, 3}, Math{3, 4}.Abs(), High, fmt.Sprintf("%v %d", Low, High))
	var c Console
	c.WriteLine("x", 1, High)
	fmt.Println(c.Lines, Index{Range{1, 2}}.Hi, Lazy(func() int { return 4 }).Value(), Lazy(func() int { return 4 }).Invoke(3))
	var d Delegate = Lazy(func() int { return 1 })
	fmt.Println(d.Invoke(1), Tuple{1, "a"}.Equals(Tuple{1, "a"}), Tuple{1, "a"} == Tuple{2, "a"})
	var q2 IEquatable = Tuple{1, "b"}
	fmt.Println(q2.Equals(Tuple{1, "b"}), Array{{{"a"}, {"b"}}, {{"c"}, {"d"}}}, HashCode(7))
	fmt.Println(Parse("5", func(s string) (int, error) { return len(s), nil }))
	fmt.Println(Parse("5", func(s string) (int, error) { panic(s) }))
	env := Environment{{1, "x"}: {2, 3}}
	fmt.Println(env[Tuple{1, "x"}], len(Guid{}), GC{}.Collect(), DateTime{Version{4, 5}}.Major, Predicate(func(o Object) bool { return o.F == nil })(Object{}))
	k := 3
	fmt.Println(*Nullable{&k}.p, string(Char('x')), Double(1.5), Boolean(true), strings.ToUpper(string(Buffer{[]byte("b")}.data)), Random{3}.seed)
	fmt.Printf("%T %T %T %T %T\n", o, e, d, t, Func(""))
}

func n0() int { return 5 }
