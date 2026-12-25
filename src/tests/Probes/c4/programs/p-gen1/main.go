package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Int interface{ ~int | ~int8 | ~int32 | ~uint8 | ~uint64 }
type Float interface{ ~float32 | ~float64 }
type Number interface{ Int | Float }
type ID int
type Deg float32
type Str string

func (i ID) String() string { return "ID" + strconv.Itoa(int(i)) }

func Sum[T Number](xs ...T) (s T) {
	for _, x := range xs {
		s += x
	}
	return
}
func Avg[T Number](xs ...T) T { return Sum(xs...) / T(len(xs)) }
func Map[T, U any](xs []T, f func(T) U) []U {
	r := make([]U, 0, len(xs))
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}
func Kind[T any](v T) string {
	switch x := any(v).(type) {
	case int:
		return "int"
	case ID:
		return "ID " + x.String()
	case string:
		return "string"
	case Str:
		return "Str"
	case []T:
		return "[]T"
	case error:
		return "error"
	case fmt.Stringer:
		return "Stringer"
	case nil:
		return "nil"
	case func() T:
		return "func() T"
	}
	return fmt.Sprintf("other %T", v)
}
func ZeroKind[T any]() string {
	var z T
	switch any(z).(type) {
	case nil:
		return "nil!"
	case int:
		return "int"
	case *int:
		return "*int"
	case []int:
		return "[]int"
	}
	var p *T
	switch any(p).(type) {
	case *string:
		return "string via ptr"
	case *error:
		return "error via ptr"
	}
	return fmt.Sprintf("%T", z)
}
func Zero[T any]() T { var z T; return z }
func IsZero[T comparable](v T) bool { var z T; return v == z }
func Eq[T comparable](a, b T) bool { return a == b }
func Ptr[T any](v T) *T { return &v }
func Div[T Number](a, b T) T   { return a / b }
func Conv[T, U Number](a T) U  { return U(a) }
func Shl[T Int](a T, n int) T  { return a << n }
func Neg[T Number](a T) T      { return -a }
func Name[T any]() string      { return fmt.Sprintf("%T", *new(T)) }
func Max[T cmp.Ordered](a T, b ...T) T {
	for _, x := range b {
		if x > a {
			a = x
		}
	}
	return a
}

type List[T any] struct {
	head *node[T]
	n    int
}
type node[T any] struct {
	v    T
	next *node[T]
}

func (l *List[T]) Push(v T) *List[T] { l.head = &node[T]{v, l.head}; l.n++; return l }
func (l List[T]) Len() int           { return l.n }
func (l *List[T]) All() func(func(int, T) bool) {
	return func(y func(int, T) bool) {
		i := 0
		for n := l.head; n != nil; n = n.next {
			if !y(i, n.v) {
				return
			}
			i++
		}
	}
}

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("<%v=%v>", p.Key, p.Val) }

type Tree[T any] struct {
	l, r *Tree[T]
	v    T
	cmp  func(a, b T) int
}

func (t *Tree[T]) Ins(v T) *Tree[T] {
	if t == nil {
		return &Tree[T]{v: v}
	}
	return t
}

type Stack[T any] []T

func (s *Stack[T]) Push(v T) { *s = append(*s, v) }
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(*s) == 0 {
		return
	}
	v = (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return v, true
}

type Opt[T any] struct {
	v  *T
	ok bool
}

func Some[T any](v T) Opt[T] { return Opt[T]{&v, true} }
func (o Opt[T]) OrElse(d T) T {
	if o.ok {
		return *o.v
	}
	return d
}

type Setter[T any] interface {
	*T
	Set(string)
}
type SI struct{ n int }

func (s *SI) Set(x string) { s.n, _ = strconv.Atoi(x) }
func FromStrings[T any, PT Setter[T]](s []string) []T {
	r := make([]T, len(s))
	for i, v := range s {
		p := PT(&r[i])
		p.Set(v)
	}
	return r
}

type Vec[T any] = []T
type PM[V any] = map[string]V
type A = Pair[string, int]
type Num2[T Number] struct{ v T }

func (n Num2[T]) Add(o Num2[T]) Num2[T] { return Num2[T]{n.v + o.v} }

type Emb[T any] struct {
	List[T]
	name string
}
type Cache[K comparable, V any] struct {
	m map[K]V
	f func(K) (V, error)
}

func NewCache[K comparable, V any](f func(K) (V, error)) *Cache[K, V] {
	return &Cache[K, V]{m: make(map[K]V), f: f}
}
func (c *Cache[K, V]) Get(k K) (V, error) {
	if v, ok := c.m[k]; ok {
		return v, nil
	}
	v, err := c.f(k)
	if err != nil {
		var z V
		return z, err
	}
	c.m[k] = v
	return v, nil
}

type Shape interface{ Area() float64 }
type Sq float64

func (s Sq) Area() float64 { return float64(s * s) }
func Total[S ~[]E, E Shape](s S) (t float64) {
	for _, e := range s {
		t += e.Area()
	}
	return
}
func SortBy[S ~[]E, E any, K cmp.Ordered](s S, k func(E) K) S {
	r := slices.Clone(s)
	sort.SliceStable(r, func(i, j int) bool { return k(r[i]) < k(r[j]) })
	return r
}
func Bytes[T ~string | ~[]byte](s T) int { n := 0; for i := 0; i < len(s); i++ { n += int(s[i]) }; return n }
func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	for _, x := range s {
		init = f(init, x)
	}
	return init
}

type MySl []Sq
type Event[T any] struct{ hs []func(T) }

func (e *Event[T]) On(h func(T)) { e.hs = append(e.hs, h) }
func (e *Event[T]) Fire(v T) {
	for _, h := range e.hs {
		h(v)
	}
}
func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func main() {
	fmt.Println(Sum(1, 2, 3), Sum(1.5, 2), Sum[uint8](200, 100), Sum[int8](127, 1), Sum[ID](1, 2), Sum(Deg(1.5), 2), Sum[float32](0.1, 0.2), Sum[int]())
	fmt.Println(Avg(1, 2), Avg(1.0, 2), Avg[int8](100, 100), Avg(Deg(1), 2))
	fmt.Println(Map([]int{1, 2}, func(i int) string { return strings.Repeat("x", i) }), Map([]int{1}, strconv.Itoa), Map([]string(nil), strings.ToUpper) == nil)
	fmt.Println(Kind(1), Kind(ID(2)), Kind("a"), Kind(Str("a")), Kind([]int{}), Kind(errors.New("e")), Kind[error](nil), Kind[any](nil), Kind[any](5), Kind(Pair[string, int]{"a", 1}), Kind(int32(1)), Kind[fmt.Stringer](ID(3)), Kind((*int)(nil)))
	fmt.Println(ZeroKind[int](), ZeroKind[string](), ZeroKind[error](), ZeroKind[any](), ZeroKind[*int](), ZeroKind[[]int](), ZeroKind[ID](), ZeroKind[Pair[int, string]](), ZeroKind[[3]int]())
	fmt.Printf("%v %q %v %v %v %v\n", Zero[int](), Zero[string](), Zero[*int]() == nil, Zero[[]int]() == nil, Zero[Pair[string, []int]](), Zero[[2]string]())
	fmt.Println(IsZero(0), IsZero(""), IsZero("a"), IsZero[any](nil), IsZero[any](0), IsZero[error](nil), IsZero(Pair[string, int]{}), IsZero([2]int{}), IsZero([2]int{0, 1}), IsZero(0.0))
	fmt.Println(Eq[any](1, int64(1)), Eq[any]("a", "a"), Eq(Pair[string, int]{"a", 1}, Pair[string, int]{"a", 1}), Eq(Ptr(1), Ptr(1)))
	try("eq uncmp", func() any { return Eq[any]([]int{}, []int{}) })
	try("div0", func() any { return Div(1, 0) })
	try("fdiv0", func() any { return Div(1.0, 0) })
	fmt.Println(Div(7, 2), Div[int8](-128, -1), Div(7.0, 2), Conv[int, uint8](300), Conv[int, int8](200), Conv[float64, int](-2.9), Conv[int, float32](16777217), Conv[int8, uint64](-1), Conv[ID, Deg](3), Shl[uint8](200, 1), Shl[int8](1, 7), Shl(1, 64), Neg[uint8](1), Neg[int8](-128), Neg(0.0))
	fmt.Println(Name[int](), Name[ID](), Name[Pair[string, ID]](), Name[List[Pair[int, *ID]]](), Name[map[ID][]Str](), Name[Stack[int]](), Name[Vec[int]](), Name[PM[A]](), Name[func(ID) (Str, error)](), Name[error](), Name[Num2[float64]](), Name[struct{ X ID }]())
	l := (&List[string]{}).Push("a").Push("b").Push("c")
	for i, v := range l.All() {
		if i == 2 {
			break
		}
		fmt.Print(i, v, " ")
	}
	fmt.Println(l.Len(), l.n)
	fmt.Println(Pair[string, int]{"k", 1}, &Pair[int, bool]{1, true}, []Pair[string, int]{{"a", 1}, {"b", 2}}, map[string]Pair[int, int]{"z": {1, 2}})
	fmt.Printf("%+v %#v %T %s\n", Pair[string, int]{"k", 1}, Pair[string, int]{"k", 1}, Pair[string, List[int]]{}, A{"q", 2})
	var t *Tree[int]
	t = t.Ins(5)
	fmt.Println(t.v, t.Ins(6).v, t.l == nil)
	var st Stack[Pair[string, int]]
	st.Push(A{"x", 1})
	st.Push(A{"y", 2})
	v, ok := st.Pop()
	fmt.Println(v, ok, len(st), st)
	st.Pop()
	v, ok = st.Pop()
	fmt.Printf("%v %v %q\n", v, ok, v.Key)
	fmt.Println(Some(3).OrElse(4), Opt[string]{}.OrElse("d"), FromStrings[SI]([]string{"1", "22"}))
	var vv Vec[int] = []int{1}
	pm := PM[int]{"a": 1}
	fmt.Println(vv, pm, any(vv).([]int), any(pm).(map[string]int))
	fmt.Println(Num2[int8]{127}.Add(Num2[int8]{1}), Num2[float32]{0.1}.Add(Num2[float32]{0.2}))
	e := Emb[int]{name: "e"}
	e.Push(1).Push(2)
	fmt.Println(e.Len(), e.n, e.head.v, e.List.head.next.v)
	calls := 0
	c := NewCache(func(k string) (int, error) {
		calls++
		if k == "" {
			return -1, errors.New("empty")
		}
		return len(k), nil
	})
	fmt.Println(c.Get("abc"))
	fmt.Println(c.Get("abc"))
	fmt.Println(c.Get(""))
	fmt.Println(calls, len(c.m))
	fmt.Println(Total(MySl{1, 2, 3}), Total([]Shape{Sq(2)}), Max("a", "c", "b"), Max(1.5, 2), Max[ID](1, 2))
	fmt.Println(SortBy([]string{"ccc", "a", "bb", "b", "aa"}, func(s string) int { return len(s) }), Bytes("ab"), Bytes([]byte{1, 2}), Bytes(Str("é")))
	fmt.Println(Reduce([]int{1, 2, 3}, "", func(a string, i int) string { return a + strconv.Itoa(i) }))
	var ev Event[Pair[string, int]]
	ev.On(func(p Pair[string, int]) { fmt.Print(p.Key, " ") })
	ev.On(func(p Pair[string, int]) { fmt.Println(p.Val) })
	ev.Fire(A{"z", 9})
	fmt.Println(any(Pair[string, int]{"a", 1}) == any(A{"a", 1}), any(Pair[int, int]{}) == any(Pair[int, int8]{}))
	f := Sum[float64]
	g := (*List[int]).Push
	li := &List[int]{}
	g(g(li, 1), 2)
	fmt.Println(f(1, 2), li.n, Pair[int, int].String(Pair[int, int]{1, 2}))
	fmt.Println(slices.MaxFunc([]Pair[string, int]{{"a", 3}, {"b", 3}, {"c", 1}}, func(a, b Pair[string, int]) int { return cmp.Compare(a.Val, b.Val) }))
	fmt.Println(cmp.Compare(1, 2), cmp.Or(0, 3, 4), cmp.Or("", "x"))
	x := []int{3, 1, 2}
	i, found := slices.BinarySearch([]int{1, 3, 5}, 4)
	slices.SortFunc(x, func(a, b int) int { return b - a })
	fmt.Println(x, i, found, slices.Index(x, 1), slices.Compact([]int{1, 1, 2, 1}), slices.Insert([]int{1, 4}, 1, 2, 3), slices.Repeat([]int{1}, 3))
}
